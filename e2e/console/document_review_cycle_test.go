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
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const (
	reviewCycleDocumentQuery = `
		query($id: ID!) {
			node(id: $id) {
				... on Document {
					reviewFrequency
					nextReviewDate
					reviewOwner { id }
					latestPublishedVersion { id }
					pendingApprovalVersion { id }
					reviews(first: 10) {
						totalCount
						edges {
							node {
								id
								outcome
								comment
								reviewedAt
								nextReviewDate
								reviewer { id }
								documentVersion { id }
							}
						}
					}
				}
			}
		}
	`
	markDocumentReviewedMutation = `
		mutation($input: MarkDocumentReviewedInput!) {
			markDocumentReviewed(input: $input) {
				documentReviewEdge {
					node {
						id
						outcome
						comment
						nextReviewDate
						reviewer { id }
						documentVersion { id }
					}
				}
				document { id nextReviewDate }
			}
		}
	`
	updateDocumentReviewSettingsMutation = `
		mutation($input: UpdateDocumentInput!) {
			updateDocument(input: $input) {
				document {
					reviewFrequency
					nextReviewDate
					reviewOwner { id }
				}
			}
		}
	`
)

type reviewCycleReview struct {
	ID             string  `json:"id"`
	Outcome        string  `json:"outcome"`
	Comment        *string `json:"comment"`
	ReviewedAt     string  `json:"reviewedAt"`
	NextReviewDate *string `json:"nextReviewDate"`
	Reviewer       *struct {
		ID string `json:"id"`
	} `json:"reviewer"`
	DocumentVersion *struct {
		ID string `json:"id"`
	} `json:"documentVersion"`
}

type reviewCycleDocument struct {
	ReviewFrequency *string `json:"reviewFrequency"`
	NextReviewDate  *string `json:"nextReviewDate"`
	ReviewOwner     *struct {
		ID string `json:"id"`
	} `json:"reviewOwner"`
	LatestPublishedVersion *struct {
		ID string `json:"id"`
	} `json:"latestPublishedVersion"`
	PendingApprovalVersion *struct {
		ID string `json:"id"`
	} `json:"pendingApprovalVersion"`
	Reviews struct {
		TotalCount int `json:"totalCount"`
		Edges      []struct {
			Node reviewCycleReview `json:"node"`
		} `json:"edges"`
	} `json:"reviews"`
}

func loadReviewCycleDocument(t *testing.T, client *testutil.Client, documentID string) reviewCycleDocument {
	t.Helper()

	var result struct {
		Node reviewCycleDocument `json:"node"`
	}

	err := client.Execute(reviewCycleDocumentQuery, map[string]any{"id": documentID}, &result)
	require.NoError(t, err)

	return result.Node
}

// requireDateAround checks that a review date is the UTC date of the
// expected time, allowing one day either side for a run across midnight.
func requireDateAround(t *testing.T, value *string, expected time.Time) {
	t.Helper()

	require.NotNil(t, value)

	date, err := time.Parse(time.RFC3339, *value)
	require.NoError(t, err)

	want := time.Date(expected.Year(), expected.Month(), expected.Day(), 0, 0, 0, 0, time.UTC)
	assert.WithinDuration(t, want, date, 24*time.Hour)
}

func TestDocumentReviewCycle_Settings(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	documentID := factory.NewDocument(owner).
		WithTitle(factory.SafeName("Review settings")).
		Create()

	var updated struct {
		UpdateDocument struct {
			Document reviewCycleDocument `json:"document"`
		} `json:"updateDocument"`
	}

	err := owner.Execute(
		updateDocumentReviewSettingsMutation,
		map[string]any{
			"input": map[string]any{
				"id":              documentID,
				"reviewFrequency": "P12M",
				"reviewOwnerId":   owner.GetProfileID().String(),
			},
		},
		&updated,
	)
	require.NoError(t, err)

	document := updated.UpdateDocument.Document
	require.NotNil(t, document.ReviewFrequency)
	assert.Equal(t, "P1Y", *document.ReviewFrequency)
	require.NotNil(t, document.ReviewOwner)
	assert.Equal(t, owner.GetProfileID().String(), document.ReviewOwner.ID)
	requireDateAround(t, document.NextReviewDate, time.Now().UTC().AddDate(1, 0, 0))

	err = owner.Execute(
		updateDocumentReviewSettingsMutation,
		map[string]any{
			"input": map[string]any{
				"id":             documentID,
				"nextReviewDate": "2030-03-01T00:00:00Z",
			},
		},
		&updated,
	)
	require.NoError(t, err)
	require.NotNil(t, updated.UpdateDocument.Document.NextReviewDate)
	assert.Equal(t, "2030-03-01T00:00:00Z", *updated.UpdateDocument.Document.NextReviewDate)

	err = owner.Execute(
		updateDocumentReviewSettingsMutation,
		map[string]any{
			"input": map[string]any{
				"id":              documentID,
				"reviewFrequency": nil,
				"reviewOwnerId":   nil,
			},
		},
		&updated,
	)
	require.NoError(t, err)
	assert.Nil(t, updated.UpdateDocument.Document.ReviewFrequency)
	assert.Nil(t, updated.UpdateDocument.Document.ReviewOwner)
	assert.Nil(t, updated.UpdateDocument.Document.NextReviewDate, "removing the review cycle removes the next review date")

	outsider := testutil.NewClient(t, testutil.RoleOwner)

	_, err = owner.Do(
		updateDocumentReviewSettingsMutation,
		map[string]any{
			"input": map[string]any{
				"id":            documentID,
				"reviewOwnerId": outsider.GetProfileID().String(),
			},
		},
	)
	testutil.RequireErrorCode(t, err, "NOT_FOUND", "a member of another organization cannot own the review")

	_, err = owner.Do(
		updateDocumentReviewSettingsMutation,
		map[string]any{
			"input": map[string]any{
				"id":              documentID,
				"reviewFrequency": "PT1H",
			},
		},
	)
	testutil.RequireErrorCode(t, err, "INVALID", "a review frequency under a day is refused")
}

func TestDocumentReviewCycle_MarkReviewed(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	documentID := factory.NewDocument(owner).
		WithTitle(factory.SafeName("Review mark")).
		Create()
	updateDocumentContent(t, owner, documentID, "Keep this sentence.")

	_, err := owner.Do(
		markDocumentReviewedMutation,
		map[string]any{
			"input": map[string]any{
				"documentId": documentID,
				"outcome":    "NO_CHANGES",
			},
		},
	)
	testutil.RequireErrorCode(t, err, "CONFLICT", "a document without a published version cannot be reviewed")

	versionID := publishMajorDocumentVersion(t, owner, documentID)

	published := loadReviewCycleDocument(t, owner, documentID)
	require.Equal(t, 1, published.Reviews.TotalCount, "publishing records a review")
	assert.Equal(t, "UPDATED", published.Reviews.Edges[0].Node.Outcome)
	assert.Nil(t, published.Reviews.Edges[0].Node.Reviewer)
	require.NotNil(t, published.Reviews.Edges[0].Node.DocumentVersion)
	assert.Equal(t, versionID, published.Reviews.Edges[0].Node.DocumentVersion.ID)

	_, err = owner.Do(
		updateDocumentReviewSettingsMutation,
		map[string]any{
			"input": map[string]any{
				"id":              documentID,
				"reviewFrequency": "P6M",
			},
		},
	)
	require.NoError(t, err)

	var reviewed struct {
		MarkDocumentReviewed struct {
			DocumentReviewEdge struct {
				Node reviewCycleReview `json:"node"`
			} `json:"documentReviewEdge"`
			Document struct {
				NextReviewDate *string `json:"nextReviewDate"`
			} `json:"document"`
		} `json:"markDocumentReviewed"`
	}

	err = owner.Execute(
		markDocumentReviewedMutation,
		map[string]any{
			"input": map[string]any{
				"documentId": documentID,
				"outcome":    "NO_CHANGES",
				"comment":    "Checked against the new remote work rules. Still accurate.",
			},
		},
		&reviewed,
	)
	require.NoError(t, err)

	review := reviewed.MarkDocumentReviewed.DocumentReviewEdge.Node
	assert.Equal(t, "NO_CHANGES", review.Outcome)
	require.NotNil(t, review.Comment)
	assert.Equal(t, "Checked against the new remote work rules. Still accurate.", *review.Comment)
	require.NotNil(t, review.Reviewer)
	assert.Equal(t, owner.GetProfileID().String(), review.Reviewer.ID)
	require.NotNil(t, review.DocumentVersion)
	assert.Equal(t, versionID, review.DocumentVersion.ID)
	requireDateAround(t, review.NextReviewDate, time.Now().UTC().AddDate(0, 6, 0))
	assert.Equal(t, review.NextReviewDate, reviewed.MarkDocumentReviewed.Document.NextReviewDate)

	document := loadReviewCycleDocument(t, owner, documentID)
	require.NotNil(t, document.LatestPublishedVersion)
	assert.Equal(t, versionID, document.LatestPublishedVersion.ID, "a review creates no version")
	assert.Nil(t, document.PendingApprovalVersion, "a review creates no version")
	require.Equal(t, 2, document.Reviews.TotalCount)
	assert.Equal(t, review.ID, document.Reviews.Edges[0].Node.ID, "the most recent review comes first")

	err = owner.Execute(
		markDocumentReviewedMutation,
		map[string]any{
			"input": map[string]any{
				"documentId": documentID,
				"outcome":    "CHANGES_NEEDED",
				"comment":    "The incident contacts changed.",
			},
		},
		&reviewed,
	)
	require.NoError(t, err)
	assert.Equal(
		t,
		review.NextReviewDate,
		reviewed.MarkDocumentReviewed.Document.NextReviewDate,
		"a review that asks for changes keeps the next review date",
	)

	_, err = owner.Do(
		markDocumentReviewedMutation,
		map[string]any{
			"input": map[string]any{
				"documentId": documentID,
				"outcome":    "UPDATED",
			},
		},
	)
	require.Error(t, err, "only a publication records the UPDATED outcome")
	assert.ErrorContains(t, err, "UPDATED")
}

func TestDocumentReviewCycle_PublishMovesNextReview(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	documentID := factory.NewDocument(owner).
		WithTitle(factory.SafeName("Review publish")).
		Create()
	updateDocumentContent(t, owner, documentID, "First text.")
	publishMajorDocumentVersion(t, owner, documentID)

	_, err := owner.Do(
		updateDocumentReviewSettingsMutation,
		map[string]any{
			"input": map[string]any{
				"id":              documentID,
				"reviewFrequency": "P3M",
				"nextReviewDate":  "2020-01-01T00:00:00Z",
			},
		},
	)
	require.NoError(t, err)

	updateDocumentContent(t, owner, documentID, "Second text.")
	versionID := publishMinorDocumentVersion(t, owner, documentID)

	document := loadReviewCycleDocument(t, owner, documentID)
	requireDateAround(t, document.NextReviewDate, time.Now().UTC().AddDate(0, 3, 0))
	require.Equal(t, 2, document.Reviews.TotalCount)
	assert.Equal(t, "UPDATED", document.Reviews.Edges[0].Node.Outcome)
	require.NotNil(t, document.Reviews.Edges[0].Node.DocumentVersion)
	assert.Equal(t, versionID, document.Reviews.Edges[0].Node.DocumentVersion.ID)
}

func TestDocumentReviewCycle_NextReviewBeforeFilter(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	overdueID := factory.NewDocument(owner).
		WithTitle(factory.SafeName("Overdue review")).
		Create()
	upcomingID := factory.NewDocument(owner).
		WithTitle(factory.SafeName("Upcoming review")).
		Create()
	factory.NewDocument(owner).
		WithTitle(factory.SafeName("No review cycle")).
		Create()

	for documentID, date := range map[string]string{
		overdueID:  "2020-06-01T00:00:00Z",
		upcomingID: "2099-06-01T00:00:00Z",
	} {
		_, err := owner.Do(
			updateDocumentReviewSettingsMutation,
			map[string]any{
				"input": map[string]any{
					"id":             documentID,
					"nextReviewDate": date,
				},
			},
		)
		require.NoError(t, err)
	}

	var result struct {
		Node struct {
			Documents struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"documents"`
		} `json:"node"`
	}

	err := owner.Execute(
		`
			query($id: ID!, $before: Datetime!) {
				node(id: $id) {
					... on Organization {
						documents(first: 50, filter: { nextReviewBefore: $before }) {
							edges { node { id } }
						}
					}
				}
			}
		`,
		map[string]any{
			"id":     owner.GetOrganizationID().String(),
			"before": time.Now().UTC().Format(time.RFC3339),
		},
		&result,
	)
	require.NoError(t, err)
	require.Len(t, result.Node.Documents.Edges, 1)
	assert.Equal(t, overdueID, result.Node.Documents.Edges[0].Node.ID)
}

func TestDocumentReviewCycle_RBAC(t *testing.T) {
	t.Parallel()

	org := testutil.NewOrganizationRoles(t)
	owner := org.Client(t, testutil.RoleOwner)
	documentID := factory.NewDocument(owner).
		WithTitle(factory.SafeName("Review rbac")).
		Create()
	updateDocumentContent(t, owner, documentID, "Keep this sentence.")
	publishMajorDocumentVersion(t, owner, documentID)

	t.Run(
		"admin marks a document reviewed",
		func(t *testing.T) {
			t.Parallel()

			admin := org.Client(t, testutil.RoleAdmin)

			_, err := admin.Do(
				markDocumentReviewedMutation,
				map[string]any{
					"input": map[string]any{
						"documentId": documentID,
						"outcome":    "NO_CHANGES",
					},
				},
			)
			require.NoError(t, err)
		},
	)

	readers := []struct {
		name   string
		client *testutil.Client
	}{
		{name: "viewer", client: org.Client(t, testutil.RoleViewer)},
		{name: "auditor", client: testutil.NewClientInOrg(t, testutil.RoleAuditor, owner)},
	}

	for _, tt := range readers {
		t.Run(
			tt.name+" reads reviews but cannot record one",
			func(t *testing.T) {
				t.Parallel()

				client := tt.client.ForTest(t)

				document := loadReviewCycleDocument(t, client, documentID)
				assert.Positive(t, document.Reviews.TotalCount)

				_, err := client.Do(
					markDocumentReviewedMutation,
					map[string]any{
						"input": map[string]any{
							"documentId": documentID,
							"outcome":    "NO_CHANGES",
						},
					},
				)
				testutil.RequireForbiddenError(t, err, tt.name+" cannot mark a document reviewed")
			},
		)
	}

	t.Run(
		"another organization cannot read the reviews",
		func(t *testing.T) {
			t.Parallel()

			outsider := testutil.NewClient(t, testutil.RoleOwner)

			var result struct {
				Node *struct {
					ID string `json:"id"`
				} `json:"node"`
			}

			err := outsider.Execute(reviewCycleDocumentQuery, map[string]any{"id": documentID}, &result)
			testutil.AssertNodeNotAccessible(t, err, result.Node == nil, "document")
		},
	)
}
