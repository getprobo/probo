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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

type auditLogChangeNode struct {
	ChangeType   string         `json:"changeType"`
	ResourceType string         `json:"resourceType"`
	ResourceID   string         `json:"resourceId"`
	Before       map[string]any `json:"before"`
	After        map[string]any `json:"after"`
}

type auditLogEntryWithChanges struct {
	ID         string               `json:"id"`
	Action     string               `json:"action"`
	ResourceID string               `json:"resourceId"`
	Changes    []auditLogChangeNode `json:"changes"`
}

const auditLogEntriesWithChangesQuery = `
	query($orgId: ID!, $filter: AuditLogEntryFilter) {
		node(id: $orgId) {
			... on Organization {
				auditLogEntries(first: 50, filter: $filter) {
					edges {
						node {
							id
							action
							resourceId
							changes {
								changeType
								resourceType
								resourceId
								before
								after
							}
						}
					}
				}
			}
		}
	}
`

func listAuditLogEntriesWithChanges(
	t *testing.T,
	client *testutil.Client,
	filter map[string]any,
) []auditLogEntryWithChanges {
	t.Helper()

	var result struct {
		Node struct {
			AuditLogEntries struct {
				Edges []struct {
					Node auditLogEntryWithChanges `json:"node"`
				} `json:"edges"`
			} `json:"auditLogEntries"`
		} `json:"node"`
	}

	client.MustExecute(
		auditLogEntriesWithChangesQuery,
		map[string]any{
			"orgId":  client.GetOrganizationID().String(),
			"filter": filter,
		},
		&result,
	)

	entries := make([]auditLogEntryWithChanges, len(result.Node.AuditLogEntries.Edges))
	for i, edge := range result.Node.AuditLogEntries.Edges {
		entries[i] = edge.Node
	}

	return entries
}

// latestAuditLogEntry returns the most recent entry of the action.
func latestAuditLogEntry(
	t *testing.T,
	client *testutil.Client,
	action string,
) auditLogEntryWithChanges {
	t.Helper()

	entries := listAuditLogEntriesWithChanges(t, client, map[string]any{"action": action})
	require.NotEmpty(t, entries, "expected an audit log entry for %s", action)

	return entries[0]
}

func updateThirdParty(t *testing.T, client *testutil.Client, input map[string]any) {
	t.Helper()

	var result struct{}

	client.MustExecute(
		`mutation($input: UpdateThirdPartyInput!) {
			updateThirdParty(input: $input) { thirdParty { id } }
		}`,
		map[string]any{"input": input},
		&result,
	)
}

func TestAuditLogChanges_ThirdPartyLifecycle(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	name := factory.SafeName("Before")
	renamed := factory.SafeName("After")
	id := factory.NewThirdParty(owner).WithName(name).Create()

	created := latestAuditLogEntry(t, owner, "core:thirdParty:create")
	require.NotEmpty(t, created.Changes)
	assert.Equal(t, "CREATED", created.Changes[0].ChangeType)
	assert.Equal(t, "ThirdParty", created.Changes[0].ResourceType)
	assert.Equal(t, id, created.Changes[0].ResourceID, "a create names the new resource")
	assert.Nil(t, created.Changes[0].Before)
	assert.Equal(t, name, created.Changes[0].After["name"])

	updateThirdParty(t, owner, map[string]any{"id": id, "name": renamed})

	updated := latestAuditLogEntry(t, owner, "core:thirdParty:update")
	require.Len(t, updated.Changes, 1)
	assert.Equal(
		t,
		auditLogChangeNode{
			ChangeType:   "UPDATED",
			ResourceType: "ThirdParty",
			ResourceID:   id,
			Before:       map[string]any{"name": name},
			After:        map[string]any{"name": renamed},
		},
		updated.Changes[0],
		"only the changed field is recorded",
	)

	updateThirdParty(t, owner, map[string]any{"id": id, "name": renamed})

	unchanged := latestAuditLogEntry(t, owner, "core:thirdParty:update")
	require.NotEqual(t, updated.ID, unchanged.ID)
	assert.Empty(t, unchanged.Changes, "an update that changes nothing records nothing")

	var deleteResult struct{}

	owner.MustExecute(
		`mutation($input: DeleteThirdPartyInput!) {
			deleteThirdParty(input: $input) { deletedThirdPartyId }
		}`,
		map[string]any{"input": map[string]any{"thirdPartyId": id}},
		&deleteResult,
	)

	deleted := latestAuditLogEntry(t, owner, "core:thirdParty:delete")

	var change *auditLogChangeNode

	for i := range deleted.Changes {
		if deleted.Changes[i].ResourceID == id {
			change = &deleted.Changes[i]
		}
	}

	require.NotNil(t, change)
	assert.Equal(t, "DELETED", change.ChangeType)
	assert.Equal(t, renamed, change.Before["name"])
	assert.Nil(t, change.After)
}

func TestAuditLogChanges_FailedWriteRecordsNothing(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	id := factory.NewThirdParty(owner).WithName(factory.SafeName("Invalid")).Create()

	_ = owner.ExecuteShouldFail(
		`mutation($input: UpdateThirdPartyInput!) {
			updateThirdParty(input: $input) { thirdParty { id } }
		}`,
		map[string]any{"input": map[string]any{"id": id, "name": "", "description": "ignored"}},
	)

	for _, entry := range listAuditLogEntriesWithChanges(
		t,
		owner,
		map[string]any{"action": "core:thirdParty:update"},
	) {
		assert.Empty(t, entry.Changes)
	}
}

func TestAuditLogChanges_LinkedResources(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	riskID := factory.NewRisk(owner).Create()
	documentID := factory.NewDocument(owner).WithTitle("Audited link").Create()

	var result struct{}

	owner.MustExecute(
		`mutation($input: CreateRiskDocumentMappingInput!) {
			createRiskDocumentMapping(input: $input) { riskEdge { node { id } } }
		}`,
		map[string]any{"input": map[string]any{"riskId": riskID, "documentId": documentID}},
		&result,
	)

	entries := listAuditLogEntriesWithChanges(
		t,
		owner,
		map[string]any{"actionPrefix": "risk-management:risk:create-document-mapping"},
	)
	require.NotEmpty(t, entries)
	require.Len(t, entries[0].Changes, 1)
	assert.Equal(t, "CREATED", entries[0].Changes[0].ChangeType)
	assert.Equal(t, riskID, entries[0].Changes[0].After["risk_id"])
	assert.Equal(t, documentID, entries[0].Changes[0].After["document_id"])
}

func TestAuditLogChanges_BulkWriteUsesEachResourceEntry(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	first := factory.NewDocument(owner).WithTitle("Bulk first").Create()
	second := factory.NewDocument(owner).WithTitle("Bulk second").Create()

	var result struct{}

	owner.MustExecute(
		`mutation($input: BulkPublishDocumentsInput!) {
			bulkPublishDocuments(input: $input) { documents { id } }
		}`,
		map[string]any{"input": map[string]any{
			"documentIds": []string{first, second},
			"minor":       false,
			"changelog":   "Bulk audit",
		}},
		&result,
	)

	entries := listAuditLogEntriesWithChanges(
		t,
		owner,
		map[string]any{"action": "core:document-version:publish"},
	)
	require.Len(t, entries, 2)

	for _, entry := range entries {
		require.NotEmpty(t, entry.Changes)

		var ownDocument bool

		for _, change := range entry.Changes {
			switch change.ResourceType {
			case "Document":
				assert.Equal(t, entry.ResourceID, change.ResourceID)

				ownDocument = true
			case "DocumentVersion":
				if documentID, ok := change.After["document_id"]; ok {
					assert.Equal(t, entry.ResourceID, documentID)
				}
			}
		}

		assert.True(t, ownDocument, "the entry must hold its own document")
	}
}

func TestAuditLogChanges_SecretsAreNotRecorded(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	createWebhookSubscription(
		t,
		owner,
		"https://example.com/audited-webhook",
		[]string{"THIRD_PARTY_CREATED"},
	)

	entries := listAuditLogEntriesWithChanges(
		t,
		owner,
		map[string]any{"action": "core:webhook-subscription:create"},
	)
	require.NotEmpty(t, entries)
	require.Len(t, entries[0].Changes, 1)

	after := entries[0].Changes[0].After
	assert.Equal(t, "https://example.com/audited-webhook", after["endpoint_url"])
	assert.Len(t, after, 2, "only the endpoint and its events are recorded")
	assert.NotContains(t, after, "encrypted_signing_secret")
}

func TestAuditLogChanges_ConnectAPI(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	name := factory.SafeName("Connect")
	id := factory.NewThirdParty(owner).WithName(name).Create()
	entryID := latestAuditLogEntry(t, owner, "core:thirdParty:create").ID

	var result struct {
		Node auditLogEntryWithChanges `json:"node"`
	}

	require.NoError(
		t,
		owner.ExecuteConnect(
			`query($id: ID!) {
				node(id: $id) {
					... on AuditLogEntry {
						id
						changes { changeType resourceType resourceId before after }
					}
				}
			}`,
			map[string]any{"id": entryID},
			&result,
		),
	)
	require.NotEmpty(t, result.Node.Changes)
	assert.Equal(t, id, result.Node.Changes[0].ResourceID)
	assert.Equal(t, name, result.Node.Changes[0].After["name"])
}

func TestAuditLogChanges_TenantIsolation(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	stranger := testutil.NewClient(t, testutil.RoleOwner)

	factory.NewThirdParty(owner).WithName(factory.SafeName("Private")).Create()
	entryID := latestAuditLogEntry(t, owner, "core:thirdParty:create").ID

	var result struct{}

	err := stranger.Execute(
		`query($id: ID!) {
			node(id: $id) {
				... on AuditLogEntry { id changes { before after } }
			}
		}`,
		map[string]any{"id": entryID},
		&result,
	)
	testutil.RequireForbiddenError(t, err, "must not read another organization's changes")

	require.NoError(
		t,
		owner.Execute(
			`query($id: ID!) { node(id: $id) { ... on AuditLogEntry { id } } }`,
			map[string]any{"id": entryID},
			&result,
		),
		"the owner can load the same entry",
	)
}

func TestAuditLogChanges_CLI(t *testing.T) {
	t.Parallel()

	session := newPRBSession(t)
	name := factory.SafeName("cli-audit")

	session.must("framework", "create", "--org", session.orgID, "--name", name)

	var entries []struct {
		ID     string `json:"id"`
		Action string `json:"action"`
	}

	require.NoError(
		t,
		json.Unmarshal(
			[]byte(session.must("audit-log", "list", "--org", session.orgID, "--action", "core:framework:create", "--json")),
			&entries,
		),
	)
	require.NotEmpty(t, entries)

	assert.Contains(t, session.must("audit-log", "view", entries[0].ID), name)

	var view struct {
		Changes []auditLogChangeNode `json:"changes"`
	}

	require.NoError(
		t,
		json.Unmarshal([]byte(session.must("audit-log", "view", entries[0].ID, "--json")), &view),
	)
	require.NotEmpty(t, view.Changes)
	assert.Equal(t, name, view.Changes[0].After["name"])
}
