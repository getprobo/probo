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

type evidenceValidity struct {
	Period *struct {
		Start *time.Time `json:"start"`
		End   *time.Time `json:"end"`
	} `json:"period"`
	ValidUntil *time.Time `json:"validUntil"`
	CreatedAt  time.Time  `json:"createdAt"`
}

func queryEvidenceValidity(t *testing.T, c *testutil.Client, evidenceID string) evidenceValidity {
	t.Helper()

	var result struct {
		Node evidenceValidity `json:"node"`
	}

	err := c.Execute(`
		query($id: ID!) {
			node(id: $id) {
				... on Evidence {
					period { start end }
					validUntil
					createdAt
				}
			}
		}
	`, map[string]any{"id": evidenceID}, &result)
	require.NoError(t, err)

	return result.Node
}

func updateEvidenceValidity(c *testutil.Client, input map[string]any) (evidenceValidity, error) {
	var result struct {
		UpdateEvidence struct {
			Evidence evidenceValidity `json:"evidence"`
		} `json:"updateEvidence"`
	}

	err := c.Execute(`
		mutation($input: UpdateEvidenceInput!) {
			updateEvidence(input: $input) {
				evidence {
					period { start end }
					validUntil
					createdAt
				}
			}
		}
	`, map[string]any{"input": input}, &result)

	return result.UpdateEvidence.Evidence, err
}

func TestInternalControlEvidence_ValidUntil(t *testing.T) {
	t.Parallel()

	t.Run("defaults to one evidence cadence after upload", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"evidenceCadence": "P3M"})
		evidence := uploadInternalControlEvidence(t, owner, internalControlID, "access-review.pdf")

		validity := queryEvidenceValidity(t, owner, evidence.ID)
		require.NotNil(t, validity.ValidUntil)
		assert.WithinDuration(t, validity.CreatedAt.AddDate(0, 3, 0), *validity.ValidUntil, time.Second)
		assert.Nil(t, validity.Period)
	})

	t.Run("is empty without an evidence cadence", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		internalControlID := factory.CreateInternalControl(owner)
		evidence := uploadInternalControlEvidence(t, owner, internalControlID, "policy.pdf")

		assert.Nil(t, queryEvidenceValidity(t, owner, evidence.ID).ValidUntil)
	})
}

func TestInternalControlEvidence_UpdateValidity(t *testing.T) {
	t.Parallel()

	t.Run("sets and clears the period and valid until", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"evidenceCadence": "P1M"})
		evidence := uploadInternalControlEvidence(t, owner, internalControlID, "q1-review.pdf")

		updated, err := updateEvidenceValidity(owner, map[string]any{
			"id": evidence.ID,
			"period": map[string]any{
				"start": "2026-01-01T00:00:00Z",
				"end":   "2026-03-31T00:00:00Z",
			},
			"validUntil": "2026-06-30T00:00:00Z",
		})
		require.NoError(t, err)
		require.NotNil(t, updated.Period)
		require.NotNil(t, updated.Period.Start)
		require.NotNil(t, updated.Period.End)
		assert.Equal(t, "2026-01-01", updated.Period.Start.UTC().Format(time.DateOnly))
		assert.Equal(t, "2026-03-31", updated.Period.End.UTC().Format(time.DateOnly))
		require.NotNil(t, updated.ValidUntil)
		assert.Equal(t, "2026-06-30", updated.ValidUntil.UTC().Format(time.DateOnly))

		updated, err = updateEvidenceValidity(owner, map[string]any{
			"id":         evidence.ID,
			"validUntil": nil,
		})
		require.NoError(t, err)
		assert.Nil(t, updated.ValidUntil)
		require.NotNil(t, updated.Period, "an omitted period stays unchanged")
		require.NotNil(t, updated.Period.Start)
		assert.Equal(t, "2026-01-01", updated.Period.Start.UTC().Format(time.DateOnly))

		persisted := queryEvidenceValidity(t, owner, evidence.ID)
		assert.Nil(t, persisted.ValidUntil)
		require.NotNil(t, persisted.Period)

		updated, err = updateEvidenceValidity(owner, map[string]any{
			"id":     evidence.ID,
			"period": map[string]any{"start": nil, "end": nil},
		})
		require.NoError(t, err)
		assert.Nil(t, updated.Period)
		assert.Nil(t, queryEvidenceValidity(t, owner, evidence.ID).Period)
	})

	t.Run("rejects a period end before its start", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		internalControlID := factory.CreateInternalControl(owner)
		evidence := uploadInternalControlEvidence(t, owner, internalControlID, "export.pdf")

		_, err := updateEvidenceValidity(owner, map[string]any{
			"id": evidence.ID,
			"period": map[string]any{
				"start": "2026-04-01T00:00:00Z",
				"end":   "2026-03-31T00:00:00Z",
			},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "period end before start must be rejected")
	})

	t.Run("viewer cannot update", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		viewer := testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
		internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"evidenceCadence": "P1M"})
		evidence := uploadInternalControlEvidence(t, owner, internalControlID, "viewer.pdf")

		_, err := updateEvidenceValidity(viewer, map[string]any{
			"id":         evidence.ID,
			"validUntil": nil,
		})
		testutil.RequireForbiddenError(t, err, "viewer cannot update evidence validity")
		assert.NotNil(t, queryEvidenceValidity(t, owner, evidence.ID).ValidUntil)
	})

	t.Run("another organization cannot update", func(t *testing.T) {
		t.Parallel()
		owner := testutil.NewClient(t, testutil.RoleOwner)
		otherOwner := testutil.NewClient(t, testutil.RoleOwner)
		internalControlID := factory.CreateInternalControl(owner, factory.Attrs{"evidenceCadence": "P1M"})
		evidence := uploadInternalControlEvidence(t, owner, internalControlID, "tenant.pdf")

		_, err := updateEvidenceValidity(otherOwner, map[string]any{
			"id":         evidence.ID,
			"validUntil": nil,
		})
		testutil.RequireForbiddenError(t, err, "another organization cannot update evidence validity")
		assert.NotNil(t, queryEvidenceValidity(t, owner, evidence.ID).ValidUntil)
	})
}
