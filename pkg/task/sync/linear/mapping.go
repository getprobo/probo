// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package linear

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/prosemirror"
	"go.probo.inc/probo/pkg/richtext"
	"go.probo.inc/probo/pkg/task/sync/internal"
	linear "go.probo.inc/probo/pkg/task/sync/linear/client"
)

const (
	linearStateTypeBacklog   = "backlog"
	linearStateTypeTriage    = "triage"
	linearStateTypeUnstarted = "unstarted"
	linearStateTypeStarted   = "started"
	linearStateTypeCompleted = "completed"
	linearStateTypeCanceled  = "canceled"
	linearPriorityNone       = 0
)

func TaskStateToLinearType(state coredata.TaskState) string {
	switch state {
	case coredata.TaskStateBacklog:
		return linearStateTypeBacklog
	case coredata.TaskStateTodo:
		return linearStateTypeUnstarted
	case coredata.TaskStateInProgress:
		return linearStateTypeStarted
	case coredata.TaskStateDone:
		return linearStateTypeCompleted
	case coredata.TaskStateCanceled, coredata.TaskStateDuplicate:
		return linearStateTypeCanceled
	default:
		return linearStateTypeUnstarted
	}
}

func LinearTypeToTaskState(stateType string) coredata.TaskState {
	switch stateType {
	case linearStateTypeBacklog, linearStateTypeTriage:
		return coredata.TaskStateBacklog
	case linearStateTypeUnstarted:
		return coredata.TaskStateTodo
	case linearStateTypeStarted:
		return coredata.TaskStateInProgress
	case linearStateTypeCompleted:
		return coredata.TaskStateDone
	case linearStateTypeCanceled:
		return coredata.TaskStateCanceled
	default:
		return coredata.TaskStateTodo
	}
}

func TaskPriorityToLinear(priority coredata.TaskPriority) int {
	switch priority {
	case coredata.TaskPriorityUrgent:
		return 1
	case coredata.TaskPriorityHigh:
		return 2
	case coredata.TaskPriorityMedium:
		return 3
	case coredata.TaskPriorityLow:
		return 4
	default:
		return 3
	}
}

func LinearPriorityIsNone(priority int) bool {
	return priority == linearPriorityNone
}

func LinearPriorityToTask(priority int) (coredata.TaskPriority, bool) {
	switch priority {
	case linearPriorityNone:
		return "", false
	case 1:
		return coredata.TaskPriorityUrgent, true
	case 2:
		return coredata.TaskPriorityHigh, true
	case 3:
		return coredata.TaskPriorityMedium, true
	case 4:
		return coredata.TaskPriorityLow, true
	default:
		return coredata.TaskPriorityMedium, true
	}
}

func outboundLinearPriority(
	taskPriority coredata.TaskPriority,
	destination json.RawMessage,
) (*int, error) {
	dest, err := parseTaskExternalLinkDestination(destination)
	if err != nil {
		return nil, err
	}

	if dest.PreserveLinearNone && dest.LinearNoneSnapshot == taskPriority.String() {
		return nil, nil
	}

	priority := TaskPriorityToLinear(taskPriority)

	return &priority, nil
}

func applyLinearPriorityToDestination(
	destination json.RawMessage,
	linearPriority int,
	proboPriority coredata.TaskPriority,
) (json.RawMessage, error) {
	dest, err := parseTaskExternalLinkDestination(destination)
	if err != nil {
		return nil, err
	}

	if LinearPriorityIsNone(linearPriority) {
		dest.PreserveLinearNone = true
		dest.LinearNoneSnapshot = proboPriority.String()
	} else {
		dest.PreserveLinearNone = false
		dest.LinearNoneSnapshot = ""
	}

	encoded, err := json.Marshal(dest)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal destination: %w", err)
	}

	return encoded, nil
}

func syncedLinearState(destination json.RawMessage) (coredata.TaskState, error) {
	dest, err := parseTaskExternalLinkDestination(destination)
	if err != nil {
		return "", err
	}

	state := coredata.TaskState(dest.SyncedState)
	if !state.IsValid() {
		return "", nil
	}

	return state, nil
}

func withSyncedLinearState(
	destination json.RawMessage,
	state coredata.TaskState,
) (json.RawMessage, error) {
	if !state.IsValid() {
		return nil, fmt.Errorf("cannot record synced linear state: invalid state %q", state)
	}

	dest, err := parseTaskExternalLinkDestination(destination)
	if err != nil {
		return nil, fmt.Errorf("cannot read synced linear state: %w", err)
	}

	if dest.SyncedState == state.String() {
		return destination, nil
	}

	dest.SyncedState = state.String()

	encoded, err := json.Marshal(dest)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal destination: %w", err)
	}

	return encoded, nil
}

// FTR: outboundStateAction reports whether an issue update should write Linear's
// status, and which Probo status to take from Linear instead.
// Several Linear statuses share one Probo state, so a sync of another field
// must leave a status Probo did not change. A newer Linear status is adopted.
func outboundStateAction(
	taskState coredata.TaskState,
	synced coredata.TaskState,
	remoteType string,
	remoteAhead bool,
) (bool, coredata.TaskState) {
	if remoteType == "" {
		if synced.IsValid() && taskState != synced {
			return true, ""
		}

		return false, ""
	}

	remoteState := LinearTypeToTaskState(remoteType)

	if synced.IsValid() && taskState != synced {
		return true, ""
	}

	if remoteState == taskState {
		return false, ""
	}

	if remoteAhead || !synced.IsValid() {
		if !synced.IsValid() && !remoteAhead {
			return true, ""
		}

		return false, remoteState
	}

	return false, ""
}

func linearStatusAhead(remote, stored *time.Time) bool {
	if remote == nil {
		return false
	}

	if stored == nil {
		return true
	}

	return remote.After(*stored)
}

func clearLinearNoneFromDestination(destination json.RawMessage) (json.RawMessage, error) {
	dest, err := parseTaskExternalLinkDestination(destination)
	if err != nil {
		return nil, err
	}

	if !dest.PreserveLinearNone && dest.LinearNoneSnapshot == "" {
		return destination, nil
	}

	dest.PreserveLinearNone = false
	dest.LinearNoneSnapshot = ""

	encoded, err := json.Marshal(dest)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal destination: %w", err)
	}

	return encoded, nil
}

func parseTaskExternalLinkDestination(
	raw json.RawMessage,
) (coredata.TaskExternalLinkDestination, error) {
	var dest coredata.TaskExternalLinkDestination
	if len(raw) == 0 {
		return dest, nil
	}

	if err := json.Unmarshal(raw, &dest); err != nil {
		return dest, fmt.Errorf("cannot unmarshal destination: %w", err)
	}

	return dest, nil
}

func PickWorkflowStateID(states []linear.WorkflowState, taskState coredata.TaskState) (string, error) {
	want := TaskStateToLinearType(taskState)
	if id, ok := pickWorkflowStateIDByType(states, want); ok {
		return id, nil
	}

	if taskState == coredata.TaskStateBacklog {
		if id, ok := pickWorkflowStateIDByType(states, linearStateTypeTriage); ok {
			return id, nil
		}
	}

	return "", fmt.Errorf("cannot find Linear workflow state for type %q", want)
}

func pickWorkflowStateIDByType(states []linear.WorkflowState, want string) (string, bool) {
	var best *linear.WorkflowState

	for i := range states {
		state := &states[i]
		if state.Type != want {
			continue
		}

		if best == nil || state.Position < best.Position {
			best = state
		}
	}

	if best == nil {
		return "", false
	}

	return best.ID, true
}

func ContentToMarkdown(content string) (string, error) {
	if strings.TrimSpace(content) == "" {
		return "", nil
	}

	node, err := prosemirror.Parse(content)
	if err != nil {
		return "", fmt.Errorf("cannot parse prosemirror json: %w", err)
	}

	// FTR: Linear renders a markdown image and shows an HTML img tag as text.
	// Width has no markdown syntax Linear accepts, so the description omits it.
	omitImageWidth(&node)

	md, err := richtext.DocumentMarkdown.Render(node)
	if err != nil {
		return "", fmt.Errorf("cannot render markdown: %w", err)
	}

	return md, nil
}

func omitImageWidth(node *prosemirror.Node) {
	if node.Type == prosemirror.NodeImage {
		attrs, err := node.ImageAttrs()
		if err == nil && attrs.Width != nil {
			attrs.Width = nil

			encoded, marshalErr := json.Marshal(attrs)
			if marshalErr == nil {
				node.Attrs = encoded
			}
		}
	}

	for i := range node.Content {
		omitImageWidth(&node.Content[i])
	}
}

func MarkdownToContent(markdown string) (string, error) {
	if strings.TrimSpace(markdown) == "" {
		return richtext.DefaultDocumentJSON(nil)
	}

	node, err := richtext.ParseMarkdown(markdown)
	if err != nil {
		return "", fmt.Errorf("cannot parse markdown: %w", err)
	}

	// FTR: Linear descriptions can contain nodes the task editor cannot store.
	// Keep the rest of the description. Images are hoisted to blocks first,
	// and uploaded images and files are restored from their file URLs.
	node = dropUnsupportedLinearContent(node)
	if len(node.Content) == 0 {
		return richtext.DefaultDocumentJSON(nil)
	}

	encoded, err := json.Marshal(node)
	if err != nil {
		return "", fmt.Errorf("cannot marshal prosemirror json: %w", err)
	}

	encodedJSON := string(encoded)

	content, err := richtext.DefaultDocumentJSON(&encodedJSON)
	if err != nil {
		return "", fmt.Errorf("cannot sanitize task content: %w", err)
	}

	return content, nil
}

func ContentHash(
	name string,
	markdown string,
	state coredata.TaskState,
	priority coredata.TaskPriority,
	deadline *time.Time,
	assignedToID *gid.GID,
) string {
	var deadlineValue string
	if date := internal.DeadlineToDate(deadline); date != nil {
		deadlineValue = *date
	}

	sum := sha256.Sum256(
		[]byte(strings.Join(
			[]string{
				name,
				markdown,
				state.String(),
				priority.String(),
				deadlineValue,
				assignedToHash(assignedToID),
			},
			"\x1f",
		)),
	)

	return hex.EncodeToString(sum[:])
}

func assignedToHash(assignedToID *gid.GID) string {
	if assignedToID == nil {
		return ""
	}

	return assignedToID.String()
}

func taskContentHash(task *coredata.Task) (string, error) {
	markdown, err := ContentToMarkdown(task.Content)
	if err != nil {
		return "", err
	}

	return ContentHash(
		task.Name,
		markdown,
		task.State,
		task.Priority,
		task.Deadline,
		task.AssignedToID,
	), nil
}

func taskNeedsOutboundReconcile(task *coredata.Task, publishedHash string) (bool, error) {
	current, err := taskContentHash(task)
	if err != nil {
		return false, err
	}

	return current != publishedHash, nil
}

func dropUnsupportedLinearContent(n prosemirror.Node) prosemirror.Node {
	pruned := pruneLinearNode(n)
	if pruned == nil {
		return prosemirror.Node{Type: prosemirror.NodeDoc}
	}

	return *pruned
}

func pruneLinearNode(n prosemirror.Node) *prosemirror.Node {
	if n.Type == prosemirror.NodeMention {
		attrs, err := n.MentionAttrs()
		if err != nil {
			return nil
		}

		text := "@" + attrs.Label

		return &prosemirror.Node{Type: prosemirror.NodeText, Text: text}
	}

	next := n
	next.Content = nil

	next.Marks = append([]prosemirror.Mark(nil), n.Marks...)

	if !linearLeaf(n.Type) {
		for _, child := range n.Content {
			kept := pruneLinearNode(child)
			if kept == nil || !linearChildAllowed(n.Type, *kept, len(next.Content)) {
				continue
			}

			next.Content = append(next.Content, *kept)
		}
	}

	if !linearNodeKept(next) {
		return nil
	}

	return &next
}

func linearChildAllowed(parent prosemirror.NodeType, child prosemirror.Node, index int) bool {
	switch parent {
	case prosemirror.NodeDoc, prosemirror.NodeBlockquote, prosemirror.NodeTableCell, prosemirror.NodeTableHeader:
		return linearBlock(child.Type)
	case prosemirror.NodeParagraph, prosemirror.NodeHeading:
		return linearInline(child.Type)
	case prosemirror.NodeBulletList, prosemirror.NodeOrderedList:
		return child.Type == prosemirror.NodeListItem
	case prosemirror.NodeTaskList:
		return child.Type == prosemirror.NodeTaskItem
	case prosemirror.NodeTable:
		return child.Type == prosemirror.NodeTableRow
	case prosemirror.NodeTableRow:
		return child.Type == prosemirror.NodeTableCell || child.Type == prosemirror.NodeTableHeader
	case prosemirror.NodeListItem, prosemirror.NodeTaskItem:
		if index == 0 {
			return child.Type == prosemirror.NodeParagraph
		}

		return linearBlock(child.Type)
	case prosemirror.NodeCodeBlock:
		return child.Type == prosemirror.NodeText && len(child.Marks) == 0
	default:
		return false
	}
}

func linearNodeKept(n prosemirror.Node) bool {
	switch n.Type {
	case prosemirror.NodeDoc, prosemirror.NodeBlockquote, prosemirror.NodeBulletList, prosemirror.NodeOrderedList,
		prosemirror.NodeTaskList,
		prosemirror.NodeTable, prosemirror.NodeTableRow, prosemirror.NodeTableCell, prosemirror.NodeTableHeader:
		return len(n.Content) > 0
	case prosemirror.NodeListItem, prosemirror.NodeTaskItem:
		return len(n.Content) > 0 && n.Content[0].Type == prosemirror.NodeParagraph
	case prosemirror.NodeParagraph, prosemirror.NodeHeading, prosemirror.NodeCodeBlock,
		prosemirror.NodeHorizontalRule, prosemirror.NodeImage, prosemirror.NodeFile,
		prosemirror.NodeText, prosemirror.NodeHardBreak:
		return true
	default:
		return false
	}
}

func linearBlock(t prosemirror.NodeType) bool {
	switch t {
	case prosemirror.NodeParagraph, prosemirror.NodeHeading, prosemirror.NodeBlockquote, prosemirror.NodeCodeBlock,
		prosemirror.NodeHorizontalRule, prosemirror.NodeBulletList, prosemirror.NodeOrderedList,
		prosemirror.NodeTaskList,
		prosemirror.NodeTable, prosemirror.NodeImage, prosemirror.NodeFile:
		return true
	default:
		return false
	}
}

func linearInline(t prosemirror.NodeType) bool {
	return t == prosemirror.NodeText || t == prosemirror.NodeHardBreak
}

func linearLeaf(t prosemirror.NodeType) bool {
	switch t {
	case prosemirror.NodeHorizontalRule, prosemirror.NodeImage, prosemirror.NodeFile, prosemirror.NodeHardBreak, prosemirror.NodeText:
		return true
	default:
		return false
	}
}
