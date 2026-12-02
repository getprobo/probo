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
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
)

const (
	createWebhookSubscriptionMutation = `
		mutation CreateWebhookSubscription($input: CreateWebhookSubscriptionInput!) {
			createWebhookSubscription(input: $input) {
				webhookSubscriptionEdge {
					node {
						id
						endpointUrl
						selectedEvents
						createdAt
						updatedAt
					}
				}
			}
		}
	`

	updateWebhookSubscriptionMutation = `
		mutation UpdateWebhookSubscription($input: UpdateWebhookSubscriptionInput!) {
			updateWebhookSubscription(input: $input) {
				webhookSubscription {
					id
					endpointUrl
					selectedEvents
					createdAt
					updatedAt
				}
			}
		}
	`

	deleteWebhookSubscriptionMutation = `
		mutation DeleteWebhookSubscription($input: DeleteWebhookSubscriptionInput!) {
			deleteWebhookSubscription(input: $input) {
				deletedWebhookSubscriptionId
			}
		}
	`

	webhookSubscriptionNodeQuery = `
		query WebhookSubscriptionNode($id: ID!) {
			node(id: $id) {
				... on WebhookSubscription {
					id
					endpointUrl
					selectedEvents
					createdAt
					updatedAt
					signingSecret
					organization {
						id
					}
					permission(action: "core:webhook-subscription:update")
					events(first: 10) {
						totalCount
						edges {
							node {
								id
								webhookSubscriptionId
								status
								createdAt
								payload
							}
						}
					}
				}
			}
		}
	`

	webhookSubscriptionEventsFilterQuery = `
		query WebhookSubscriptionEventsFilter($id: ID!, $filter: WebhookEventFilter) {
			node(id: $id) {
				... on WebhookSubscription {
					events(first: 50, filter: $filter) {
						totalCount
						edges {
							node {
								id
								status
							}
						}
					}
				}
			}
		}
	`

	organizationWebhookSubscriptionsQuery = `
		query OrganizationWebhookSubscriptions($id: ID!) {
			node(id: $id) {
				... on Organization {
					webhookSubscriptions(first: 50) {
						totalCount
						edges {
							node {
								id
								endpointUrl
							}
						}
					}
				}
			}
		}
	`
)

type (
	webhookSubscriptionNode struct {
		ID             string    `json:"id"`
		EndpointURL    string    `json:"endpointUrl"`
		SelectedEvents []string  `json:"selectedEvents"`
		CreatedAt      time.Time `json:"createdAt"`
		UpdatedAt      time.Time `json:"updatedAt"`
	}

	webhookSubscriptionDetail struct {
		webhookSubscriptionNode
		SigningSecret string `json:"signingSecret"`
		Organization  struct {
			ID string `json:"id"`
		} `json:"organization"`
		Permission bool `json:"permission"`
		Events     struct {
			TotalCount int `json:"totalCount"`
			Edges      []struct {
				Node struct {
					ID                    string    `json:"id"`
					WebhookSubscriptionID string    `json:"webhookSubscriptionId"`
					Status                string    `json:"status"`
					CreatedAt             time.Time `json:"createdAt"`
					Payload               *string   `json:"payload"`
				} `json:"node"`
			} `json:"edges"`
		} `json:"events"`
	}

	webhookSubscriptionNodeResponse struct {
		Node *webhookSubscriptionDetail `json:"node"`
	}

	organizationWebhookSubscriptionsResponse struct {
		Node struct {
			WebhookSubscriptions struct {
				TotalCount int `json:"totalCount"`
				Edges      []struct {
					Node struct {
						ID          string `json:"id"`
						EndpointURL string `json:"endpointUrl"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"webhookSubscriptions"`
		} `json:"node"`
	}
)

// FTR: unroutableWebhookEndpoint returns a syntactically valid HTTPS URL that should
// not accept deliveries, keeping webhook worker attempts bounded.
func unroutableWebhookEndpoint(t *testing.T) string {
	t.Helper()

	endpoint := url.URL{
		Scheme: "https",
		Host:   "example.invalid",
		Path:   "/" + factory.SafeName("webhook"),
	}

	return endpoint.String()
}

func thirdPartyWebhookEventTypes() []string {
	return []string{
		"THIRD_PARTY_CREATED",
		"THIRD_PARTY_UPDATED",
		"THIRD_PARTY_DELETED",
	}
}

func createWebhookSubscription(
	t *testing.T,
	client *testutil.Client,
	endpointURL string,
	selectedEvents []string,
) webhookSubscriptionNode {
	t.Helper()

	var result struct {
		CreateWebhookSubscription struct {
			WebhookSubscriptionEdge struct {
				Node webhookSubscriptionNode `json:"node"`
			} `json:"webhookSubscriptionEdge"`
		} `json:"createWebhookSubscription"`
	}

	err := client.Execute(
		createWebhookSubscriptionMutation,
		map[string]any{
			"input": map[string]any{
				"organizationId": client.GetOrganizationID().String(),
				"endpointUrl":    endpointURL,
				"selectedEvents": selectedEvents,
			},
		},
		&result,
	)
	require.NoError(t, err, "create webhook subscription")

	node := result.CreateWebhookSubscription.WebhookSubscriptionEdge.Node
	require.NotEmpty(t, node.ID)

	subscriptionID := node.ID

	t.Cleanup(func() {
		bestEffortDeleteWebhookSubscription(client, subscriptionID)
	})

	return node
}

func bestEffortDeleteWebhookSubscription(
	client *testutil.Client,
	subscriptionID string,
) {
	_, err := client.Do(
		deleteWebhookSubscriptionMutation,
		map[string]any{
			"input": map[string]any{
				"webhookSubscriptionId": subscriptionID,
			},
		},
	)
	if err == nil {
		return
	}

	if gqlErrors, ok := errors.AsType[testutil.GraphQLErrors](err); ok {
		for _, gqlErr := range gqlErrors {
			if gqlErr.Code() == "NOT_FOUND" {
				return
			}
		}
	}
}

func requireWebhookEventsEventually(
	t *testing.T,
	client *testutil.Client,
	subscriptionID string,
	minCount int,
) webhookSubscriptionNodeResponse {
	t.Helper()

	var (
		last    webhookSubscriptionNodeResponse
		lastErr error
	)

	ok := testutil.Poll(
		t,
		90*time.Second,
		500*time.Millisecond,
		func() bool {
			lastErr = client.Execute(
				webhookSubscriptionNodeQuery,
				map[string]any{"id": subscriptionID},
				&last,
			)
			if lastErr != nil || last.Node == nil || last.Node.Events.TotalCount < minCount {
				return false
			}

			return true
		},
	)
	if !ok {
		require.NoError(t, lastErr, "last webhook event query failed")
		require.FailNow(t, "webhook event did not appear")
	}

	return last
}

func loadWebhookSubscriptionNode(
	t *testing.T,
	client *testutil.Client,
	subscriptionID string,
) webhookSubscriptionNodeResponse {
	t.Helper()

	var result webhookSubscriptionNodeResponse

	err := client.Execute(
		webhookSubscriptionNodeQuery,
		map[string]any{"id": subscriptionID},
		&result,
	)
	require.NoError(t, err)
	require.NotNil(t, result.Node)

	return result
}

func webhookEventPayloads(
	t *testing.T,
	result webhookSubscriptionNodeResponse,
) ([]string, []map[string]any) {
	t.Helper()

	require.NotNil(t, result.Node)
	require.NotEmpty(t, result.Node.Events.Edges)

	eventTypes := make([]string, 0, len(result.Node.Events.Edges))
	payloads := make([]map[string]any, 0, len(result.Node.Events.Edges))

	for _, edge := range result.Node.Events.Edges {
		require.NotNil(t, edge.Node.Payload)

		var payload map[string]any
		require.NoError(t, json.Unmarshal([]byte(*edge.Node.Payload), &payload))

		eventType, ok := payload["eventType"].(string)
		require.True(t, ok, "webhook payload eventType must be a string")

		eventTypes = append(eventTypes, eventType)
		payloads = append(payloads, payload)
	}

	return eventTypes, payloads
}

func webhookPayloadByEventType(
	t *testing.T,
	payloads []map[string]any,
	eventType string,
) map[string]any {
	t.Helper()

	for _, payload := range payloads {
		if payload["eventType"] == eventType {
			return payload
		}
	}

	require.FailNow(t, "webhook event payload not found", "event type: %s", eventType)

	return nil
}

func organizationContainsWebhookSubscription(
	t *testing.T,
	client *testutil.Client,
	orgID string,
	subscriptionID string,
) bool {
	t.Helper()

	var result organizationWebhookSubscriptionsResponse

	err := client.Execute(
		organizationWebhookSubscriptionsQuery,
		map[string]any{"id": orgID},
		&result,
	)
	require.NoError(t, err)

	for _, edge := range result.Node.WebhookSubscriptions.Edges {
		if edge.Node.ID == subscriptionID {
			return true
		}
	}

	return false
}

func assertWebhookActor(t *testing.T, client *testutil.Client, payload map[string]any) {
	t.Helper()

	actor, ok := payload["actor"].(map[string]any)
	require.True(t, ok, "webhook payload must include an actor object")

	const query = `
		query($id: ID!) {
			node(id: $id) {
				... on Profile {
					id
					fullName
					emailAddress
				}
			}
		}
	`

	var profile struct {
		Node struct {
			ID           string `json:"id"`
			FullName     string `json:"fullName"`
			EmailAddress string `json:"emailAddress"`
		} `json:"node"`
	}

	err := client.Execute(
		query,
		map[string]any{"id": client.GetProfileID().String()},
		&profile,
	)
	require.NoError(t, err)

	assert.Equal(t, profile.Node.ID, actor["id"])
	assert.Equal(t, profile.Node.FullName, actor["fullName"])
	email, ok := actor["emailAddress"].(string)
	require.True(t, ok)
	testutil.AssertEqualEmail(t, email, profile.Node.EmailAddress)
	assert.Equal(t, string(client.GetRole()), actor["role"])
}
