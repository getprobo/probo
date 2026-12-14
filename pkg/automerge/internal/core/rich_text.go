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

package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"sort"
	"strings"

	"go.probo.inc/probo/pkg/automerge/internal/encoding"
	"go.probo.inc/probo/pkg/automerge/internal/opset"
)

func (b *Engine) PutText(
	object uint32,
	key string,
) (uint32, error) {
	if err := b.requireRoot(object); err != nil {
		return 0, err
	}

	property := key

	operation := opset.Operation{
		ID:     b.nextOperationID(),
		Object: opset.RootObject(),
		Key:    opset.Key{Property: &property},
		Action: opset.ActionMakeText,
	}
	for _, predecessor := range b.state.visibleMapOperations(key) {
		operation.Predecessors = append(operation.Predecessors, predecessor.ID)
	}

	if err := b.addPending(operation); err != nil {
		return 0, err
	}

	return b.pushObject(opset.ObjectID{OpID: operation.ID}), nil
}

func (b *Engine) GetText(
	object uint32,
	key string,
) (uint32, error) {
	if err := b.requireRoot(object); err != nil {
		return 0, err
	}

	operation, ok := b.state.visibleMapOperation(key, opset.ActionMakeText)
	if !ok {
		return 0, fmt.Errorf("text property %q does not exist", key)
	}

	if b.columns != nil && b.columns.snapshot != nil {
		if err := b.columns.snapshot.PrepareMutation(); err != nil {
			return 0, fmt.Errorf("cannot prepare text columns: %w", err)
		}

		b.columns.prepareMutationCapacity()
	}

	return b.pushObject(opset.ObjectID{OpID: operation.ID}), nil
}

func (b *Engine) SpliceText(
	handle uint32,
	index uint32,
	deleteCount int32,
	value string,
) error {
	if deleteCount < 0 {
		return fmt.Errorf("negative text deletion is unsupported")
	}

	object, err := b.textObject(handle)
	if err != nil {
		return err
	}

	if deleteCount == 0 {
		tail, ok := b.state.sequenceTailCache[object.OpID]
		if ok && tail.valid && tail.safe && tail.index == index {
			characters := []rune(value)
			operations := make([]opset.Operation, 0, len(characters))

			previous := tail.last
			for _, character := range characters {
				operation := opset.Operation{
					ID:     b.nextOperationID(),
					Object: object,
					Key:    opset.Key{Element: new(previous)},
					Insert: true,
					Action: opset.ActionSet,
					Value: &opset.Scalar{
						Type:   opset.ScalarString,
						String: string(character),
					},
				}
				operations = append(operations, operation)
				previous = operation.ID
			}

			if len(operations) == 0 {
				return nil
			}

			if err := b.addPendingBatch(operations); err != nil {
				return err
			}

			for _, operation := range operations {
				tail.index += elementLength(operation)
			}

			tail.last = previous
			b.state.sequenceTailCache[object.OpID] = tail

			return nil
		}
	}

	// Resolve every local text edit through the chunked overlay. Mark boundaries
	// and concurrent branches are represented in raw RGA order by the same
	// index, while visible UTF-16 summaries skip their zero-width entries.
	editRange, err := b.state.sequenceIndex(object.OpID).rangeAt(
		index,
		uint32(deleteCount),
	)
	if err != nil {
		return err
	}

	targets := editRange.targets
	previous := editRange.previous

	// The reference resolves the insertion anchor and inserts before deleting,
	// so replacement text is positioned against the pre-deletion sequence. That
	// ordering decides whether text replacing a marked run sits inside or
	// outside an expanding mark, so it must be preserved here.
	characters := []rune(value)
	operations := make([]opset.Operation, 0, len(characters)+len(targets))

	for offset, character := range characters {
		key := opset.Key{IsHead: previous == nil}
		if previous != nil {
			key.Element = new(*previous)
		}

		// Only the first character resolves its anchor against neighbouring
		// mark boundaries; the rest chain onto the character before them.
		if offset == 0 {
			key = b.state.insertAnchorKey(object.OpID, key)
		}

		operation := opset.Operation{
			ID:     b.nextOperationID(),
			Object: object,
			Key:    key,
			Insert: true,
			Action: opset.ActionSet,
			Value:  &opset.Scalar{Type: opset.ScalarString, String: string(character)},
		}
		operations = append(operations, operation)

		previous = new(operation.ID)
	}

	for _, target := range targets {
		operation := opset.Operation{
			ID:           b.nextOperationID(),
			Object:       object,
			Key:          opset.Key{Element: new(target.ID)},
			Action:       opset.ActionDelete,
			Predecessors: []opset.OpID{target.ID},
		}
		operations = append(operations, operation)
	}

	if err := b.addPendingBatch(operations); err != nil {
		return err
	}

	return nil
}

type (
	updateSpanInput struct {
		Type  string                     `json:"type"`
		Text  string                     `json:"text"`
		Marks map[string]json.RawMessage `json:"marks"`
		Block json.RawMessage            `json:"block"`
	}

	updateSpansConfigInput struct {
		DefaultExpand  string            `json:"defaultExpand"`
		PerMarkExpands map[string]string `json:"perMarkExpands"`
	}

	desiredMark struct {
		name  string
		value opset.Scalar
		start uint32
		end   uint32
	}
)

// UpdateSpans transforms the text object so its spans equal the supplied spans,
// mirroring the Rust AutoCommit::update_spans helper. The text content is
// reconciled with a minimal grapheme diff and the marks are then set to exactly
// the marks named on the spans, honoring the per-mark and default expand config.
// Block spans are not yet supported.
func (b *Engine) UpdateSpans(
	handle uint32,
	spans []byte,
	config []byte,
) error {
	object, err := b.textObject(handle)
	if err != nil {
		return err
	}

	var inputs []updateSpanInput
	if err := json.Unmarshal(spans, &inputs); err != nil {
		return fmt.Errorf("cannot decode update spans: %w", err)
	}

	var configuration updateSpansConfigInput
	if err := json.Unmarshal(config, &configuration); err != nil {
		return fmt.Errorf("cannot decode update spans config: %w", err)
	}

	target, err := targetBlockGraphemes(inputs)
	if err != nil {
		return err
	}

	current := b.currentBlockGraphemes(object)

	hook := &blockDiffHook{
		engine: b,
		handle: handle,
		old:    current,
		new:    target,
	}
	diffBlockGraphemes(hook, current, target)

	if hook.err != nil {
		return hook.err
	}

	desired, err := desiredMarks(inputs)
	if err != nil {
		return err
	}

	return b.reconcileMarks(handle, object, desired, configuration)
}

const blockDiffThreshold = 8192

type (
	blockSpan struct {
		start int
		end   int
		token string
	}

	blockEditKind uint8

	blockEdit struct {
		kind     blockEditKind
		oldStart int
		oldLen   int
		newStart int
		newLen   int
	}

	blockEditCollector struct {
		edits []blockEdit
	}

	offsetDiffSink struct {
		inner     diffSink
		oldOffset int
		newOffset int
	}
)

const (
	blockEditEqual blockEditKind = iota
	blockEditDelete
	blockEditInsert
)

func (c *blockEditCollector) failed() bool { return false }

func (c *blockEditCollector) equal(oldIndex, newIndex, length int) {
	c.edits = append(c.edits, blockEdit{
		kind:     blockEditEqual,
		oldStart: oldIndex,
		oldLen:   length,
		newStart: newIndex,
		newLen:   length,
	})
}

func (c *blockEditCollector) delete(oldIndex, oldLen, newIndex int) {
	c.edits = append(c.edits, blockEdit{
		kind:     blockEditDelete,
		oldStart: oldIndex,
		oldLen:   oldLen,
		newStart: newIndex,
	})
}

func (c *blockEditCollector) insert(oldIndex, newIndex, newLen int) {
	c.edits = append(c.edits, blockEdit{
		kind:     blockEditInsert,
		oldStart: oldIndex,
		newStart: newIndex,
		newLen:   newLen,
	})
}

func (s *offsetDiffSink) failed() bool { return s.inner.failed() }

func (s *offsetDiffSink) equal(oldIndex, newIndex, length int) {
	s.inner.equal(s.oldOffset+oldIndex, s.newOffset+newIndex, length)
}

func (s *offsetDiffSink) delete(oldIndex, oldLen, newIndex int) {
	s.inner.delete(s.oldOffset+oldIndex, oldLen, s.newOffset+newIndex)
}

func (s *offsetDiffSink) insert(oldIndex, newIndex, newLen int) {
	s.inner.insert(s.oldOffset+oldIndex, s.newOffset+newIndex, newLen)
}

// diffBlockGraphemes reconciles current into target. For small documents it
// runs Myers directly over every grapheme so edits match upstream byte for
// byte; for large multi-block documents it aligns whole blocks first so
// unchanged blocks are skipped without O((N+M)D) grapheme diffing.
func diffBlockGraphemes(hook diffSink, current, target []blockOrGrapheme) {
	if len(current) == 0 {
		if len(target) > 0 {
			hook.insert(0, 0, len(target))
		}

		return
	}

	if len(target) == 0 {
		hook.delete(0, len(current), 0)
		return
	}

	if len(current)+len(target) < blockDiffThreshold {
		myersDiff(hook, blockTokens(current), blockTokens(target))
		return
	}

	oldBlocks := groupBlockSpans(current)
	newBlocks := groupBlockSpans(target)

	if len(oldBlocks) <= 1 || len(newBlocks) <= 1 {
		myersDiff(hook, blockTokens(current), blockTokens(target))
		return
	}

	oldBlockTokens := make([]string, len(oldBlocks))
	for i, blk := range oldBlocks {
		oldBlockTokens[i] = blk.token
	}

	newBlockTokens := make([]string, len(newBlocks))
	for i, blk := range newBlocks {
		newBlockTokens[i] = blk.token
	}

	collector := &blockEditCollector{}
	myersDiff(collector, oldBlockTokens, newBlockTokens)

	edits := collector.edits
	for i := 0; i < len(edits) && !hook.failed(); {
		edit := edits[i]
		if edit.kind == blockEditEqual {
			oldStart := oldBlocks[edit.oldStart].start
			oldEnd := oldBlocks[edit.oldStart+edit.oldLen-1].end
			newStart := newBlocks[edit.newStart].start
			hook.equal(oldStart, newStart, oldEnd-oldStart)

			i++

			continue
		}

		// Coalesce contiguous delete/insert runs into one hunk.
		hasDelete := false
		hasInsert := false

		var delBlockStart, delBlockEnd, insBlockStart, insBlockEnd int

		for i < len(edits) && edits[i].kind != blockEditEqual {
			e := edits[i]
			switch e.kind {
			case blockEditDelete:
				if !hasDelete {
					delBlockStart = e.oldStart
					hasDelete = true
				}

				delBlockEnd = e.oldStart + e.oldLen
			case blockEditInsert:
				if !hasInsert {
					insBlockStart = e.newStart
					hasInsert = true
				}

				insBlockEnd = e.newStart + e.newLen
			}

			i++
		}

		switch {
		case hasDelete && hasInsert:
			delStart := oldBlocks[delBlockStart].start
			delEnd := oldBlocks[delBlockEnd-1].end
			insStart := newBlocks[insBlockStart].start
			insEnd := newBlocks[insBlockEnd-1].end

			if (delEnd-delStart)+(insEnd-insStart) <= blockDiffThreshold {
				diffGraphemeRange(hook, current, target, delStart, delEnd, insStart, insEnd)
			} else {
				diffLargeBlockHunk(
					hook,
					current,
					target,
					oldBlocks[delBlockStart:delBlockEnd],
					newBlocks[insBlockStart:insBlockEnd],
				)
			}
		case hasDelete:
			delStart := oldBlocks[delBlockStart].start
			delEnd := oldBlocks[delBlockEnd-1].end
			hook.delete(delStart, delEnd-delStart, 0)
		case hasInsert:
			insStart := newBlocks[insBlockStart].start
			insEnd := newBlocks[insBlockEnd-1].end
			hook.insert(0, insStart, insEnd-insStart)
		}
	}
}

func diffLargeBlockHunk(
	hook diffSink,
	current []blockOrGrapheme,
	target []blockOrGrapheme,
	oldHunk []blockSpan,
	newHunk []blockSpan,
) {
	paired := min(len(oldHunk), len(newHunk))
	for k := range paired {
		if hook.failed() {
			return
		}

		diffGraphemeRange(
			hook,
			current,
			target,
			oldHunk[k].start,
			oldHunk[k].end,
			newHunk[k].start,
			newHunk[k].end,
		)
	}

	if hook.failed() {
		return
	}

	if len(oldHunk) > paired {
		delStart := oldHunk[paired].start
		delEnd := oldHunk[len(oldHunk)-1].end
		hook.delete(delStart, delEnd-delStart, 0)
	}

	if len(newHunk) > paired {
		insStart := newHunk[paired].start
		insEnd := newHunk[len(newHunk)-1].end
		hook.insert(0, insStart, insEnd-insStart)
	}
}

func diffGraphemeRange(
	hook diffSink,
	current []blockOrGrapheme,
	target []blockOrGrapheme,
	oldStart int,
	oldEnd int,
	newStart int,
	newEnd int,
) {
	oldTokens := blockTokens(current[oldStart:oldEnd])
	newTokens := blockTokens(target[newStart:newEnd])

	prefix := commonPrefixLen(oldTokens, 0, len(oldTokens), newTokens, 0, len(newTokens))
	if prefix > 0 {
		hook.equal(oldStart, newStart, prefix)
	}

	oldMidStart := prefix
	newMidStart := prefix
	suffix := commonSuffixLen(oldTokens, oldMidStart, len(oldTokens), newTokens, newMidStart, len(newTokens))
	oldMidEnd := len(oldTokens) - suffix
	newMidEnd := len(newTokens) - suffix

	oldRem := oldMidEnd - oldMidStart
	newRem := newMidEnd - newMidStart

	switch {
	case oldRem == 0 && newRem == 0:
	case newRem == 0:
		hook.delete(oldStart+oldMidStart, oldRem, newStart+newMidStart)
	case oldRem == 0:
		hook.insert(oldStart+oldMidStart, newStart+newMidStart, newRem)
	case oldRem+newRem <= blockDiffThreshold:
		sub := &offsetDiffSink{
			inner:     hook,
			oldOffset: oldStart + oldMidStart,
			newOffset: newStart + newMidStart,
		}
		myersDiff(sub, oldTokens[oldMidStart:oldMidEnd], newTokens[newMidStart:newMidEnd])
	default:
		hook.delete(oldStart+oldMidStart, oldRem, newStart+newMidStart)
		hook.insert(oldStart+oldMidStart, newStart+newMidStart, newRem)
	}

	if suffix > 0 && !hook.failed() {
		hook.equal(oldStart+oldMidEnd, newStart+newMidEnd, suffix)
	}
}

func groupBlockSpans(items []blockOrGrapheme) []blockSpan {
	blocks := make([]blockSpan, 0)
	start := 0

	flush := func(end int) {
		if end <= start {
			return
		}

		var builder strings.Builder
		if items[start].isBlock {
			builder.WriteByte('b')

			encoded, _ := json.Marshal(blockForComparison(items[start].block))
			builder.Write(encoded)
			builder.WriteByte(0)

			for _, item := range items[start+1 : end] {
				builder.WriteString(item.grapheme)
			}
		} else {
			builder.WriteByte('t')

			for _, item := range items[start:end] {
				builder.WriteString(item.grapheme)
			}
		}

		blocks = append(blocks, blockSpan{
			start: start,
			end:   end,
			token: builder.String(),
		})
	}

	for i, item := range items {
		if item.isBlock && i > start {
			flush(i)
			start = i
		}
	}

	flush(len(items))

	return blocks
}

// blockOrGrapheme is one unit of the block-aware span diff: either a block
// marker with its attributes or a single grapheme cluster of text.
type blockOrGrapheme struct {
	block    map[string]any
	isBlock  bool
	grapheme string
}

func (item blockOrGrapheme) width() int {
	if item.isBlock {
		return 1
	}

	return utf16Width(item.grapheme)
}

// blockTokens renders each unit to a comparison token so the grapheme-based
// Myers diff can compare blocks by their attributes and text by its clusters.
func blockTokens(items []blockOrGrapheme) []string {
	tokens := make([]string, len(items))

	for i, item := range items {
		if !item.isBlock {
			tokens[i] = "g" + item.grapheme

			continue
		}

		encoded, _ := json.Marshal(blockForComparison(item.block))
		tokens[i] = "b" + string(encoded)
	}

	return tokens
}

// blockForComparison drops null-valued entries of the block attrs map. The
// editor writes those nulls explicitly (colwidth, language) where this side
// omits the key. Nested values are kept, so a real nested change still differs.
func blockForComparison(value any) any {
	block, ok := value.(map[string]any)
	if !ok {
		return value
	}

	attrs, ok := block["attrs"].(map[string]any)
	if !ok {
		return value
	}

	cleaned := make(map[string]any, len(attrs))
	dropped := false

	for key, entry := range attrs {
		if entry == nil {
			dropped = true

			continue
		}

		cleaned[key] = entry
	}

	if !dropped {
		return value
	}

	compared := make(map[string]any, len(block))
	maps.Copy(compared, block)

	compared["attrs"] = cleaned

	return compared
}

// currentBlockGraphemes materializes the text object as the block/grapheme units
// the diff operates on: block markers become blocks and text runs are split into
// grapheme clusters.
func (b *Engine) currentBlockGraphemes(object opset.ObjectID) []blockOrGrapheme {
	items := make([]blockOrGrapheme, 0)

	var run strings.Builder

	flush := func() {
		if run.Len() == 0 {
			return
		}

		for _, grapheme := range graphemeClusters(run.String()) {
			items = append(items, blockOrGrapheme{grapheme: grapheme})
		}

		run.Reset()
	}

	for _, value := range b.state.sequenceValues(object.OpID) {
		operation := value.Operation

		if operation.Action == opset.ActionMakeMap {
			flush()

			attributes, err := b.state.mapValue(operation.ID, make(map[opset.OpID]struct{}))
			if err != nil || attributes == nil {
				attributes = map[string]any{}
			}

			items = append(items, blockOrGrapheme{isBlock: true, block: attributes})

			continue
		}

		if operation.Value != nil && operation.Value.Type == opset.ScalarString {
			run.WriteString(operation.Value.String)
		}
	}

	flush()

	return items
}

// targetBlockGraphemes converts the requested spans into block/grapheme units.
func targetBlockGraphemes(spans []updateSpanInput) ([]blockOrGrapheme, error) {
	items := make([]blockOrGrapheme, 0)

	for _, span := range spans {
		switch span.Type {
		case "text":
			for _, grapheme := range graphemeClusters(span.Text) {
				items = append(items, blockOrGrapheme{grapheme: grapheme})
			}
		case "block":
			attributes := map[string]any{}
			if len(span.Block) > 0 {
				if err := json.Unmarshal(span.Block, &attributes); err != nil {
					return nil, fmt.Errorf("cannot decode block span: %w", err)
				}
			}

			items = append(items, blockOrGrapheme{isBlock: true, block: attributes})
		default:
			return nil, fmt.Errorf("unsupported update span type %q", span.Type)
		}
	}

	return items, nil
}

// blockDiffHook applies the block-aware Myers edit script, splicing text and
// splitting, joining, or rewriting block markers as required.
type blockDiffHook struct {
	engine *Engine
	handle uint32
	old    []blockOrGrapheme
	new    []blockOrGrapheme
	idx    int
	err    error
}

func (h *blockDiffHook) failed() bool {
	return h.err != nil
}

func (h *blockDiffHook) equal(oldIndex, _ int, length int) {
	for i := range length {
		h.idx += h.old[oldIndex+i].width()
	}
}

func (h *blockDiffHook) delete(oldIndex, oldLen, _ int) {
	pendingDelete := 0

	flush := func() {
		if pendingDelete == 0 || h.err != nil {
			return
		}

		h.err = h.engine.SpliceText(h.handle, uint32(h.idx), int32(pendingDelete), "")
		pendingDelete = 0
	}

	for i := 0; i < oldLen && h.err == nil; i++ {
		item := h.old[oldIndex+i]
		if item.isBlock {
			flush()

			if h.err != nil {
				return
			}

			h.err = h.engine.JoinBlock(h.handle, uint32(h.idx))

			continue
		}

		pendingDelete += item.width()
	}

	flush()
}

func (h *blockDiffHook) insert(_ int, newIndex, newLen int) {
	var run strings.Builder

	flush := func() {
		if run.Len() == 0 || h.err != nil {
			return
		}

		chars := run.String()
		if err := h.engine.SpliceText(h.handle, uint32(h.idx), 0, chars); err != nil {
			h.err = err

			return
		}

		h.idx += utf16Width(chars)

		run.Reset()
	}

	for i := 0; i < newLen && h.err == nil; i++ {
		item := h.new[newIndex+i]
		if !item.isBlock {
			run.WriteString(item.grapheme)

			continue
		}

		flush()

		if h.err != nil {
			return
		}

		blockHandle, err := h.engine.SplitBlock(h.handle, uint32(h.idx))
		if err != nil {
			h.err = err

			return
		}

		if err := h.engine.setBlockAttributes(blockHandle, item.block); err != nil {
			h.err = err

			return
		}

		h.idx++
	}

	flush()
}

// desiredMarks flattens the marks named on text spans into absolute UTF-16
// ranges in the order they appear.
func desiredMarks(spans []updateSpanInput) ([]desiredMark, error) {
	marks := make([]desiredMark, 0)
	index := uint32(0)

	for _, span := range spans {
		if span.Type == "block" {
			index++

			continue
		}

		width := uint32(utf16Width(span.Text))

		names := make([]string, 0, len(span.Marks))
		for name := range span.Marks {
			names = append(names, name)
		}

		sort.Strings(names)

		for _, name := range names {
			value, err := decodeScalarWire(span.Marks[name])
			if err != nil {
				return nil, fmt.Errorf("cannot decode mark %q value: %w", name, err)
			}

			marks = append(
				marks,
				desiredMark{
					name:  name,
					value: value,
					start: index,
					end:   index + width,
				},
			)
		}

		index += width
	}

	return marks, nil
}

type markRangeKey struct {
	name  string
	start uint32
	end   uint32
}

// reconcileMarks removes marks that are not desired and adds the ones that are
// missing, matching the two-phase reconciliation upstream performs.
func (b *Engine) reconcileMarks(
	handle uint32,
	object opset.ObjectID,
	desired []desiredMark,
	config updateSpansConfigInput,
) error {
	current := b.state.Marks(object.OpID)
	removed := false

	desiredByKey := make(map[markRangeKey][]desiredMark, len(desired))
	for _, want := range desired {
		key := markRangeKey{name: want.name, start: want.start, end: want.end}
		desiredByKey[key] = append(desiredByKey[key], want)
	}

	for _, mark := range current {
		key := markRangeKey{name: mark.Name, start: mark.Start, end: mark.End}
		if desiredMarkExists(desiredByKey[key], mark) {
			continue
		}

		removed = true

		if err := b.markRange(
			handle,
			mark.Start,
			mark.End,
			mark.Name,
			opset.Scalar{Type: opset.ScalarNull},
			config.expandFor(mark.Name),
		); err != nil {
			return err
		}
	}

	if removed {
		current = b.state.Marks(object.OpID)
	}

	currentByKey := make(map[markRangeKey][]MarkRange, len(current)+len(desired))
	for _, mark := range current {
		key := markRangeKey{name: mark.Name, start: mark.Start, end: mark.End}
		currentByKey[key] = append(currentByKey[key], mark)
	}

	for _, want := range desired {
		key := markRangeKey{name: want.name, start: want.start, end: want.end}
		if markRangeMatchesAny(currentByKey[key], want) {
			continue
		}

		if err := b.markRange(
			handle,
			want.start,
			want.end,
			want.name,
			want.value,
			config.expandFor(want.name),
		); err != nil {
			return err
		}

		currentByKey[key] = append(
			currentByKey[key],
			MarkRange{
				Start: want.start,
				End:   want.end,
				Name:  want.name,
				Value: &want.value,
			},
		)
	}

	return nil
}

func desiredMarkExists(desired []desiredMark, mark MarkRange) bool {
	for _, want := range desired {
		if markRangeMatches(mark, want) {
			return true
		}
	}

	return false
}

func markRangeMatchesAny(marks []MarkRange, want desiredMark) bool {
	for _, mark := range marks {
		if markRangeMatches(mark, want) {
			return true
		}
	}

	return false
}

func markRangeMatches(mark MarkRange, want desiredMark) bool {
	return mark.Name == want.name &&
		mark.Start == want.start &&
		mark.End == want.end &&
		mark.Value != nil &&
		scalarValuesEqual(want.value, *mark.Value)
}

// setBlockAttributes writes the attribute map onto a freshly created block
// object, recursing into nested maps and lists.
func (b *Engine) setBlockAttributes(
	handle uint32,
	attributes map[string]any,
) error {
	keys := make([]string, 0, len(attributes))
	for key := range attributes {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	for _, key := range keys {
		if err := b.setMapValue(handle, key, attributes[key]); err != nil {
			return err
		}
	}

	return nil
}

func (b *Engine) setMapValue(
	handle uint32,
	key string,
	value any,
) error {
	switch typed := value.(type) {
	case map[string]any:
		child, err := b.PutObject(handle, key, "map")
		if err != nil {
			return err
		}

		return b.setBlockAttributes(child, typed)
	case []any:
		child, err := b.PutObject(handle, key, "list")
		if err != nil {
			return err
		}

		for index, element := range typed {
			if err := b.insertListValue(child, uint64(index), element); err != nil {
				return err
			}
		}

		return nil
	default:
		scalar, err := hydrateScalar(value)
		if err != nil {
			return err
		}

		encoded, err := encodeScalarWire(scalar)
		if err != nil {
			return err
		}

		return b.PutScalar(handle, key, encoded)
	}
}

func (b *Engine) insertListValue(
	handle uint32,
	index uint64,
	value any,
) error {
	switch typed := value.(type) {
	case map[string]any:
		child, err := b.InsertObject(handle, index, "map")
		if err != nil {
			return err
		}

		return b.setBlockAttributes(child, typed)
	case []any:
		child, err := b.InsertObject(handle, index, "list")
		if err != nil {
			return err
		}

		for offset, element := range typed {
			if err := b.insertListValue(child, uint64(offset), element); err != nil {
				return err
			}
		}

		return nil
	default:
		scalar, err := hydrateScalar(value)
		if err != nil {
			return err
		}

		encoded, err := encodeScalarWire(scalar)
		if err != nil {
			return err
		}

		return b.InsertScalar(handle, index, encoded)
	}
}

// hydrateScalar maps a decoded JSON scalar to an Automerge scalar, treating
// integral numbers as integers to match the reference block hydration.
func hydrateScalar(value any) (opset.Scalar, error) {
	switch typed := value.(type) {
	case nil:
		return opset.Scalar{Type: opset.ScalarNull}, nil
	case bool:
		if typed {
			return opset.Scalar{Type: opset.ScalarTrue, Bool: true}, nil
		}

		return opset.Scalar{Type: opset.ScalarFalse}, nil
	case string:
		return opset.Scalar{Type: opset.ScalarString, String: typed}, nil
	case float64:
		if typed == float64(int64(typed)) {
			return opset.Scalar{Type: opset.ScalarInt, Int: int64(typed)}, nil
		}

		return opset.Scalar{Type: opset.ScalarFloat64, Float: typed}, nil
	default:
		return opset.Scalar{}, fmt.Errorf("unsupported block attribute value %T", value)
	}
}

func (b *Engine) markRange(
	handle uint32,
	start uint32,
	end uint32,
	name string,
	value opset.Scalar,
	expand string,
) error {
	encoded, err := encodeScalarWire(value)
	if err != nil {
		return err
	}

	return b.MarkText(handle, start, end, name, encoded, expand)
}

func (c updateSpansConfigInput) expandFor(name string) string {
	if expand, ok := c.PerMarkExpands[name]; ok && expand != "" {
		return expand
	}

	if c.DefaultExpand != "" {
		return c.DefaultExpand
	}

	return "after"
}

func (b *Engine) MarkText(
	handle uint32,
	start uint32,
	end uint32,
	name string,
	encoded []byte,
	expand string,
) error {
	if start > end {
		return fmt.Errorf("mark range is inverted")
	}

	if start == end && expand == "none" {
		return nil
	}

	object, err := b.textObject(handle)
	if err != nil {
		return err
	}

	value, err := decodeScalarWire(encoded)
	if err != nil {
		return err
	}

	expandBefore, expandAfter, err := markExpansion(expand)
	if err != nil {
		return err
	}

	// Mark boundaries are inserted like any other element, so they resolve their
	// anchors through the same query. The end anchor is resolved after the begin
	// operation exists, matching the reference, because the begin can itself
	// offer a position that the end must take into account.
	startKey, err := b.textMarkKey(object, start)
	if err != nil {
		return err
	}

	begin := opset.Operation{
		ID:         b.nextOperationID(),
		Object:     object,
		Key:        b.state.insertAnchorKey(object.OpID, startKey),
		Insert:     true,
		Action:     opset.ActionMark,
		Value:      &value,
		MarkExpand: &expandBefore,
		MarkName:   &name,
	}
	if err := b.addPending(begin); err != nil {
		return err
	}

	endKey, err := b.textMarkKey(object, end)
	if err != nil {
		return err
	}

	endOperation := opset.Operation{
		ID:         b.nextOperationID(),
		Object:     object,
		Key:        b.state.insertAnchorKey(object.OpID, endKey),
		Insert:     true,
		Action:     opset.ActionMark,
		Value:      &opset.Scalar{Type: opset.ScalarNull},
		MarkExpand: &expandAfter,
	}

	return b.addPending(endOperation)
}

func (b *Engine) SplitBlock(
	handle uint32,
	index uint32,
) (uint32, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return 0, err
	}

	_, previous, err := b.state.sequenceIndex(object.OpID).richPosition(index)
	if err != nil {
		return 0, err
	}

	key := opset.Key{IsHead: previous == nil}
	if previous != nil {
		key.Element = new(*previous)
	}

	// A block marker shares the unified rich-text sequence with text, so it must
	// resolve its anchor against neighbouring mark boundaries the same way a text
	// insertion does. Without this, a block inserted next to a mark boundary lands
	// on the wrong side of it, which then misplaces later insertions and makes the
	// marks they should or should not carry diverge from the reference.
	key = b.state.insertAnchorKey(object.OpID, key)

	operation := opset.Operation{
		ID:     b.nextOperationID(),
		Object: object,
		Key:    key,
		Insert: true,
		Action: opset.ActionMakeMap,
	}
	if err := b.addPending(operation); err != nil {
		return 0, err
	}

	return b.pushObject(opset.ObjectID{OpID: operation.ID}), nil
}

func (b *Engine) JoinBlock(
	handle uint32,
	index uint32,
) error {
	object, err := b.textObject(handle)
	if err != nil {
		return err
	}

	target, _, err := b.state.sequenceIndex(object.OpID).richPosition(index)
	if err != nil {
		return err
	}

	if target == nil || target.Action != opset.ActionMakeMap {
		return fmt.Errorf("text position %d is not a block", index)
	}

	return b.addPending(opset.Operation{
		ID:           b.nextOperationID(),
		Object:       object,
		Key:          opset.Key{Element: new(target.ID)},
		Action:       opset.ActionDelete,
		Predecessors: []opset.OpID{target.ID},
	},
	)
}

func (b *Engine) ReplaceBlock(
	handle uint32,
	index uint32,
) (uint32, error) {
	if err := b.JoinBlock(handle, index); err != nil {
		return 0, err
	}

	return b.SplitBlock(handle, index)
}

func (b *Engine) Text(handle uint32) (string, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return "", err
	}

	return writeTextElements(b.state.sequenceIndex(object.OpID)), nil
}

func (b *Engine) TextAt(
	handle uint32,
	heads [][32]byte,
) (string, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return "", err
	}

	historical, ok := b.state.at(nativeHashes(heads))
	if !ok {
		return "", fmt.Errorf("historical heads are unknown")
	}

	return writeTextElements(historical.sequenceIndex(object.OpID)), nil
}

func (b *Engine) TextSpans(
	handle uint32,
) ([]byte, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return nil, err
	}

	spans, err := b.state.RichTextSpans(object.OpID)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(spans)
	if err != nil {
		return nil, fmt.Errorf("cannot encode native rich-text spans: %w", err)
	}

	return data, nil
}

func (b *Engine) TextSpansAt(
	handle uint32,
	heads [][32]byte,
) ([]byte, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return nil, err
	}

	historical, ok := b.state.at(nativeHashes(heads))
	if !ok {
		return nil, fmt.Errorf("historical heads are unknown")
	}

	spans, err := historical.RichTextSpans(object.OpID)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(spans)
	if err != nil {
		return nil, fmt.Errorf("cannot encode native historical rich-text spans: %w", err)
	}

	return data, nil
}

func encodeMarks(marks []MarkRange) ([]byte, error) {
	type markWire struct {
		Start uint32          `json:"start"`
		End   uint32          `json:"end"`
		Name  string          `json:"name"`
		Value json.RawMessage `json:"value"`
	}

	wire := make([]markWire, 0, len(marks))

	for _, mark := range marks {
		value := &opset.Scalar{Type: opset.ScalarNull}
		if mark.Value != nil {
			value = mark.Value
		}

		encoded, err := encodeScalarWire(*value)
		if err != nil {
			return nil, err
		}

		wire = append(
			wire,
			markWire{
				Start: mark.Start,
				End:   mark.End,
				Name:  mark.Name,
				Value: json.RawMessage(encoded),
			},
		)
	}

	data, err := json.Marshal(wire)
	if err != nil {
		return nil, fmt.Errorf("cannot encode native marks: %w", err)
	}

	return data, nil
}

func (b *Engine) Marks(handle uint32) ([]byte, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return nil, err
	}

	return encodeMarks(b.state.Marks(object.OpID))
}

func (b *Engine) MarksAt(
	handle uint32,
	heads [][32]byte,
) ([]byte, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return nil, err
	}

	historical, ok := b.state.at(nativeHashes(heads))
	if !ok {
		return nil, fmt.Errorf("historical heads are unknown")
	}

	return encodeMarks(historical.Marks(object.OpID))
}

func (b *Engine) TextCursor(
	handle uint32,
	index uint32,
) ([]byte, error) {
	return b.TextCursorMoving(handle, index, false)
}

func (b *Engine) TextCursorMoving(
	handle uint32,
	index uint32,
	moveBefore bool,
) ([]byte, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return nil, err
	}

	sequence := b.state.sequence(object.OpID)

	position := uint32(0)

	for _, operation := range sequence {
		length := uint32(utf16Length(operation))
		if index >= position && index < position+length {
			data := []byte{1, 3}
			data = encoding.AppendLengthPrefixed(data, operation.ID.Actor.Bytes())

			data = encoding.AppendULEB(data, operation.ID.Counter)
			if moveBefore {
				data = append(data, 1)
			} else {
				data = append(data, 2)
			}

			return data, nil
		}

		position += length
	}

	return nil, fmt.Errorf("text cursor index %d is out of bounds", index)
}

func (b *Engine) TextCursorMovingAt(
	handle uint32,
	index uint32,
	moveBefore bool,
	heads [][32]byte,
) ([]byte, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return nil, err
	}

	historical, ok := b.state.at(nativeHashes(heads))
	if !ok {
		return nil, fmt.Errorf("historical heads are unknown")
	}

	position := uint32(0)

	for _, operation := range historical.sequence(object.OpID) {
		length := uint32(utf16Length(operation))
		if index >= position && index < position+length {
			data := []byte{1, 3}
			data = encoding.AppendLengthPrefixed(data, operation.ID.Actor.Bytes())
			data = encoding.AppendULEB(data, operation.ID.Counter)

			if moveBefore {
				data = append(data, 1)
			} else {
				data = append(data, 2)
			}

			return data, nil
		}

		position += length
	}

	return nil, fmt.Errorf("text cursor index %d is out of bounds", index)
}

func (b *Engine) TextCursorPosition(
	handle uint32,
	cursor []byte,
) (uint32, error) {
	object, err := b.textObject(handle)
	if err != nil {
		return 0, err
	}

	if bytes.Equal(cursor, []byte{1, 1}) {
		return 0, nil
	}

	if bytes.Equal(cursor, []byte{1, 2}) {
		var length uint32
		for _, operation := range b.state.sequence(object.OpID) {
			length += uint32(utf16Length(operation))
		}

		return length, nil
	}

	target, move, err := decodeCursor(cursor)
	if err != nil {
		return 0, err
	}

	position := uint32(0)

	for _, operation := range b.state.sequenceAll(object.OpID) {
		if operation.ID == target {
			if b.state.isSuperseded(operation.ID) && move == 1 {
				return b.cursorMoveBeforePosition(object.OpID, operation)
			}

			return position, nil
		}

		if !b.state.isSuperseded(operation.ID) {
			position += uint32(utf16Length(operation))
		}
	}

	return 0, fmt.Errorf("text cursor target does not exist")
}

func (b *Engine) cursorMoveBeforePosition(
	object opset.OpID,
	target opset.Operation,
) (uint32, error) {
	visited := make(map[opset.OpID]struct{})

	for {
		if target.Key.IsHead {
			return 0, nil
		}

		if target.Key.Element == nil {
			return 0, fmt.Errorf("text cursor target has no predecessor")
		}

		if _, ok := visited[*target.Key.Element]; ok {
			return 0, fmt.Errorf("text cursor predecessor cycle")
		}

		visited[*target.Key.Element] = struct{}{}

		var position uint32

		for _, operation := range b.state.sequence(object) {
			if operation.ID == *target.Key.Element {
				return position, nil
			}

			position += uint32(utf16Length(operation))
		}

		predecessor, ok := b.state.operation(*target.Key.Element)
		if !ok {
			return 0, fmt.Errorf("text cursor predecessor does not exist")
		}

		target = predecessor
	}
}
