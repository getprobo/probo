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
	"go.probo.inc/probo/pkg/prosemirror"
)

const (
	richTextMarkdownList  = "- Rotate keys\n- Review access\n"
	richTextMarkdownTable = "# Access policy\n\n| Role | Review |\n| --- | --- |\n| Admin | Quarterly |\n"
)

// richTextBlocks returns the type of each top-level block of a ProseMirror
// document.
func richTextBlocks(t *testing.T, content string) []prosemirror.NodeType {
	t.Helper()

	node, err := prosemirror.Parse(content)
	require.NoError(t, err)

	blocks := make([]prosemirror.NodeType, 0, len(node.Content))
	for _, block := range node.Content {
		blocks = append(blocks, block.Type)
	}

	return blocks
}

func createRichTextTask(t *testing.T, owner *testutil.Client, input map[string]any) (string, string, error) {
	t.Helper()

	var result struct {
		CreateTask struct {
			TaskEdge struct {
				Node struct {
					ID      string `json:"id"`
					Content string `json:"content"`
				} `json:"node"`
			} `json:"taskEdge"`
		} `json:"createTask"`
	}

	input["organizationId"] = owner.GetOrganizationID().String()
	input["name"] = factory.SafeName("Rich text task")
	input["priority"] = "MEDIUM"

	err := owner.Execute(
		`
			mutation CreateRichTextTask($input: CreateTaskInput!) {
				createTask(input: $input) {
					taskEdge { node { id content } }
				}
			}
		`,
		map[string]any{"input": input},
		&result,
	)

	return result.CreateTask.TaskEdge.Node.ID, result.CreateTask.TaskEdge.Node.Content, err
}

func updateRichTextTask(t *testing.T, owner *testutil.Client, input map[string]any) (string, error) {
	t.Helper()

	var result struct {
		UpdateTask struct {
			Task struct {
				Content string `json:"content"`
			} `json:"task"`
		} `json:"updateTask"`
	}

	err := owner.Execute(
		`
			mutation UpdateRichTextTask($input: UpdateTaskInput!) {
				updateTask(input: $input) {
					task { id content }
				}
			}
		`,
		map[string]any{"input": input},
		&result,
	)

	return result.UpdateTask.Task.Content, err
}

func TestRichTextFormat_Task(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	t.Run(
		"create with markdown stores a bullet list",
		func(t *testing.T) {
			t.Parallel()

			_, content, err := createRichTextTask(
				t,
				owner,
				map[string]any{
					"content":       richTextMarkdownList,
					"contentFormat": "MARKDOWN",
				},
			)
			require.NoError(t, err)

			node, err := prosemirror.Parse(content)
			require.NoError(t, err)
			require.Len(t, node.Content, 1)
			assert.Equal(t, prosemirror.NodeBulletList, node.Content[0].Type)
			assert.Len(t, node.Content[0].Content, 2)
		},
	)

	t.Run(
		"update with plain text keeps line breaks",
		func(t *testing.T) {
			t.Parallel()

			taskID, _, err := createRichTextTask(t, owner, map[string]any{})
			require.NoError(t, err)

			content, err := updateRichTextTask(
				t,
				owner,
				map[string]any{
					"taskId":        taskID,
					"content":       "First line\nSecond line",
					"contentFormat": "PLAIN_TEXT",
				},
			)
			require.NoError(t, err)
			factory.AssertProseMirrorPlainText(t, "First line\nSecond line", content)
		},
	)

	t.Run(
		"update with null content and a format clears the content",
		func(t *testing.T) {
			t.Parallel()

			taskID, _, err := createRichTextTask(
				t,
				owner,
				map[string]any{
					"content":       "Initial",
					"contentFormat": "MARKDOWN",
				},
			)
			require.NoError(t, err)

			content, err := updateRichTextTask(
				t,
				owner,
				map[string]any{
					"taskId":        taskID,
					"content":       nil,
					"contentFormat": "MARKDOWN",
				},
			)
			require.NoError(t, err)
			factory.AssertProseMirrorPlainText(t, "", content)
		},
	)

	t.Run(
		"markdown without a format is still refused",
		func(t *testing.T) {
			t.Parallel()

			_, _, err := createRichTextTask(
				t,
				owner,
				map[string]any{"content": richTextMarkdownList},
			)
			testutil.RequireErrorCode(t, err, "INVALID")
			assert.Contains(t, err.Error(), "content")
		},
	)
}

func TestRichTextFormat_TaskComment(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	taskID, _, err := createRichTextTask(t, owner, map[string]any{})
	require.NoError(t, err)

	var created struct {
		CreateTaskComment struct {
			TaskCommentEdge struct {
				Node struct {
					ID      string `json:"id"`
					Content string `json:"content"`
				} `json:"node"`
			} `json:"taskCommentEdge"`
		} `json:"createTaskComment"`
	}

	err = owner.Execute(
		`
			mutation CreateRichTextTaskComment($input: CreateTaskCommentInput!) {
				createTaskComment(input: $input) {
					taskCommentEdge { node { id content } }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"taskId":        taskID,
				"content":       "Evidence uploaded\nReady for review",
				"contentFormat": "PLAIN_TEXT",
			},
		},
		&created,
	)
	require.NoError(t, err)

	comment := created.CreateTaskComment.TaskCommentEdge.Node
	factory.AssertProseMirrorPlainText(t, "Evidence uploaded\nReady for review", comment.Content)

	var updated struct {
		UpdateTaskComment struct {
			TaskComment struct {
				Content string `json:"content"`
			} `json:"taskComment"`
		} `json:"updateTaskComment"`
	}

	err = owner.Execute(
		`
			mutation UpdateRichTextTaskComment($input: UpdateTaskCommentInput!) {
				updateTaskComment(input: $input) {
					taskComment { id content }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"taskCommentId": comment.ID,
				"content":       richTextMarkdownList,
				"contentFormat": "MARKDOWN",
			},
		},
		&updated,
	)
	require.NoError(t, err)
	assert.Equal(
		t,
		[]prosemirror.NodeType{prosemirror.NodeBulletList},
		richTextBlocks(t, updated.UpdateTaskComment.TaskComment.Content),
	)
}

func TestRichTextFormat_Document(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	var created struct {
		CreateDocument struct {
			DocumentEdge struct {
				Node struct {
					ID      string `json:"id"`
					Content struct {
						Prosemirror string `json:"prosemirror"`
						Markdown    string `json:"markdown"`
					} `json:"content"`
				} `json:"node"`
			} `json:"documentEdge"`
		} `json:"createDocument"`
	}

	err := owner.Execute(
		`
			mutation CreateRichTextDocument($input: CreateDocumentInput!) {
				createDocument(input: $input) {
					documentEdge { node { id content { prosemirror markdown } } }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"title":          factory.SafeName("Access policy"),
				"documentType":   "POLICY",
				"classification": "INTERNAL",
				"content":        richTextMarkdownTable,
				"contentFormat":  "MARKDOWN",
			},
		},
		&created,
	)
	require.NoError(t, err)

	document := created.CreateDocument.DocumentEdge.Node
	assert.Equal(
		t,
		[]prosemirror.NodeType{prosemirror.NodeHeading, prosemirror.NodeTable},
		richTextBlocks(t, document.Content.Prosemirror),
	)
	assert.Contains(t, document.Content.Markdown, "# Access policy")
	assert.Contains(t, document.Content.Markdown, "Quarterly")

	var updated struct {
		UpdateDocument struct {
			Document struct {
				Content struct {
					Prosemirror string `json:"prosemirror"`
				} `json:"content"`
			} `json:"document"`
		} `json:"updateDocument"`
	}

	err = owner.Execute(
		`
			mutation UpdateRichTextDocument($input: UpdateDocumentInput!) {
				updateDocument(input: $input) {
					document { id content { prosemirror } }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"id":            document.ID,
				"content":       richTextMarkdownList,
				"contentFormat": "MARKDOWN",
			},
		},
		&updated,
	)
	require.NoError(t, err)
	assert.Equal(
		t,
		[]prosemirror.NodeType{prosemirror.NodeBulletList},
		richTextBlocks(t, updated.UpdateDocument.Document.Content.Prosemirror),
	)
}

func TestRichTextFormat_DocumentComment(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	documentID := factory.NewDocument(owner).
		WithTitle(factory.SafeName("Comment format")).
		Create()
	updateDocumentContent(t, owner, documentID, "Keep this sentence.")

	var thread struct {
		CreateDocumentCommentThread struct {
			DocumentCommentThreadEdge struct {
				Node struct {
					ID       string `json:"id"`
					Comments struct {
						Edges []struct {
							Node struct {
								ID      string `json:"id"`
								Content string `json:"content"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"comments"`
				} `json:"node"`
			} `json:"documentCommentThreadEdge"`
		} `json:"createDocumentCommentThread"`
	}

	err := owner.Execute(
		`
			mutation CreateRichTextCommentThread($input: CreateDocumentCommentThreadInput!) {
				createDocumentCommentThread(input: $input) {
					documentCommentThreadEdge {
						node {
							id
							comments(first: 1) { edges { node { id content } } }
						}
					}
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"documentId":    documentID,
				"quote":         "Keep this sentence.",
				"content":       "See [the standard](https://example.com/standard)\n\n" + richTextMarkdownList,
				"contentFormat": "MARKDOWN",
			},
		},
		&thread,
	)
	require.NoError(t, err)

	comments := thread.CreateDocumentCommentThread.DocumentCommentThreadEdge.Node.Comments.Edges
	require.Len(t, comments, 1)
	assert.Equal(
		t,
		[]prosemirror.NodeType{prosemirror.NodeParagraph, prosemirror.NodeBulletList},
		richTextBlocks(t, comments[0].Node.Content),
	)
	assert.Contains(t, comments[0].Node.Content, "https://example.com/standard")

	var reply struct {
		CreateDocumentComment struct {
			DocumentCommentEdge struct {
				Node struct {
					Content string `json:"content"`
				} `json:"node"`
			} `json:"documentCommentEdge"`
		} `json:"createDocumentComment"`
	}

	err = owner.Execute(
		`
			mutation ReplyRichTextComment($input: CreateDocumentCommentInput!) {
				createDocumentComment(input: $input) {
					documentCommentEdge { node { id content } }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"threadId":      thread.CreateDocumentCommentThread.DocumentCommentThreadEdge.Node.ID,
				"content":       "Agreed\n- not a list",
				"contentFormat": "PLAIN_TEXT",
			},
		},
		&reply,
	)
	require.NoError(t, err)
	factory.AssertProseMirrorPlainText(t, "Agreed\n- not a list", reply.CreateDocumentComment.DocumentCommentEdge.Node.Content)

	_, err = owner.Do(
		`
			mutation UpdateRichTextComment($input: UpdateDocumentCommentInput!) {
				updateDocumentComment(input: $input) {
					documentComment { id content }
				}
			}
		`,
		map[string]any{
			"input": map[string]any{
				"commentId":     comments[0].Node.ID,
				"content":       "# Heading",
				"contentFormat": "MARKDOWN",
			},
		},
	)
	testutil.RequireErrorCode(t, err, "INVALID")
	assert.Contains(t, err.Error(), `node type "heading" is not allowed in comments`)
}

func TestRichTextFormat_RiskAnalysis(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)

	const selection = `riskAnalysisEdge { node { id description } }`

	var created struct {
		CreateRiskAnalysis struct {
			RiskAnalysisEdge struct {
				Node struct {
					ID          string `json:"id"`
					Description string `json:"description"`
				} `json:"node"`
			} `json:"riskAnalysisEdge"`
		} `json:"createRiskAnalysis"`
	}

	err := owner.Execute(
		`
			mutation CreateRichTextRiskAnalysis($input: CreateRiskAnalysisInput!) {
				createRiskAnalysis(input: $input) { `+selection+` }
			}
		`,
		map[string]any{
			"input": map[string]any{
				"organizationId":    owner.GetOrganizationID().String(),
				"name":              factory.SafeName("Threat model"),
				"matrixSize":        map[string]any{"rows": 5, "cols": 5},
				"description":       richTextMarkdownList,
				"descriptionFormat": "MARKDOWN",
			},
		},
		&created,
	)
	require.NoError(t, err)

	riskAnalysisID := created.CreateRiskAnalysis.RiskAnalysisEdge.Node.ID
	assert.Equal(
		t,
		[]prosemirror.NodeType{prosemirror.NodeBulletList},
		richTextBlocks(t, created.CreateRiskAnalysis.RiskAnalysisEdge.Node.Description),
	)

	t.Run(
		"update with plain text",
		func(t *testing.T) {
			t.Parallel()

			var updated struct {
				UpdateRiskAnalysis struct {
					RiskAnalysis struct {
						Description string `json:"description"`
					} `json:"riskAnalysis"`
				} `json:"updateRiskAnalysis"`
			}

			err := owner.Execute(
				`
					mutation UpdateRichTextRiskAnalysis($input: UpdateRiskAnalysisInput!) {
						updateRiskAnalysis(input: $input) {
							riskAnalysis { id description }
						}
					}
				`,
				map[string]any{
					"input": map[string]any{
						"id":                riskAnalysisID,
						"description":       "Scope\nOut of scope",
						"descriptionFormat": "PLAIN_TEXT",
					},
				},
				&updated,
			)
			require.NoError(t, err)
			factory.AssertProseMirrorPlainText(t, "Scope\nOut of scope", updated.UpdateRiskAnalysis.RiskAnalysis.Description)
		},
	)

	t.Run(
		"fork with markdown",
		func(t *testing.T) {
			t.Parallel()

			var forked struct {
				ForkRiskAnalysis struct {
					RiskAnalysisEdge struct {
						Node struct {
							Description string `json:"description"`
						} `json:"node"`
					} `json:"riskAnalysisEdge"`
				} `json:"forkRiskAnalysis"`
			}

			err := owner.Execute(
				`
					mutation ForkRichTextRiskAnalysis($input: ForkRiskAnalysisInput!) {
						forkRiskAnalysis(input: $input) { `+selection+` }
					}
				`,
				map[string]any{
					"input": map[string]any{
						"riskAnalysisId":    riskAnalysisID,
						"name":              factory.SafeName("Threat model fork"),
						"description":       richTextMarkdownTable,
						"descriptionFormat": "MARKDOWN",
					},
				},
				&forked,
			)
			require.NoError(t, err)
			assert.Equal(
				t,
				[]prosemirror.NodeType{prosemirror.NodeHeading, prosemirror.NodeTable},
				richTextBlocks(t, forked.ForkRiskAnalysis.RiskAnalysisEdge.Node.Description),
			)
		},
	)
}
