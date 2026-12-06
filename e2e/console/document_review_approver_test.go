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

package console_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const (
	approverCreateThreadMutation = `
		mutation($input: CreateDocumentCommentThreadInput!) {
			createDocumentCommentThread(input: $input) {
				documentCommentThreadEdge {
					node {
						id
						comments(first: 1) { edges { node { id } } }
					}
				}
			}
		}
	`
	approverListThreadsQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Document {
					commentThreads(first: 10) {
						edges { node { id } }
					}
				}
			}
		}
	`
	approverResolveThreadMutation = `
		mutation($input: ResolveDocumentCommentThreadInput!) {
			resolveDocumentCommentThread(input: $input) {
				documentCommentThread { id resolvedAt }
			}
		}
	`
)

type approverThreadResult struct {
	CreateDocumentCommentThread struct {
		DocumentCommentThreadEdge struct {
			Node struct {
				ID       string `json:"id"`
				Comments struct {
					Edges []struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"comments"`
			} `json:"node"`
		} `json:"documentCommentThreadEdge"`
	} `json:"createDocumentCommentThread"`
}

func createApproverTestThread(
	t *testing.T,
	client *testutil.Client,
	documentID string,
	quote string,
	content string,
) (threadID string, commentID string) {
	t.Helper()

	var result approverThreadResult

	err := client.Execute(
		approverCreateThreadMutation,
		map[string]any{
			"input": map[string]any{
				"documentId": documentID,
				"content":    factory.ProseMirrorPlainText(content),
				"quote":      quote,
			},
		},
		&result,
	)
	require.NoError(t, err)

	node := result.CreateDocumentCommentThread.DocumentCommentThreadEdge.Node
	require.NotEmpty(t, node.ID)
	require.Len(t, node.Comments.Edges, 1)

	return node.ID, node.Comments.Edges[0].Node.ID
}

func TestDocumentReview_PendingApproverComments(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	approver := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
	bystander := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

	documentID := factory.NewDocument(owner).
		WithTitle(factory.SafeName("Approver comments")).
		Create()
	updateDocumentContent(t, owner, documentID, "Keep this sentence. Change this one.")
	ownerThreadID, ownerCommentID := createApproverTestThread(
		t,
		owner,
		documentID,
		"Change this one.",
		"Is this still accurate?",
	)

	_, err := approver.Do(
		approverCreateThreadMutation,
		map[string]any{
			"input": map[string]any{
				"documentId": documentID,
				"content":    factory.ProseMirrorPlainText("Before the request"),
				"quote":      "Keep this sentence.",
			},
		},
	)
	testutil.RequireForbiddenError(t, err, "an employee without a pending decision cannot comment")

	requestDocumentApproval(t, owner, documentID, []string{approver.GetProfileID().String()})
	versionID := latestDocumentVersionID(t, owner, documentID)

	_, err = bystander.Do(
		approverCreateThreadMutation,
		map[string]any{
			"input": map[string]any{
				"documentId": documentID,
				"content":    factory.ProseMirrorPlainText("Not asked to approve"),
				"quote":      "Keep this sentence.",
			},
		},
	)
	testutil.RequireForbiddenError(t, err, "an employee who is not an approver cannot comment")

	var threads struct {
		Node struct {
			CommentThreads struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"commentThreads"`
		} `json:"node"`
	}

	err = approver.Execute(approverListThreadsQuery, map[string]any{"id": documentID}, &threads)
	require.NoError(t, err, "the pending approver reads the document's threads")
	require.Len(t, threads.Node.CommentThreads.Edges, 1)
	assert.Equal(t, ownerThreadID, threads.Node.CommentThreads.Edges[0].Node.ID)

	approverThreadID, approverCommentID := createApproverTestThread(
		t,
		approver,
		documentID,
		"Keep this sentence.",
		"Which teams does this cover?",
	)

	// Text selected in the PDF breaks lines where the document does not.
	createApproverTestThread(
		t,
		approver,
		documentID,
		"Keep this\nsentence.",
		"Does this cover contractors?",
	)

	_, err = approver.Do(
		`
			mutation($input: CreateDocumentCommentInput!) {
				createDocumentComment(input: $input) {
					documentCommentEdge { node { id } }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"threadId": ownerThreadID,
				"content":  factory.ProseMirrorPlainText("Yes, checked with the team."),
			},
		},
	)
	require.NoError(t, err, "the pending approver replies to a thread")

	_, err = approver.Do(
		`
			mutation($input: UpdateDocumentCommentInput!) {
				updateDocumentComment(input: $input) {
					documentComment { id }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"commentId": approverCommentID,
				"content":   factory.ProseMirrorPlainText("Which teams and sites does this cover?"),
			},
		},
	)
	require.NoError(t, err, "the pending approver edits their own comment")

	_, err = approver.Do(
		`
			mutation($input: UpdateDocumentCommentInput!) {
				updateDocumentComment(input: $input) {
					documentComment { id }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"commentId": ownerCommentID,
				"content":   factory.ProseMirrorPlainText("Edited by the approver"),
			},
		},
	)
	testutil.RequireErrorCode(t, err, "INVALID", "the pending approver cannot edit another member's comment")
	assert.ErrorContains(t, err, "only the comment author")

	_, err = owner.Do(
		`
			mutation($input: DeleteDocumentCommentInput!) {
				deleteDocumentComment(input: $input) {
					deletedDocumentCommentId
				}
			}
		`,
		map[string]any{"input": map[string]any{"commentId": ownerCommentID}},
	)
	require.NoError(t, err, "the owner deletes the comment that started their thread")

	var resolved struct {
		ResolveDocumentCommentThread struct {
			DocumentCommentThread struct {
				ResolvedAt *string `json:"resolvedAt"`
			} `json:"documentCommentThread"`
		} `json:"resolveDocumentCommentThread"`
	}

	err = approver.Execute(
		approverResolveThreadMutation,
		map[string]any{"input": map[string]any{"threadId": approverThreadID}},
		&resolved,
	)
	require.NoError(t, err, "the pending approver resolves their own thread")
	assert.NotNil(t, resolved.ResolveDocumentCommentThread.DocumentCommentThread.ResolvedAt)

	_, err = approver.Do(
		approverResolveThreadMutation,
		map[string]any{"input": map[string]any{"threadId": ownerThreadID}},
	)
	testutil.RequireForbiddenError(
		t,
		err,
		"the pending approver cannot resolve another member's thread, even once their reply is its first comment",
	)

	_, err = approver.Do(
		`
			mutation($input: StartDocumentSuggestionInput!) {
				startDocumentSuggestion(input: $input) {
					documentSuggestionEdge { node { id } }
				}
			}
		`,
		map[string]any{"input": map[string]any{"documentId": documentID}},
	)
	testutil.RequireForbiddenError(t, err, "the pending approver cannot suggest changes")

	_, err = approver.Do(
		`
			mutation($input: UpdateDocumentInput!) {
				updateDocument(input: $input) {
					document { id }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"id":    documentID,
				"title": "Renamed by the approver",
			},
		},
	)
	testutil.RequireForbiddenError(t, err, "the pending approver cannot edit the document")

	_, err = approver.Do(
		`
			mutation($input: ApproveDocumentVersionInput!) {
				approveDocumentVersion(input: $input) {
					approvalDecision { id }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"documentVersionId": versionID,
				"comment":           "Approved after the scope answer.",
			},
		},
	)
	require.NoError(t, err)

	_, err = approver.Do(
		approverCreateThreadMutation,
		map[string]any{
			"input": map[string]any{
				"documentId": documentID,
				"content":    factory.ProseMirrorPlainText("After the decision"),
				"quote":      "Keep this sentence.",
			},
		},
	)
	testutil.RequireForbiddenError(t, err, "the approver cannot start a thread after deciding")

	_, err = approver.Do(approverListThreadsQuery, map[string]any{"id": documentID})
	testutil.RequireForbiddenError(t, err, "the approver cannot read the document after deciding")

	err = owner.Execute(approverListThreadsQuery, map[string]any{"id": documentID}, &threads)
	require.NoError(t, err)
	assert.Len(t, threads.Node.CommentThreads.Edges, 3, "threads stay on the document after the decision")
}

func TestDocumentApproval_DecisionComment(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	approver := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

	documentID := factory.NewDocument(owner).
		WithTitle(factory.SafeName("Decision comment")).
		Create()
	updateDocumentContent(t, owner, documentID, "Keep this sentence.")
	requestDocumentApproval(t, owner, documentID, []string{approver.GetProfileID().String()})
	versionID := latestDocumentVersionID(t, owner, documentID)

	_, err := approver.Do(
		`
			mutation($input: RejectDocumentVersionInput!) {
				rejectDocumentVersion(input: $input) {
					approvalDecision { id }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"documentVersionId": versionID,
				"comment":           "The retention period is missing.",
			},
		},
	)
	require.NoError(t, err)

	var result struct {
		Node struct {
			ApprovalQuorums struct {
				Edges []struct {
					Node struct {
						Decisions struct {
							Edges []struct {
								Node struct {
									State   string  `json:"state"`
									Comment *string `json:"comment"`
								} `json:"node"`
							} `json:"edges"`
						} `json:"decisions"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"approvalQuorums"`
		} `json:"node"`
	}

	err = owner.Execute(
		`
			query($id: ID!) {
				node(id: $id) {
					... on DocumentVersion {
						approvalQuorums(first: 1) {
							edges {
								node {
									decisions(first: 10) {
										edges { node { state comment } }
									}
								}
							}
						}
					}
				}
			}
		`,
		map[string]any{"id": versionID},
		&result,
	)
	require.NoError(t, err)
	require.Len(t, result.Node.ApprovalQuorums.Edges, 1)

	decisions := result.Node.ApprovalQuorums.Edges[0].Node.Decisions.Edges
	require.Len(t, decisions, 1)
	assert.Equal(t, "REJECTED", decisions[0].Node.State)
	require.NotNil(t, decisions[0].Node.Comment)
	assert.Equal(t, "The retention period is missing.", *decisions[0].Node.Comment)
}
