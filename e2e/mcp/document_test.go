// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package mcp_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

func proseMirrorDoc(paragraphs ...string) string {
	content := make([]map[string]any, 0, len(paragraphs))
	for _, text := range paragraphs {
		para := map[string]any{"type": "paragraph"}
		if text != "" {
			para["content"] = []map[string]any{
				{"type": "text", "text": text},
			}
		}

		content = append(content, para)
	}

	raw, err := json.Marshal(map[string]any{
		"type":    "doc",
		"content": content,
	})
	if err != nil {
		panic(err)
	}

	return string(raw)
}

func TestMCP_Document_CRUD(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	body := proseMirrorDoc("Document body")

	var addResult struct {
		Document struct {
			ID      string `json:"id"`
			Content string `json:"content"`
		} `json:"document"`
	}
	mc.CallToolInto("addDocument", map[string]any{
		"organization_id": orgID,
		"title":           factory.SafeName("Document"),
		"content":         body,
		"classification":  "INTERNAL",
		"document_type":   "POLICY",
	}, &addResult)
	require.NotEmpty(t, addResult.Document.ID)
	assert.Contains(t, addResult.Document.Content, `"type":"doc"`)
	assert.Contains(t, addResult.Document.Content, "Document body")

	var getResult struct {
		Document struct {
			ID string `json:"id"`
		} `json:"document"`
	}
	mc.CallToolInto("getDocument", map[string]any{
		"id": addResult.Document.ID,
	}, &getResult)
	assert.Equal(t, addResult.Document.ID, getResult.Document.ID)

	var updateResult struct {
		Document struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"document"`
	}
	mc.CallToolInto("updateDocument", map[string]any{
		"id":    addResult.Document.ID,
		"title": "Updated Document",
	}, &updateResult)
	assert.Equal(t, addResult.Document.ID, updateResult.Document.ID)
	assert.Equal(t, "Updated Document", updateResult.Document.Title)

	var listResult struct {
		Documents []struct {
			ID string `json:"id"`
		} `json:"documents"`
	}
	mc.CallToolInto("listDocuments", map[string]any{
		"organization_id": orgID,
	}, &listResult)
	assert.NotEmpty(t, listResult.Documents)

	var deleteResult struct {
		DeletedDocumentID string `json:"deleted_document_id"`
	}
	mc.CallToolInto("deleteDocument", map[string]any{
		"document_id": addResult.Document.ID,
	}, &deleteResult)
	assert.Equal(t, addResult.Document.ID, deleteResult.DeletedDocumentID)
}

func TestMCP_Document_CollaborationEdits(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	initial := documentWithTable("Old body", "Keep me")

	var addResult struct {
		Document struct {
			ID string `json:"id"`
		} `json:"document"`
	}
	mc.CallToolInto("addDocument", map[string]any{
		"organization_id": orgID,
		"title":           factory.SafeName("Collab Doc"),
		"content":         initial,
		"classification":  "INTERNAL",
		"document_type":   "POLICY",
	}, &addResult)
	require.NotEmpty(t, addResult.Document.ID)

	var getVersion struct {
		Document struct {
			ID                 string   `json:"id"`
			Content            string   `json:"content"`
			CollaborationHeads []string `json:"collaboration_heads"`
		} `json:"document"`
	}
	mc.CallToolInto("getDocument", map[string]any{
		"id": addResult.Document.ID,
	}, &getVersion)
	require.NotEmpty(t, getVersion.Document.CollaborationHeads)
	assert.Contains(t, getVersion.Document.Content, `"type":"doc"`)
	assert.Contains(t, getVersion.Document.Content, `"type":"table"`)
	assert.Contains(t, getVersion.Document.Content, "Old body")
	assert.NotContains(t, getVersion.Document.Content, "# ")

	markdownErr := mc.CallToolExpectToolError("addDocument", map[string]any{
		"organization_id": orgID,
		"title":           factory.SafeName("MarkdownRejected"),
		"content":         "# Markdown heading",
		"classification":  "INTERNAL",
		"document_type":   "POLICY",
	})
	assert.Contains(t, markdownErr, "invalid document content")

	unknownHeadsErr := mc.CallToolExpectToolError("updateDocument", map[string]any{
		"id":         addResult.Document.ID,
		"base_heads": []string{strings.Repeat("ab", 32)},
		"edits": []map[string]any{
			{
				"target":      paragraphNodeJSON(t, getVersion.Document.Content, "Old body"),
				"replacement": `[{"type":"paragraph","content":[{"type":"text","text":"Should not land"}]}]`,
			},
		},
	})
	assert.Contains(t, unknownHeadsErr, "base heads")

	var unchanged struct {
		Document struct {
			Content string `json:"content"`
		} `json:"document"`
	}
	mc.CallToolInto("getDocument", map[string]any{
		"id": addResult.Document.ID,
	}, &unchanged)
	assert.Contains(t, unchanged.Document.Content, "Old body")
	assert.NotContains(t, unchanged.Document.Content, "Should not land")

	oldTarget := paragraphNodeJSON(t, getVersion.Document.Content, "Old body")

	var editResult struct {
		Document struct {
			Content            string   `json:"content"`
			CollaborationHeads []string `json:"collaboration_heads"`
		} `json:"document"`
	}
	mc.CallToolInto("updateDocument", map[string]any{
		"id":         addResult.Document.ID,
		"base_heads": getVersion.Document.CollaborationHeads,
		"edits": []map[string]any{
			{
				"target":      oldTarget,
				"replacement": `[{"type":"paragraph","content":[{"type":"text","text":"New body"}]}]`,
			},
		},
	}, &editResult)
	assert.Contains(t, editResult.Document.Content, "New body")
	assert.Contains(t, editResult.Document.Content, "Keep me")
	assert.Contains(t, editResult.Document.Content, `"type":"table"`)
	assert.Contains(t, editResult.Document.Content, "Cell")
	assert.NotContains(t, editResult.Document.Content, "Old body")
	require.NotEmpty(t, editResult.Document.CollaborationHeads)

	staleErr := mc.CallToolExpectToolError("updateDocument", map[string]any{
		"id":         addResult.Document.ID,
		"base_heads": editResult.Document.CollaborationHeads,
		"edits": []map[string]any{
			{
				"target":      oldTarget,
				"replacement": `[{"type":"paragraph","content":[{"type":"text","text":"Lost race"}]}]`,
			},
		},
	})
	assert.True(
		t,
		strings.Contains(staleErr, "not found") || strings.Contains(staleErr, "changed"),
		"unexpected stale error: %s",
		staleErr,
	)

	var afterConflict struct {
		Document struct {
			Content string `json:"content"`
		} `json:"document"`
	}
	mc.CallToolInto("getDocument", map[string]any{
		"id": addResult.Document.ID,
	}, &afterConflict)
	assert.Contains(t, afterConflict.Document.Content, "New body")
	assert.NotContains(t, afterConflict.Document.Content, "Lost race")

	newTarget := paragraphNodeJSON(t, editResult.Document.Content, "New body")

	var secondEdit struct {
		Document struct {
			Content            string   `json:"content"`
			CollaborationHeads []string `json:"collaboration_heads"`
		} `json:"document"`
	}
	mc.CallToolInto("updateDocument", map[string]any{
		"id":         addResult.Document.ID,
		"base_heads": editResult.Document.CollaborationHeads,
		"edits": []map[string]any{
			{
				"target":      newTarget,
				"replacement": `[{"type":"paragraph","content":[{"type":"text","text":"Newer body"}]}]`,
			},
		},
	}, &secondEdit)
	assert.Contains(t, secondEdit.Document.Content, "Newer body")
	assert.Contains(t, secondEdit.Document.Content, `"type":"table"`)

	var history struct {
		Revisions []struct {
			ActorID     string   `json:"actor_id"`
			Heads       []string `json:"heads"`
			ChangeCount int      `json:"change_count"`
		} `json:"revisions"`
		TotalCount int `json:"total_count"`
	}
	mc.CallToolInto("listDocumentRevisions", map[string]any{
		"document_id": addResult.Document.ID,
	}, &history)
	require.Equal(t, 1, history.TotalCount)
	require.Len(t, history.Revisions, 1)
	assert.GreaterOrEqual(t, history.Revisions[0].ChangeCount, 3)
	require.NotEmpty(t, history.Revisions[0].Heads)

	var snapshot struct {
		Content string `json:"content"`
	}
	mc.CallToolInto("getDocumentHistorySnapshot", map[string]any{
		"document_id": addResult.Document.ID,
		"heads":       history.Revisions[0].Heads,
	}, &snapshot)
	assert.Contains(t, snapshot.Content, `"type":"doc"`)
	assert.Contains(t, snapshot.Content, "Newer body")
	assert.NotContains(t, snapshot.Content, "# ")

	var restoreResult struct {
		Document struct {
			ID string `json:"id"`
		} `json:"document"`
	}
	mc.CallToolInto("restoreDocumentHistory", map[string]any{
		"document_id": addResult.Document.ID,
		"heads":       getVersion.Document.CollaborationHeads,
	}, &restoreResult)
	assert.Equal(t, addResult.Document.ID, restoreResult.Document.ID)

	var restoredHistory struct {
		Revisions []struct {
			AuthorName string `json:"author_name"`
		} `json:"revisions"`
		TotalCount int `json:"total_count"`
	}
	mc.CallToolInto("listDocumentRevisions", map[string]any{
		"document_id": addResult.Document.ID,
	}, &restoredHistory)
	require.GreaterOrEqual(t, restoredHistory.TotalCount, 2)
	require.NotEmpty(t, restoredHistory.Revisions)
	assert.NotEmpty(t, restoredHistory.Revisions[0].AuthorName)

	var restoredVersion struct {
		Document struct {
			Content string `json:"content"`
		} `json:"document"`
	}
	mc.CallToolInto("getDocument", map[string]any{
		"id": addResult.Document.ID,
	}, &restoredVersion)
	assert.Contains(t, restoredVersion.Document.Content, "Old body")
	assert.NotContains(t, restoredVersion.Document.Content, "Newer body")
}

func documentWithTable(paragraphs ...string) string {
	content := make([]any, 0, len(paragraphs)+1)
	for _, text := range paragraphs {
		content = append(content, map[string]any{
			"type": "paragraph",
			"content": []map[string]any{
				{"type": "text", "text": text},
			},
		})
	}

	content = append(content, map[string]any{
		"type": "table",
		"content": []any{
			map[string]any{
				"type": "tableRow",
				"content": []any{
					map[string]any{
						"type": "tableCell",
						"content": []any{
							map[string]any{
								"type": "paragraph",
								"content": []map[string]any{
									{"type": "text", "text": "Cell"},
								},
							},
						},
					},
				},
			},
		},
	})

	raw, err := json.Marshal(map[string]any{
		"type":    "doc",
		"content": content,
	})
	if err != nil {
		panic(err)
	}

	return string(raw)
}

func paragraphNodeJSON(t *testing.T, docJSON, text string) string {
	t.Helper()

	var doc struct {
		Content []json.RawMessage `json:"content"`
	}
	require.NoError(t, json.Unmarshal([]byte(docJSON), &doc))

	for _, raw := range doc.Content {
		if strings.Contains(string(raw), text) && strings.Contains(string(raw), `"paragraph"`) {
			return string(raw)
		}
	}

	t.Fatalf("paragraph %q not found in %s", text, docJSON)

	return ""
}

func TestMCP_Document_PublishUsesDefaultApprovers(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()
	approverID := owner.GetProfileID().String()

	addDocument := func(defaultApproverIDs []string) string {
		input := map[string]any{
			"organization_id": orgID,
			"title":           factory.SafeName("Document"),
			"content":         proseMirrorDoc("Body content"),
			"classification":  "INTERNAL",
			"document_type":   "POLICY",
		}
		if defaultApproverIDs != nil {
			input["default_approver_ids"] = defaultApproverIDs
		}

		var addResult struct {
			Document struct {
				ID string `json:"id"`
			} `json:"document"`
		}
		mc.CallToolInto("addDocument", input, &addResult)
		require.NotEmpty(t, addResult.Document.ID)

		return addResult.Document.ID
	}

	type publishResult struct {
		DocumentVersion struct {
			Status string `json:"status"`
		} `json:"document_version"`
		ApprovalQuorum *struct {
			ID string `json:"id"`
		} `json:"approval_quorum"`
	}

	t.Run("requests approval from default approvers", func(t *testing.T) {
		docID := addDocument([]string{approverID})

		var result publishResult
		mc.CallToolInto("publishDocument", map[string]any{
			"document_id": docID,
			"minor":       false,
			"changelog":   "Initial major",
		}, &result)

		require.NotNil(t, result.ApprovalQuorum)
		assert.Equal(t, "PENDING_APPROVAL", result.DocumentVersion.Status)
	})

	t.Run("publishes directly without default approvers", func(t *testing.T) {
		docID := addDocument(nil)

		var result publishResult
		mc.CallToolInto("publishDocument", map[string]any{
			"document_id": docID,
			"minor":       false,
			"changelog":   "Initial major",
		}, &result)

		assert.Nil(t, result.ApprovalQuorum)
		assert.Equal(t, "PUBLISHED", result.DocumentVersion.Status)
	})

	t.Run("explicit approvers override the default approvers", func(t *testing.T) {
		docID := addDocument([]string{approverID})

		var result publishResult
		mc.CallToolInto("publishDocument", map[string]any{
			"document_id":  docID,
			"minor":        false,
			"approver_ids": []string{},
			"changelog":    "Initial major without approval",
		}, &result)

		assert.Nil(t, result.ApprovalQuorum)
		assert.Equal(t, "PUBLISHED", result.DocumentVersion.Status)
	})

	t.Run("explicit approvers request approval for a minor version", func(t *testing.T) {
		docID := addDocument(nil)

		var major publishResult
		mc.CallToolInto("publishDocument", map[string]any{
			"document_id": docID,
			"minor":       false,
			"changelog":   "Initial major",
		}, &major)
		require.Equal(t, "PUBLISHED", major.DocumentVersion.Status)

		var result publishResult
		mc.CallToolInto("publishDocument", map[string]any{
			"document_id":  docID,
			"minor":        true,
			"approver_ids": []string{approverID},
			"changelog":    "Minor needing approval",
		}, &result)

		require.NotNil(t, result.ApprovalQuorum)
		assert.Equal(t, "PENDING_APPROVAL", result.DocumentVersion.Status)
	})
}

func TestMCP_Document_StartingVersion(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)

	var addResult struct {
		Document struct {
			ID string `json:"id"`
		} `json:"document"`
	}
	mc.CallToolInto("addDocument", map[string]any{
		"organization_id": owner.GetOrganizationID().String(),
		"title":           factory.SafeName("Document"),
		"content":         proseMirrorDoc("Body content"),
		"classification":  "INTERNAL",
		"document_type":   "POLICY",
		"starting_major":  3,
		"starting_minor":  2,
	}, &addResult)
	require.NotEmpty(t, addResult.Document.ID)

	var published struct {
		DocumentVersion struct {
			Major  int    `json:"major"`
			Minor  int    `json:"minor"`
			Status string `json:"status"`
		} `json:"document_version"`
	}
	mc.CallToolInto("publishDocument", map[string]any{
		"document_id": addResult.Document.ID,
		"minor":       false,
		"changelog":   "Imported at 3.2",
	}, &published)

	assert.Equal(t, "PUBLISHED", published.DocumentVersion.Status)
	assert.Equal(t, 3, published.DocumentVersion.Major)
	assert.Equal(t, 2, published.DocumentVersion.Minor)
}

func TestMCP_Document_ExportPDF(t *testing.T) {
	t.Parallel()
	owner := testutil.NewClient(t, testutil.RoleOwner)
	mc := testutil.NewMCPClient(t, owner)
	orgID := owner.GetOrganizationID().String()

	var addResult struct {
		Document struct {
			ID string `json:"id"`
		} `json:"document"`
	}
	mc.CallToolInto("addDocument", map[string]any{
		"organization_id": orgID,
		"title":           factory.SafeName("Export Doc"),
		"content":         proseMirrorDoc("Draft body to export"),
		"classification":  "INTERNAL",
		"document_type":   "POLICY",
	}, &addResult)
	require.NotEmpty(t, addResult.Document.ID)

	decodePDF := func(t *testing.T, encoded string) []byte {
		t.Helper()

		raw, err := base64.StdEncoding.DecodeString(encoded)
		require.NoError(t, err)

		testutil.RequirePDF(t, raw)

		return raw
	}

	t.Run("Draft", func(t *testing.T) {
		t.Parallel()

		var result struct {
			ContentBase64 string `json:"content_base64"`
		}
		mc.CallToolInto("exportDocumentPDF", map[string]any{
			"document_id":    addResult.Document.ID,
			"with_watermark": false,
		}, &result)
		assert.False(t, testutil.PDFHasWatermark(t, decodePDF(t, result.ContentBase64)))
	})

	t.Run("WatermarkDefaultsToCallerEmail", func(t *testing.T) {
		t.Parallel()

		var result struct {
			ContentBase64 string `json:"content_base64"`
		}
		mc.CallToolInto("exportDocumentPDF", map[string]any{
			"document_id":    addResult.Document.ID,
			"with_watermark": true,
		}, &result)
		assert.True(t, testutil.PDFHasWatermark(t, decodePDF(t, result.ContentBase64)))
	})

	t.Run("WatermarkText", func(t *testing.T) {
		t.Parallel()

		var result struct {
			ContentBase64 string `json:"content_base64"`
		}
		mc.CallToolInto("exportDocumentPDF", map[string]any{
			"document_id":    addResult.Document.ID,
			"with_watermark": true,
			"watermark_text": "Reviewer copy",
		}, &result)
		assert.True(t, testutil.PDFHasWatermark(t, decodePDF(t, result.ContentBase64)))
	})

	exportLive := func(t *testing.T, documentID string) []byte {
		t.Helper()

		var result struct {
			ContentBase64 string `json:"content_base64"`
		}
		mc.CallToolInto("exportDocumentPDF", map[string]any{
			"document_id":    documentID,
			"with_watermark": false,
		}, &result)

		return decodePDF(t, result.ContentBase64)
	}

	addDraft := func(t *testing.T, body string) string {
		t.Helper()

		var added struct {
			Document struct {
				ID string `json:"id"`
			} `json:"document"`
		}
		mc.CallToolInto("addDocument", map[string]any{
			"organization_id": orgID,
			"title":           factory.SafeName("Export Doc"),
			"content":         proseMirrorDoc(body),
			"classification":  "INTERNAL",
			"document_type":   "POLICY",
		}, &added)
		require.NotEmpty(t, added.Document.ID)

		return added.Document.ID
	}

	publish := func(t *testing.T, documentID string, approverIDs []string) string {
		t.Helper()

		var published struct {
			DocumentVersion struct {
				Status string `json:"status"`
			} `json:"document_version"`
		}
		mc.CallToolInto("publishDocument", map[string]any{
			"document_id":  documentID,
			"minor":        false,
			"approver_ids": approverIDs,
			"changelog":    "Initial major",
		}, &published)

		return published.DocumentVersion.Status
	}

	t.Run("PendingApproval", func(t *testing.T) {
		t.Parallel()

		docID := addDraft(t, "Awaiting approval")
		require.Equal(t, "PENDING_APPROVAL", publish(t, docID, []string{owner.GetProfileID().String()}))

		assert.NotEmpty(t, exportLive(t, docID))
	})

	t.Run("PublishedWithUnpublishedEdits", func(t *testing.T) {
		t.Parallel()

		docID := addDraft(t, "Published body")
		require.Equal(t, "PUBLISHED", publish(t, docID, []string{}))

		before := exportLive(t, docID)

		var current struct {
			Document struct {
				Content            string   `json:"content"`
				CollaborationHeads []string `json:"collaboration_heads"`
			} `json:"document"`
		}
		mc.CallToolInto("getDocument", map[string]any{"id": docID}, &current)

		lines := make([]map[string]any, 0, 150)
		for i := range 150 {
			lines = append(lines, map[string]any{
				"type": "paragraph",
				"content": []map[string]any{
					{"type": "text", "text": fmt.Sprintf("Unpublished edit, line %d", i)},
				},
			})
		}

		replacement, err := json.Marshal(lines)
		require.NoError(t, err)

		mc.CallToolInto("updateDocument", map[string]any{
			"id":         docID,
			"base_heads": current.Document.CollaborationHeads,
			"edits": []map[string]any{
				{
					"target":      paragraphNodeJSON(t, current.Document.Content, "Published body"),
					"replacement": string(replacement),
				},
			},
		}, &struct{}{})

		after := exportLive(t, docID)
		assert.Greater(t, testutil.PDFPageCount(t, after), testutil.PDFPageCount(t, before))
	})

	t.Run("BlankWatermarkTextRejected", func(t *testing.T) {
		t.Parallel()

		errText := mc.CallToolExpectToolError("exportDocumentPDF", map[string]any{
			"document_id":    addResult.Document.ID,
			"with_watermark": true,
			"watermark_text": "   ",
		})
		assert.Contains(t, errText, "watermark text is required")
	})
}
