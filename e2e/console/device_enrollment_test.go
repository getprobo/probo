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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/e2e/internal/factory"
	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/internal/test"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

const (
	enrollDeviceMutation = `
		mutation EnrollDevice($input: EnrollDeviceInput!) {
			enrollDevice(input: $input) {
				enrollmentToken
				serverUrl
				enrollmentUrl
				device { id }
			}
		}`

	createDeviceMutation = `
		mutation CreateDevice($input: CreateDeviceInput!) {
			createDevice(input: $input) {
				enrollmentToken
				serverUrl
				enrollmentUrl
				device { id }
			}
		}`

	revokeDevicesMutation = `
		mutation RevokeDevices($input: RevokeDevicesInput!) {
			revokeDevices(input: $input) {
				devices { id state }
			}
		}`

	deleteDevicesMutation = `
		mutation DeleteDevices($input: DeleteDevicesInput!) {
			deleteDevices(input: $input) {
				deletedDeviceIds
			}
		}`

	devicePermissionQuery = `
		query DevicePermission($orgId: ID!) {
			node(id: $orgId) {
				... on Organization {
					canEnrollDevice: permission(action: "itam:device:enroll")
				}
			}
		}`

	connectEnrollPermissionQuery = `
		query ConnectEnrollPermission {
			viewer {
				profiles(first: 100, filter: { states: [ACTIVE] }) {
					edges {
						node {
							organization {
								id
								canEnrollDevice: permission(action: "itam:device:enroll")
							}
						}
					}
				}
			}
		}`

	getDeviceQuery = `
		query GetDevice($id: ID!) {
			node(id: $id) {
				... on Device {
					id
					state
					owner {
						id
						fullName
					}
				}
			}
		}`

	listDevicesQuery = `
		query ListDevices($orgId: ID!) {
			node(id: $orgId) {
				... on Organization {
					devices(first: 1) {
						totalCount
					}
				}
			}
		}`

	listEnrolledDevicesQuery = `
		query ListEnrolledDevices($orgId: ID!) {
			viewer {
				enrolledDevices(organizationId: $orgId, first: 100) {
					edges {
						node {
							id
							state
						}
					}
				}
			}
		}`

	getEnrolledDeviceQuery = `
		query GetEnrolledDevice($id: ID!) {
			viewer {
				enrolledDevice(id: $id) {
					id
					state
					hostname
				}
			}
		}`

	devicePostureReportsQuery = `
		query DevicePostureReports($id: ID!) {
			node(id: $id) {
				... on Device {
					latestPostures {
						id
						checkKey
						status
						value { kind text number }
					}
					postureReports(first: 10) {
						totalCount
						edges {
							cursor
							node {
								id
								createdAt
								postures {
									id
									checkKey
									value { kind text number }
								}
							}
						}
					}
				}
			}
		}`
)

type devicePostureValue struct {
	Kind   string `json:"kind"`
	Text   string `json:"text"`
	Number *int   `json:"number"`
}

type devicePostureReportsResult struct {
	Node struct {
		LatestPostures []struct {
			ID       string             `json:"id"`
			CheckKey string             `json:"checkKey"`
			Status   string             `json:"status"`
			Value    devicePostureValue `json:"value"`
		} `json:"latestPostures"`
		PostureReports struct {
			TotalCount int `json:"totalCount"`
			Edges      []struct {
				Cursor string `json:"cursor"`
				Node   struct {
					ID        string `json:"id"`
					CreatedAt string `json:"createdAt"`
					Postures  []struct {
						ID       string             `json:"id"`
						CheckKey string             `json:"checkKey"`
						Value    devicePostureValue `json:"value"`
					} `json:"postures"`
				} `json:"node"`
			} `json:"edges"`
		} `json:"postureReports"`
	} `json:"node"`
}

type enrollDeviceResult struct {
	EnrollDevice struct {
		EnrollmentToken string `json:"enrollmentToken"`
		ServerURL       string `json:"serverUrl"`
		EnrollmentURL   string `json:"enrollmentUrl"`
		Device          struct {
			ID string `json:"id"`
		} `json:"device"`
	} `json:"enrollDevice"`
}

type createDeviceResult struct {
	CreateDevice struct {
		EnrollmentToken string `json:"enrollmentToken"`
		ServerURL       string `json:"serverUrl"`
		EnrollmentURL   string `json:"enrollmentUrl"`
		Device          struct {
			ID string `json:"id"`
		} `json:"device"`
	} `json:"createDevice"`
}

type enrollAPIResponse struct {
	APIKey string `json:"api_key"`
}

func exchangeEnrollmentToken(t *testing.T, token string) (int, enrollAPIResponse) {
	t.Helper()

	body, err := json.Marshal(map[string]string{"token": token})
	require.NoError(t, err)

	req, err := http.NewRequest(
		http.MethodPost,
		testutil.GetBaseURL()+"/api/agent/v1/enroll",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var payload enrollAPIResponse
	if resp.StatusCode == http.StatusOK {
		require.NoError(t, json.Unmarshal(raw, &payload))
	}

	return resp.StatusCode, payload
}

func assertEnrollmentURLs(t *testing.T, serverURL, enrollmentURL, enrollmentToken string) {
	t.Helper()

	require.Equal(t, testutil.GetBaseURL(), serverURL)

	parsed, err := url.Parse(enrollmentURL)
	require.NoError(t, err)
	require.Equal(t, "probo", parsed.Scheme)
	require.Equal(t, "enroll", parsed.Host)
	require.Equal(t, serverURL, parsed.Query().Get("server"))
	require.Equal(t, enrollmentToken, parsed.Query().Get("token"))
}

func enrollDevice(t *testing.T, client *testutil.Client, organizationID string) enrollDeviceResult {
	t.Helper()

	var result enrollDeviceResult
	client.MustExecute(enrollDeviceMutation, map[string]any{
		"input": map[string]any{
			"organizationId": organizationID,
		},
	}, &result)
	require.NotEmpty(t, result.EnrollDevice.EnrollmentToken)
	require.NotEmpty(t, result.EnrollDevice.Device.ID)
	assertEnrollmentURLs(
		t,
		result.EnrollDevice.ServerURL,
		result.EnrollDevice.EnrollmentURL,
		result.EnrollDevice.EnrollmentToken,
	)

	return result
}

func connectEnrollPermission(t *testing.T, client *testutil.Client, organizationID string) bool {
	t.Helper()

	var result struct {
		Viewer struct {
			Profiles struct {
				Edges []struct {
					Node struct {
						Organization struct {
							ID              string `json:"id"`
							CanEnrollDevice bool   `json:"canEnrollDevice"`
						} `json:"organization"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"profiles"`
		} `json:"viewer"`
	}

	err := client.ExecuteConnect(connectEnrollPermissionQuery, nil, &result)
	require.NoError(t, err)

	for _, edge := range result.Viewer.Profiles.Edges {
		if edge.Node.Organization.ID == organizationID {
			return edge.Node.Organization.CanEnrollDevice
		}
	}

	require.Fail(t, "organization not in unassumed connect profiles")

	return false
}

func activateEnrolledDevice(t *testing.T, enrollmentToken, hardwareUUID string) string {
	t.Helper()

	status, payload := exchangeEnrollmentToken(t, enrollmentToken)
	require.Equal(t, http.StatusOK, status)
	require.NotEmpty(t, payload.APIKey)

	body, err := json.Marshal(map[string]any{
		"hardware_uuid": hardwareUUID,
		"hostname":      "e2e-host",
		"platform":      "DARWIN",
		"os_version":    "14.0",
		"agent_version": "1.0.0",
	})
	require.NoError(t, err)

	req, err := http.NewRequest(
		http.MethodPost,
		testutil.GetBaseURL()+"/api/agent/v1/heartbeat",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", payload.APIKey))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var heartbeat struct {
		DeviceID string `json:"device_id"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&heartbeat))

	return heartbeat.DeviceID
}

func sendHeartbeat(t *testing.T, apiKey, hardwareUUID string) int {
	t.Helper()

	body, err := json.Marshal(map[string]any{
		"hardware_uuid": hardwareUUID,
		"hostname":      "e2e-host",
		"platform":      "DARWIN",
		"os_version":    "14.0",
		"agent_version": "1.0.0",
	})
	require.NoError(t, err)

	req, err := http.NewRequest(
		http.MethodPost,
		testutil.GetBaseURL()+"/api/agent/v1/heartbeat",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	return resp.StatusCode
}

func enrollAndActivateDevice(
	t *testing.T,
	client *testutil.Client,
	organizationID string,
) enrollDeviceResult {
	t.Helper()

	enrolled := enrollDevice(t, client, organizationID)
	activateEnrolledDevice(
		t,
		enrolled.EnrollDevice.EnrollmentToken,
		enrolled.EnrollDevice.Device.ID+"-hw",
	)

	return enrolled
}

func enrollActivateAndAuthenticateDevice(
	t *testing.T,
	client *testutil.Client,
	organizationID string,
) (enrollDeviceResult, string) {
	t.Helper()

	enrolled := enrollDevice(t, client, organizationID)

	status, payload := exchangeEnrollmentToken(
		t,
		enrolled.EnrollDevice.EnrollmentToken,
	)
	require.Equal(t, http.StatusOK, status)
	require.NotEmpty(t, payload.APIKey)

	require.Equal(
		t,
		http.StatusOK,
		sendHeartbeat(t, payload.APIKey, enrolled.EnrollDevice.Device.ID+"-hw"),
	)

	return enrolled, payload.APIKey
}

func reportPostures(t *testing.T, apiKey string, results []map[string]any) int {
	t.Helper()

	body, err := json.Marshal(map[string]any{
		"agent_version": "1.0.0",
		"results":       results,
	})
	require.NoError(t, err)

	req, err := http.NewRequest(
		http.MethodPost,
		testutil.GetBaseURL()+"/api/agent/v1/postures",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	return resp.StatusCode
}

func newPostureCorrelationID(t *testing.T, deviceID string) string {
	t.Helper()

	id, err := gid.ParseGID(deviceID)
	require.NoError(t, err)

	return gid.New(id.TenantID(), coredata.DevicePostureReportEntityType).String()
}

// ufwInactivePosture is the evidence a Linux host with a disabled firewall
// reports. The server must read it as OFF: "inactive" contains "active", so a
// substring test inverts the signal.
func ufwInactivePosture(
	observedAt time.Time,
	correlationID string,
) map[string]any {
	result := map[string]any{
		"check_key":   "FIREWALL_ENABLED",
		"status":      "FAIL",
		"observed_at": observedAt.Format(time.RFC3339Nano),
		"evidence": map[string]any{
			"backend": "ufw",
			"raw":     "Status: inactive",
		},
	}
	if correlationID != "" {
		result["correlation_id"] = correlationID
	}

	return result
}

func osVersionPosture(
	observedAt time.Time,
	version string,
	correlationID string,
) map[string]any {
	result := map[string]any{
		"check_key":   "OS_VERSION",
		"status":      "PASS",
		"observed_at": observedAt.Format(time.RFC3339Nano),
		"evidence": map[string]any{
			"pretty_name": version,
		},
	}
	if correlationID != "" {
		result["correlation_id"] = correlationID
	}

	return result
}

func createDevice(
	t *testing.T,
	client *testutil.Client,
	organizationID string,
	ownerProfileID *string,
) createDeviceResult {
	t.Helper()

	input := map[string]any{
		"organizationId": organizationID,
	}
	if ownerProfileID != nil {
		input["ownerId"] = *ownerProfileID
	}

	var result createDeviceResult
	client.MustExecute(createDeviceMutation, map[string]any{"input": input}, &result)
	require.NotEmpty(t, result.CreateDevice.EnrollmentToken)
	require.NotEmpty(t, result.CreateDevice.Device.ID)
	assertEnrollmentURLs(
		t,
		result.CreateDevice.ServerURL,
		result.CreateDevice.EnrollmentURL,
		result.CreateDevice.EnrollmentToken,
	)

	return result
}

func listEnrolledDeviceIDs(
	t *testing.T,
	client *testutil.Client,
	organizationID string,
) []string {
	t.Helper()

	var result struct {
		Viewer struct {
			EnrolledDevices struct {
				Edges []struct {
					Node struct {
						ID string `json:"id"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"enrolledDevices"`
		} `json:"viewer"`
	}
	client.MustExecute(listEnrolledDevicesQuery, map[string]any{"orgId": organizationID}, &result)

	ids := make([]string, len(result.Viewer.EnrolledDevices.Edges))
	for i, edge := range result.Viewer.EnrolledDevices.Edges {
		ids[i] = edge.Node.ID
	}

	return ids
}

func setupDeviceEnrollmentClients(t *testing.T) (
	owner, admin, employee, viewer *testutil.Client,
	orgID, ownerProfileID string,
) {
	t.Helper()

	owner = testutil.NewClient(t, testutil.RoleOwner)
	admin = testutil.NewClientInOrg(t, testutil.RoleAdmin, owner)
	employee = testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
	viewer = testutil.NewClientInOrg(t, testutil.RoleViewer, owner)
	orgID = owner.GetOrganizationID().String()
	ownerProfileID = owner.GetProfileID().String()

	return owner, admin, employee, viewer, orgID, ownerProfileID
}

func TestDeviceEnrollment(t *testing.T) {
	t.Parallel()

	sharedOwner, sharedAdmin, sharedEmployee, sharedViewer, orgID, ownerProfileID := setupDeviceEnrollmentClients(t)

	// Exercise the post-drain behavior for this isolated organization only.
	require.NoError(t, test.PGClient(t).WithConn(t.Context(), func(ctx context.Context, conn pg.Querier) error {
		_, err := conn.Exec(ctx, `UPDATE organizations SET agent_device_reuse_enabled = TRUE WHERE id = $1`, orgID)

		return err
	}))

	t.Run("enrollment token can be exchanged once", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrolled := enrollDevice(t, employee, orgID)

		status, payload := exchangeEnrollmentToken(t, enrolled.EnrollDevice.EnrollmentToken)
		require.Equal(t, http.StatusOK, status)
		require.NotEmpty(t, payload.APIKey)

		replayStatus, _ := exchangeEnrollmentToken(t, enrolled.EnrollDevice.EnrollmentToken)
		require.Equal(t, http.StatusUnauthorized, replayStatus)
	})

	t.Run("expired enrollment token returns gone", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrolled := enrollDevice(t, employee, orgID)

		err := test.PGClient(t).WithConn(
			context.Background(),
			func(ctx context.Context, conn pg.Querier) error {
				tag, err := conn.Exec(
					ctx,
					`
						UPDATE device_enrollment_tokens
						SET expires_at = $1
						WHERE device_id = $2
					`,
					time.Now().Add(-time.Hour),
					enrolled.EnrollDevice.Device.ID,
				)
				if err != nil {
					return err
				}

				if tag.RowsAffected() != 1 {
					return fmt.Errorf("expected 1 enrollment token update, got %d", tag.RowsAffected())
				}

				return nil
			},
		)
		require.NoError(t, err)

		status, _ := exchangeEnrollmentToken(t, enrolled.EnrollDevice.EnrollmentToken)
		require.Equal(t, http.StatusGone, status)
	})

	t.Run("revoked device enrollment token returns forbidden", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employee := sharedEmployee.ForTest(t)

		enrolled := enrollDevice(t, employee, orgID)

		owner.MustExecute(revokeDevicesMutation, map[string]any{
			"input": map[string]any{
				"deviceIds": []string{enrolled.EnrollDevice.Device.ID},
			},
		}, &struct {
			RevokeDevice struct {
				Device struct {
					State string `json:"state"`
				} `json:"device"`
			} `json:"revokeDevice"`
		}{})

		status, _ := exchangeEnrollmentToken(t, enrolled.EnrollDevice.EnrollmentToken)
		require.Equal(t, http.StatusForbidden, status)
	})

	t.Run("revoked device API key is rejected on heartbeat", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employee := sharedEmployee.ForTest(t)

		enrolled := enrollDevice(t, employee, orgID)
		status, payload := exchangeEnrollmentToken(t, enrolled.EnrollDevice.EnrollmentToken)
		require.Equal(t, http.StatusOK, status)
		require.NotEmpty(t, payload.APIKey)

		deviceID := enrolled.EnrollDevice.Device.ID
		require.Equal(t, http.StatusOK, sendHeartbeat(t, payload.APIKey, deviceID+"-hw"))

		owner.MustExecute(revokeDevicesMutation, map[string]any{
			"input": map[string]any{
				"deviceIds": []string{deviceID},
			},
		}, &struct {
			RevokeDevice struct {
				Device struct {
					State string `json:"state"`
				} `json:"device"`
			} `json:"revokeDevice"`
		}{})

		require.Equal(
			t,
			http.StatusUnauthorized,
			sendHeartbeat(t, payload.APIKey, deviceID+"-hw"),
		)
	})

	t.Run("re-enrollment succeeds after revoke with same hardware UUID", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employee := sharedEmployee.ForTest(t)

		enrolled := enrollAndActivateDevice(t, employee, orgID)
		hardwareUUID := enrolled.EnrollDevice.Device.ID + "-hw"

		owner.MustExecute(revokeDevicesMutation, map[string]any{
			"input": map[string]any{
				"deviceIds": []string{enrolled.EnrollDevice.Device.ID},
			},
		}, &struct {
			RevokeDevice struct {
				Device struct {
					State string `json:"state"`
				} `json:"device"`
			} `json:"revokeDevice"`
		}{})

		reEnrolled := enrollDevice(t, employee, orgID)
		deviceID := activateEnrolledDevice(t, reEnrolled.EnrollDevice.EnrollmentToken, hardwareUUID)
		require.Equal(t, enrolled.EnrollDevice.Device.ID, deviceID)

		var result struct {
			Node struct {
				ID    string `json:"id"`
				State string `json:"state"`
			} `json:"node"`
		}

		invitation := map[string]any{"id": reEnrolled.EnrollDevice.Device.ID}
		employee.MustExecute(getDeviceQuery, invitation, &result)
		require.Equal(t, deviceID, result.Node.ID)
		require.Equal(t, "ACTIVE", result.Node.State)

		var poll struct {
			Viewer struct {
				EnrolledDevice struct {
					ID    string `json:"id"`
					State string `json:"state"`
				} `json:"enrolledDevice"`
			} `json:"viewer"`
		}
		employee.MustExecute(getEnrolledDeviceQuery, invitation, &poll)
		require.Equal(t, deviceID, poll.Viewer.EnrolledDevice.ID)
		require.Equal(t, "ACTIVE", poll.Viewer.EnrolledDevice.State)

		_, err := owner.Do(getEnrolledDeviceQuery, invitation)
		require.Error(t, err)
	})

	t.Run("different owners and ambiguous hardware keep separate histories", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employee := sharedEmployee.ForTest(t)
		other := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		first := enrollAndActivateDevice(t, employee, orgID)
		hardwareUUID := first.EnrollDevice.Device.ID + "-hw"

		revoke := func(id string) {
			t.Helper()

			owner.MustExecute(revokeDevicesMutation, map[string]any{
				"input": map[string]any{"deviceIds": []string{id}},
			}, &struct{}{})
		}
		revoke(first.EnrollDevice.Device.ID)

		second := enrollDevice(t, other, orgID)
		secondID := activateEnrolledDevice(t, second.EnrollDevice.EnrollmentToken, hardwareUUID)
		require.Equal(t, second.EnrollDevice.Device.ID, secondID)
		_, err := other.Do(getDeviceQuery, map[string]any{"id": first.EnrollDevice.Device.ID})
		require.Error(t, err)
		revoke(secondID)

		third := enrollDevice(t, employee, orgID)
		thirdID := activateEnrolledDevice(t, third.EnrollDevice.EnrollmentToken, hardwareUUID)
		require.Equal(t, third.EnrollDevice.Device.ID, thirdID)
	})

	t.Run("second enrollment of the same hardware is discarded", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrolled, apiKey := enrollActivateAndAuthenticateDevice(t, employee, orgID)
		hardwareUUID := enrolled.EnrollDevice.Device.ID + "-hw"

		second := enrollDevice(t, employee, orgID)
		status, payload := exchangeEnrollmentToken(t, second.EnrollDevice.EnrollmentToken)
		require.Equal(t, http.StatusOK, status)
		require.NotEmpty(t, payload.APIKey)

		require.Equal(t, http.StatusConflict, sendHeartbeat(t, payload.APIKey, hardwareUUID))
		require.Equal(t, http.StatusUnauthorized, sendHeartbeat(t, payload.APIKey, hardwareUUID))
		require.Equal(t, http.StatusOK, sendHeartbeat(t, apiKey, hardwareUUID))

		_, err := employee.Do(getDeviceQuery, map[string]any{
			"id": second.EnrollDevice.Device.ID,
		})
		require.Error(t, err)
	})

	t.Run("owner can enroll device", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)

		enrollDevice(t, owner, orgID)
	})

	t.Run("admin can enroll device", func(t *testing.T) {
		t.Parallel()

		admin := sharedAdmin.ForTest(t)

		enrollDevice(t, admin, orgID)
	})

	t.Run("employee can enroll device", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrollDevice(t, employee, orgID)
	})

	t.Run("employee permission gate", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		var result struct {
			Node struct {
				CanEnrollDevice bool `json:"canEnrollDevice"`
			} `json:"node"`
		}
		employee.MustExecute(devicePermissionQuery, map[string]any{"orgId": orgID}, &result)
		require.True(t, result.Node.CanEnrollDevice)
	})

	t.Run("employee can read own device", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrolled := enrollDevice(t, employee, orgID)

		var result struct {
			Node struct {
				ID    string `json:"id"`
				State string `json:"state"`
			} `json:"node"`
		}
		employee.MustExecute(getDeviceQuery, map[string]any{"id": enrolled.EnrollDevice.Device.ID}, &result)
		require.Equal(t, enrolled.EnrollDevice.Device.ID, result.Node.ID)
		require.Equal(t, "PENDING", result.Node.State)
	})

	t.Run("employee cannot read another users device via node", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)

		employeeA := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		employeeB := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

		enrolledB := enrollDevice(t, employeeB, orgID)

		_, err := employeeA.Do(getDeviceQuery, map[string]any{
			"id": enrolledB.EnrollDevice.Device.ID,
		})
		testutil.RequireForbiddenError(t, err, "employee cannot read another users device via node")
	})

	t.Run("employee cannot list org devices", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		_, err := employee.Do(listDevicesQuery, map[string]any{"orgId": orgID})
		testutil.RequireForbiddenError(t, err, "employee should not list org devices")
	})

	t.Run("employee can list own enrolled devices", func(t *testing.T) {
		t.Parallel()

		_, _, employee, _, orgID, _ := setupDeviceEnrollmentClients(t)

		enrolled := enrollAndActivateDevice(t, employee, orgID)

		var result struct {
			Viewer struct {
				EnrolledDevices struct {
					Edges []struct {
						Node struct {
							ID    string `json:"id"`
							State string `json:"state"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"enrolledDevices"`
			} `json:"viewer"`
		}
		employee.MustExecute(listEnrolledDevicesQuery, map[string]any{"orgId": orgID}, &result)

		require.Len(t, result.Viewer.EnrolledDevices.Edges, 1)
		require.Equal(t, enrolled.EnrollDevice.Device.ID, result.Viewer.EnrolledDevices.Edges[0].Node.ID)
		require.Equal(t, "ACTIVE", result.Viewer.EnrolledDevices.Edges[0].Node.State)
	})

	t.Run("employee enrolled devices exclude pending devices", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrolled := enrollDevice(t, employee, orgID)

		ids := listEnrolledDeviceIDs(t, employee, orgID)
		require.NotContains(t, ids, enrolled.EnrollDevice.Device.ID)
	})

	t.Run("employee only sees own enrolled devices", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)

		employeeA := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		employeeB := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		employeeBID := employeeB.GetProfileID().String()

		enrolledA := enrollAndActivateDevice(t, employeeA, orgID)
		createdB := createDevice(t, owner, orgID, &employeeBID)
		activateEnrolledDevice(
			t,
			createdB.CreateDevice.EnrollmentToken,
			createdB.CreateDevice.Device.ID+"-hw",
		)

		var result struct {
			Viewer struct {
				EnrolledDevices struct {
					Edges []struct {
						Node struct {
							ID string `json:"id"`
						} `json:"node"`
					} `json:"edges"`
				} `json:"enrolledDevices"`
			} `json:"viewer"`
		}
		employeeA.MustExecute(listEnrolledDevicesQuery, map[string]any{"orgId": orgID}, &result)

		require.Len(t, result.Viewer.EnrolledDevices.Edges, 1)
		require.Equal(t, enrolledA.EnrollDevice.Device.ID, result.Viewer.EnrolledDevices.Edges[0].Node.ID)
	})

	t.Run("owner can list own enrolled devices", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)

		enrolled := enrollAndActivateDevice(t, owner, orgID)

		ids := listEnrolledDeviceIDs(t, owner, orgID)
		require.Contains(t, ids, enrolled.EnrollDevice.Device.ID)
	})

	t.Run("admin can list own enrolled devices", func(t *testing.T) {
		t.Parallel()

		admin := sharedAdmin.ForTest(t)

		enrolled := enrollAndActivateDevice(t, admin, orgID)

		ids := listEnrolledDeviceIDs(t, admin, orgID)
		require.Contains(t, ids, enrolled.EnrollDevice.Device.ID)
	})

	t.Run("owner only sees own enrolled devices", func(t *testing.T) {
		t.Parallel()

		owner, _, employee, _, orgID, _ := setupDeviceEnrollmentClients(t)

		enrolledOwner := enrollAndActivateDevice(t, owner, orgID)
		enrollDevice(t, employee, orgID)

		ids := listEnrolledDeviceIDs(t, owner, orgID)
		require.Len(t, ids, 1)
		require.Equal(t, enrolledOwner.EnrollDevice.Device.ID, ids[0])
	})

	t.Run("employee sees device when owner was set with profile id", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)

		employeeA := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		profileID := employeeA.GetProfileID().String()

		created := createDevice(t, owner, orgID, &profileID)
		activateEnrolledDevice(
			t,
			created.CreateDevice.EnrollmentToken,
			created.CreateDevice.Device.ID+"-hw",
		)

		ids := listEnrolledDeviceIDs(t, employeeA, orgID)
		require.Contains(t, ids, created.CreateDevice.Device.ID)

		var deviceResult struct {
			Node struct {
				Owner *struct {
					ID       string `json:"id"`
					FullName string `json:"fullName"`
				} `json:"owner"`
			} `json:"node"`
		}
		owner.MustExecute(
			getDeviceQuery,
			map[string]any{"id": created.CreateDevice.Device.ID},
			&deviceResult,
		)
		require.NotNil(t, deviceResult.Node.Owner)
		require.Equal(t, profileID, deviceResult.Node.Owner.ID)
		require.NotEmpty(t, deviceResult.Node.Owner.FullName)
	})

	t.Run("employee cannot revoke device", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrolled := enrollDevice(t, employee, orgID)

		_, err := employee.Do(revokeDevicesMutation, map[string]any{
			"input": map[string]any{
				"deviceIds": []string{enrolled.EnrollDevice.Device.ID},
			},
		})
		testutil.RequireForbiddenError(t, err, "employee should not revoke devices")
	})

	t.Run("employee cannot create device for another user", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		_, err := employee.Do(createDeviceMutation, map[string]any{
			"input": map[string]any{
				"organizationId": orgID,
				"ownerId":        ownerProfileID,
			},
		})
		testutil.RequireForbiddenError(t, err, "employee should not create device for another user")
	})

	t.Run("viewer cannot enroll device", func(t *testing.T) {
		t.Parallel()

		viewer := sharedViewer.ForTest(t)

		_, err := viewer.Do(enrollDeviceMutation, map[string]any{
			"input": map[string]any{
				"organizationId": orgID,
			},
		})
		testutil.RequireForbiddenError(t, err, "viewer should not enroll devices")
	})

	t.Run("unassumed session can poll own enrolledDevice", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrolled := enrollAndActivateDevice(t, employee, orgID)
		deviceID := enrolled.EnrollDevice.Device.ID

		unassumed := testutil.NewClientWithNewSession(t, employee)

		_, err := unassumed.Do(getDeviceQuery, map[string]any{"id": deviceID})
		testutil.RequireErrorCode(t, err, "ASSUMPTION_REQUIRED", "node get requires assumption")

		var result struct {
			Viewer struct {
				EnrolledDevice struct {
					ID    string `json:"id"`
					State string `json:"state"`
				} `json:"enrolledDevice"`
			} `json:"viewer"`
		}
		unassumed.MustExecute(getEnrolledDeviceQuery, map[string]any{"id": deviceID}, &result)
		require.Equal(t, deviceID, result.Viewer.EnrolledDevice.ID)
		require.Equal(t, "ACTIVE", result.Viewer.EnrolledDevice.State)
	})

	t.Run("unassumed session cannot read another users enrolledDevice", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)

		employeeA := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		employeeB := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

		enrolledB := enrollDevice(t, employeeB, orgID)

		unassumedA := testutil.NewClientWithNewSession(t, employeeA)

		_, err := unassumedA.Do(getEnrolledDeviceQuery, map[string]any{
			"id": enrolledB.EnrollDevice.Device.ID,
		})
		testutil.RequireErrorCode(t, err, "NOT_FOUND", "employee cannot read another users enrolledDevice")
	})

	t.Run("enrolledDevice does not disclose foreign org device existence", func(t *testing.T) {
		t.Parallel()

		employeeA := sharedEmployee.ForTest(t)
		_, _, employeeB, _, orgBID, _ := setupDeviceEnrollmentClients(t)

		enrolledB := enrollDevice(t, employeeB, orgBID)

		unassumedA := testutil.NewClientWithNewSession(t, employeeA)

		_, err := unassumedA.Do(getEnrolledDeviceQuery, map[string]any{
			"id": enrolledB.EnrollDevice.Device.ID,
		})
		testutil.RequireErrorCode(t, err, "NOT_FOUND", "foreign org enrolledDevice must look like not found")

		unknownID := gid.New(employeeA.GetOrganizationID().TenantID(), coredata.DeviceEntityType).String()
		_, err = unassumedA.Do(getEnrolledDeviceQuery, map[string]any{
			"id": unknownID,
		})
		testutil.RequireErrorCode(t, err, "NOT_FOUND", "unknown enrolledDevice must look like not found")
	})

	t.Run("owner retains admin access", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)

		created := createDevice(t, owner, orgID, nil)

		var deviceResult struct {
			Node struct {
				Owner *struct {
					FullName string `json:"fullName"`
				} `json:"owner"`
			} `json:"node"`
		}
		owner.MustExecute(
			getDeviceQuery,
			map[string]any{"id": created.CreateDevice.Device.ID},
			&deviceResult,
		)
		require.Nil(t, deviceResult.Node.Owner)

		var listResult struct {
			Node struct {
				Devices struct {
					TotalCount int `json:"totalCount"`
				} `json:"devices"`
			} `json:"node"`
		}
		owner.MustExecute(listDevicesQuery, map[string]any{"orgId": orgID}, &listResult)
		require.GreaterOrEqual(t, listResult.Node.Devices.TotalCount, 1)

		var revokeResult struct {
			RevokeDevices struct {
				Devices []struct {
					State string `json:"state"`
				} `json:"devices"`
			} `json:"revokeDevices"`
		}
		owner.MustExecute(revokeDevicesMutation, map[string]any{
			"input": map[string]any{
				"deviceIds": []string{created.CreateDevice.Device.ID},
			},
		}, &revokeResult)
		require.Len(t, revokeResult.RevokeDevices.Devices, 1)
		require.Equal(t, "REVOKED", revokeResult.RevokeDevices.Devices[0].State)
	})
}

func TestDeviceDelete(t *testing.T) {
	t.Parallel()

	sharedOwner, _, sharedEmployee, _, orgID, _ := setupDeviceEnrollmentClients(t)

	t.Run("cannot delete pending device", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		created := createDevice(t, owner, orgID, nil)

		_, err := owner.Do(deleteDevicesMutation, map[string]any{
			"input": map[string]any{
				"deviceIds": []string{created.CreateDevice.Device.ID},
			},
		})
		testutil.RequireErrorCode(t, err, "CONFLICT", "pending device must be revoked before delete")
	})

	t.Run("owner can delete revoked device", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		created := createDevice(t, owner, orgID, nil)
		deviceID := created.CreateDevice.Device.ID

		owner.MustExecute(revokeDevicesMutation, map[string]any{
			"input": map[string]any{"deviceIds": []string{deviceID}},
		}, &struct {
			RevokeDevice struct {
				Device struct {
					State string `json:"state"`
				} `json:"device"`
			} `json:"revokeDevice"`
		}{})

		var deleteResult struct {
			DeleteDevices struct {
				DeletedDeviceIds []string `json:"deletedDeviceIds"`
			} `json:"deleteDevices"`
		}
		owner.MustExecute(deleteDevicesMutation, map[string]any{
			"input": map[string]any{"deviceIds": []string{deviceID}},
		}, &deleteResult)
		require.Equal(t, []string{deviceID}, deleteResult.DeleteDevices.DeletedDeviceIds)

		_, err := owner.Do(getDeviceQuery, map[string]any{"id": deviceID})
		testutil.RequireErrorCode(t, err, "NOT_FOUND", "soft-deleted device must not be readable")
	})

	t.Run("cannot delete active device", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employee := sharedEmployee.ForTest(t)
		enrolled, _ := enrollActivateAndAuthenticateDevice(t, employee, orgID)

		_, err := owner.Do(deleteDevicesMutation, map[string]any{
			"input": map[string]any{
				"deviceIds": []string{enrolled.EnrollDevice.Device.ID},
			},
		})
		testutil.RequireErrorCode(t, err, "CONFLICT", "active device must not be deletable")
	})

	t.Run("employee cannot delete device", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employee := sharedEmployee.ForTest(t)
		created := createDevice(t, owner, orgID, nil)
		deviceID := created.CreateDevice.Device.ID

		owner.MustExecute(revokeDevicesMutation, map[string]any{
			"input": map[string]any{"deviceIds": []string{deviceID}},
		}, &struct {
			RevokeDevice struct {
				Device struct {
					State string `json:"state"`
				} `json:"device"`
			} `json:"revokeDevice"`
		}{})

		_, err := employee.Do(deleteDevicesMutation, map[string]any{
			"input": map[string]any{"deviceIds": []string{deviceID}},
		})
		testutil.RequireForbiddenError(t, err, "employee should not delete devices")
	})

	t.Run("owner can revoke and delete two devices", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		first := createDevice(t, owner, orgID, nil)
		second := createDevice(t, owner, orgID, nil)
		deviceIDs := []string{
			first.CreateDevice.Device.ID,
			second.CreateDevice.Device.ID,
		}

		var revokeResult struct {
			RevokeDevices struct {
				Devices []struct {
					ID    string `json:"id"`
					State string `json:"state"`
				} `json:"devices"`
			} `json:"revokeDevices"`
		}
		owner.MustExecute(revokeDevicesMutation, map[string]any{
			"input": map[string]any{"deviceIds": deviceIDs},
		}, &revokeResult)
		require.Len(t, revokeResult.RevokeDevices.Devices, 2)
		require.Equal(t, "REVOKED", revokeResult.RevokeDevices.Devices[0].State)
		require.Equal(t, "REVOKED", revokeResult.RevokeDevices.Devices[1].State)

		var deleteResult struct {
			DeleteDevices struct {
				DeletedDeviceIds []string `json:"deletedDeviceIds"`
			} `json:"deleteDevices"`
		}
		owner.MustExecute(deleteDevicesMutation, map[string]any{
			"input": map[string]any{"deviceIds": deviceIDs},
		}, &deleteResult)
		require.Equal(t, deviceIDs, deleteResult.DeleteDevices.DeletedDeviceIds)
	})

	t.Run("delete rolls back when one device is not revoked", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		revoked := createDevice(t, owner, orgID, nil)
		pending := createDevice(t, owner, orgID, nil)
		revokedID := revoked.CreateDevice.Device.ID
		pendingID := pending.CreateDevice.Device.ID

		owner.MustExecute(revokeDevicesMutation, map[string]any{
			"input": map[string]any{"deviceIds": []string{revokedID}},
		}, &struct{}{})

		_, err := owner.Do(deleteDevicesMutation, map[string]any{
			"input": map[string]any{"deviceIds": []string{revokedID, pendingID}},
		})
		testutil.RequireErrorCode(t, err, "CONFLICT", "one pending device must roll back the batch")

		var stillThere struct {
			Node struct {
				ID string `json:"id"`
			} `json:"node"`
		}
		owner.MustExecute(getDeviceQuery, map[string]any{"id": revokedID}, &stillThere)
		require.Equal(t, revokedID, stillThere.Node.ID)
	})

	t.Run("rejects an empty device id list", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)

		_, err := owner.Do(deleteDevicesMutation, map[string]any{
			"input": map[string]any{"deviceIds": []string{}},
		})
		testutil.RequireErrorCode(t, err, "INVALID", "an empty device id list must be rejected")
	})
}

func TestDeviceEnrollmentPermissionQueryShape(t *testing.T) {
	t.Parallel()

	owner, admin, employee, viewer, orgID, _ := setupDeviceEnrollmentClients(t)

	for _, tc := range []struct {
		name   string
		client *testutil.Client
	}{
		{name: "owner", client: owner},
		{name: "admin", client: admin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := tc.client.ForTest(t)
			resp, err := client.Do(devicePermissionQuery, map[string]any{"orgId": orgID})
			require.NoError(t, err)

			var result struct {
				Node struct {
					CanEnrollDevice bool `json:"canEnrollDevice"`
				} `json:"node"`
			}
			require.NoError(t, json.Unmarshal(resp.Data, &result))
			require.True(t, result.Node.CanEnrollDevice)
		})
	}

	t.Run("unassumed session can query enroll permission via connect", func(t *testing.T) {
		t.Parallel()

		unassumedEmployee := testutil.NewClientWithNewSession(t, employee)
		unassumedViewer := testutil.NewClientWithNewSession(t, viewer)

		require.True(t, connectEnrollPermission(t, unassumedEmployee, orgID))
		require.False(t, connectEnrollPermission(t, unassumedViewer, orgID))
	})
}

func TestDevicePostureReports(t *testing.T) {
	t.Parallel()

	sharedOwner, _, sharedEmployee, sharedViewer, orgID, _ := setupDeviceEnrollmentClients(t)

	t.Run("one agent run becomes one report", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employee := sharedEmployee.ForTest(t)

		enrolled, apiKey := enrollActivateAndAuthenticateDevice(t, employee, orgID)
		deviceID := enrolled.EnrollDevice.Device.ID

		observedAt := time.Now().UTC()
		correlationID := newPostureCorrelationID(t, deviceID)
		require.Equal(
			t,
			http.StatusNoContent,
			reportPostures(t, apiKey, []map[string]any{
				ufwInactivePosture(observedAt, correlationID),
				osVersionPosture(observedAt, "Ubuntu 24.04.2 LTS", correlationID),
			}),
		)

		var result devicePostureReportsResult
		owner.MustExecute(
			devicePostureReportsQuery,
			map[string]any{"id": deviceID},
			&result,
		)

		reports := result.Node.PostureReports
		require.Equal(t, 1, reports.TotalCount)
		require.Len(t, reports.Edges, 1)

		report := reports.Edges[0].Node
		require.Equal(t, correlationID, report.ID)
		require.NotEmpty(t, report.CreatedAt)
		require.NotEmpty(t, reports.Edges[0].Cursor)
		require.Len(t, report.Postures, 2)

		values := map[string]devicePostureValue{}
		for _, posture := range report.Postures {
			values[posture.CheckKey] = posture.Value
		}

		require.Equal(t, "OFF", values["FIREWALL_ENABLED"].Kind)
		require.Equal(t, "TEXT", values["OS_VERSION"].Kind)
		require.Equal(t, "Ubuntu 24.04.2 LTS", values["OS_VERSION"].Text)

		require.Len(t, result.Node.LatestPostures, 2)

		for _, posture := range result.Node.LatestPostures {
			require.Equal(
				t,
				values[posture.CheckKey].Kind,
				posture.Value.Kind,
				"latest posture and report disagree on %s",
				posture.CheckKey,
			)
		}
	})

	t.Run("legacy agent without correlation_id still groups one report", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employee := sharedEmployee.ForTest(t)

		enrolled, apiKey := enrollActivateAndAuthenticateDevice(t, employee, orgID)
		deviceID := enrolled.EnrollDevice.Device.ID

		observedAt := time.Now().UTC()
		require.Equal(
			t,
			http.StatusNoContent,
			reportPostures(t, apiKey, []map[string]any{
				ufwInactivePosture(observedAt, ""),
				osVersionPosture(observedAt, "Ubuntu 24.04.2 LTS", ""),
			}),
		)

		var result devicePostureReportsResult
		owner.MustExecute(
			devicePostureReportsQuery,
			map[string]any{"id": deviceID},
			&result,
		)

		reports := result.Node.PostureReports
		require.Equal(t, 1, reports.TotalCount)
		require.Len(t, reports.Edges, 1)

		report := reports.Edges[0].Node
		reportID, err := gid.ParseGID(report.ID)
		require.NoError(t, err)
		require.Equal(t, coredata.DevicePostureReportEntityType, reportID.EntityType())

		deviceGID, err := gid.ParseGID(deviceID)
		require.NoError(t, err)
		require.Equal(t, deviceGID.TenantID(), reportID.TenantID())

		require.Len(t, report.Postures, 2)

		values := map[string]devicePostureValue{}
		for _, posture := range report.Postures {
			values[posture.CheckKey] = posture.Value
		}

		require.Equal(t, "OFF", values["FIREWALL_ENABLED"].Kind)
		require.Equal(t, "TEXT", values["OS_VERSION"].Kind)
		require.Equal(t, "Ubuntu 24.04.2 LTS", values["OS_VERSION"].Text)
	})

	t.Run("each agent run adds a report", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employee := sharedEmployee.ForTest(t)

		enrolled, apiKey := enrollActivateAndAuthenticateDevice(t, employee, orgID)
		deviceID := enrolled.EnrollDevice.Device.ID

		firstCorrelationID := newPostureCorrelationID(t, deviceID)
		require.Equal(
			t,
			http.StatusNoContent,
			reportPostures(t, apiKey, []map[string]any{
				osVersionPosture(time.Now().UTC(), "Ubuntu 24.04.1 LTS", firstCorrelationID),
			}),
		)

		var first devicePostureReportsResult
		owner.MustExecute(
			devicePostureReportsQuery,
			map[string]any{"id": deviceID},
			&first,
		)
		require.Equal(t, 1, first.Node.PostureReports.TotalCount)

		secondCorrelationID := newPostureCorrelationID(t, deviceID)
		require.Equal(
			t,
			http.StatusNoContent,
			reportPostures(t, apiKey, []map[string]any{
				osVersionPosture(time.Now().UTC(), "Ubuntu 24.04.2 LTS", secondCorrelationID),
			}),
		)

		var second devicePostureReportsResult
		owner.MustExecute(
			devicePostureReportsQuery,
			map[string]any{"id": deviceID},
			&second,
		)
		require.Equal(t, 2, second.Node.PostureReports.TotalCount)
		require.Len(t, second.Node.PostureReports.Edges, 2)

		newest := second.Node.PostureReports.Edges[0].Node
		oldest := second.Node.PostureReports.Edges[1].Node

		require.Equal(t, secondCorrelationID, newest.ID)
		require.Equal(t, firstCorrelationID, oldest.ID)
		require.NotEqual(t, newest.CreatedAt, oldest.CreatedAt)
		require.Equal(
			t,
			first.Node.PostureReports.Edges[0].Node.CreatedAt,
			oldest.CreatedAt,
			"the first run's report must survive the second",
		)
		require.Equal(
			t,
			"Ubuntu 24.04.2 LTS",
			newest.Postures[0].Value.Text,
		)
	})

	t.Run("viewer can read posture reports", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)
		viewer := sharedViewer.ForTest(t)

		enrolled, apiKey := enrollActivateAndAuthenticateDevice(t, employee, orgID)
		deviceID := enrolled.EnrollDevice.Device.ID

		require.Equal(
			t,
			http.StatusNoContent,
			reportPostures(t, apiKey, []map[string]any{
				osVersionPosture(
					time.Now().UTC(),
					"Ubuntu 24.04.2 LTS",
					newPostureCorrelationID(t, deviceID),
				),
			}),
		)

		var result devicePostureReportsResult
		viewer.MustExecute(
			devicePostureReportsQuery,
			map[string]any{"id": deviceID},
			&result,
		)
		require.Equal(t, 1, result.Node.PostureReports.TotalCount)
	})

	t.Run("employee can read own device postures", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrolled, apiKey := enrollActivateAndAuthenticateDevice(t, employee, orgID)
		deviceID := enrolled.EnrollDevice.Device.ID

		require.Equal(
			t,
			http.StatusNoContent,
			reportPostures(t, apiKey, []map[string]any{
				osVersionPosture(
					time.Now().UTC(),
					"Ubuntu 24.04.2 LTS",
					newPostureCorrelationID(t, deviceID),
				),
			}),
		)

		var result devicePostureReportsResult
		employee.MustExecute(
			devicePostureReportsQuery,
			map[string]any{"id": deviceID},
			&result,
		)
		assert.NotEmpty(t, result.Node.LatestPostures)
	})

	t.Run("employee cannot read another employees device postures", func(t *testing.T) {
		t.Parallel()

		owner := sharedOwner.ForTest(t)
		employeeA := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)
		employeeB := testutil.NewClientInOrg(t, testutil.RoleEmployee, owner)

		enrolledB, apiKey := enrollActivateAndAuthenticateDevice(t, employeeB, orgID)
		deviceID := enrolledB.EnrollDevice.Device.ID

		require.Equal(
			t,
			http.StatusNoContent,
			reportPostures(t, apiKey, []map[string]any{
				osVersionPosture(
					time.Now().UTC(),
					"Ubuntu 24.04.2 LTS",
					newPostureCorrelationID(t, deviceID),
				),
			}),
		)

		err := employeeA.ExecuteShouldFail(
			devicePostureReportsQuery,
			map[string]any{"id": deviceID},
		)
		require.Error(t, err, "employee must not read another employee's device postures")
	})

	t.Run("another organization cannot read posture reports", func(t *testing.T) {
		t.Parallel()

		employee := sharedEmployee.ForTest(t)

		enrolled, apiKey := enrollActivateAndAuthenticateDevice(t, employee, orgID)
		deviceID := enrolled.EnrollDevice.Device.ID

		require.Equal(
			t,
			http.StatusNoContent,
			reportPostures(t, apiKey, []map[string]any{
				osVersionPosture(
					time.Now().UTC(),
					"Ubuntu 24.04.2 LTS",
					newPostureCorrelationID(t, deviceID),
				),
			}),
		)

		outsider := testutil.NewClient(t, testutil.RoleOwner)

		err := outsider.ExecuteShouldFail(
			devicePostureReportsQuery,
			map[string]any{"id": deviceID},
		)
		require.Error(t, err, "another organization must not read device postures")
	})
}

const listDevicesByOwnerQuery = `
	query ListDevicesByOwner($orgId: ID!, $query: String) {
		node(id: $orgId) {
			... on Organization {
				devices(first: 20, filter: { query: $query }) {
					totalCount
					edges {
						node { id }
					}
				}
			}
		}
	}`

func TestDeviceListOwnerSearch(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	aliceProfileID := factory.CreateUser(owner, factory.Attrs{
		"fullName": factory.SafeName("Test"),
	})
	bobProfileID := factory.CreateUser(owner, factory.Attrs{
		"fullName": factory.SafeName("Test"),
	})

	aliceDevice := createDevice(t, owner, orgID, &aliceProfileID)
	bobDevice := createDevice(t, owner, orgID, &bobProfileID)
	createDevice(t, owner, orgID, nil)

	aliceToken := ownerNameToken(t, deviceOwnerName(t, owner, aliceDevice.CreateDevice.Device.ID))
	bobToken := ownerNameToken(t, deviceOwnerName(t, owner, bobDevice.CreateDevice.Device.ID))
	require.NotEqual(t, aliceToken, bobToken)

	matched := listDevicesByOwner(t, owner, orgID, aliceToken)
	require.Equal(t, 1, matched.TotalCount)
	require.Equal(t, []string{aliceDevice.CreateDevice.Device.ID}, deviceIDs(matched))

	prefixed := listDevicesByOwner(t, owner, orgID, distinctPrefix(aliceToken, bobToken))
	require.Equal(t, 1, prefixed.TotalCount)
	require.Equal(t, aliceDevice.CreateDevice.Device.ID, prefixed.Edges[0].Node.ID)

	other := listDevicesByOwner(t, owner, orgID, bobToken)
	require.Equal(t, 1, other.TotalCount)
	require.Equal(t, bobDevice.CreateDevice.Device.ID, other.Edges[0].Node.ID)

	bothWords := listDevicesByOwner(t, owner, orgID, "Test "+aliceToken)
	require.Equal(t, 1, bothWords.TotalCount)
	require.Equal(t, aliceDevice.CreateDevice.Device.ID, bothWords.Edges[0].Node.ID)
}

type ownerDeviceList struct {
	TotalCount int `json:"totalCount"`
	Edges      []struct {
		Node struct {
			ID string `json:"id"`
		} `json:"node"`
	} `json:"edges"`
}

func listDevicesByOwner(
	t *testing.T,
	client *testutil.Client,
	organizationID string,
	query string,
) ownerDeviceList {
	t.Helper()

	var result struct {
		Node struct {
			Devices ownerDeviceList `json:"devices"`
		} `json:"node"`
	}
	client.MustExecute(
		listDevicesByOwnerQuery,
		map[string]any{"orgId": organizationID, "query": query},
		&result,
	)

	return result.Node.Devices
}

func deviceOwnerName(t *testing.T, client *testutil.Client, deviceID string) string {
	t.Helper()

	var result struct {
		Node struct {
			Owner *struct {
				FullName string `json:"fullName"`
			} `json:"owner"`
		} `json:"node"`
	}
	client.MustExecute(getDeviceQuery, map[string]any{"id": deviceID}, &result)
	require.NotNil(t, result.Node.Owner)
	require.NotEmpty(t, result.Node.Owner.FullName)

	return result.Node.Owner.FullName
}

func ownerNameToken(t *testing.T, fullName string) string {
	t.Helper()

	parts := strings.Fields(fullName)
	require.NotEmpty(t, parts)

	return parts[len(parts)-1]
}

func distinctPrefix(token, other string) string {
	length := min(4, len(token))
	for length < len(token) && strings.HasPrefix(other, token[:length]) {
		length++
	}

	return token[:length]
}

func TestDeviceListFilters(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()

	pending := createDevice(t, owner, orgID, nil)
	darwin := createDevice(t, owner, orgID, nil)
	linux := createDevice(t, owner, orgID, nil)

	activateDevice(
		t,
		darwin.CreateDevice.EnrollmentToken,
		darwin.CreateDevice.Device.ID+"-hw",
		"DARWIN",
		"1.0.0",
	)
	activateDevice(
		t,
		linux.CreateDevice.EnrollmentToken,
		linux.CreateDevice.Device.ID+"-hw",
		"LINUX",
		"2.0.0",
	)

	pendingID := pending.CreateDevice.Device.ID
	darwinID := darwin.CreateDevice.Device.ID
	linuxID := linux.CreateDevice.Device.ID

	t.Run("matches one state", func(t *testing.T) {
		t.Parallel()

		listed := listDevicesFiltered(t, owner.ForTest(t), orgID, map[string]any{
			"states": []string{"ACTIVE"},
		})

		assert.Equal(t, 2, listed.Devices.TotalCount)
		assert.ElementsMatch(t, []string{darwinID, linuxID}, deviceIDs(listed.Devices))
	})

	t.Run("matches any listed state", func(t *testing.T) {
		t.Parallel()

		listed := listDevicesFiltered(t, owner.ForTest(t), orgID, map[string]any{
			"states": []string{"ACTIVE", "PENDING"},
		})

		assert.Equal(t, 3, listed.Devices.TotalCount)
		assert.ElementsMatch(t, []string{pendingID, darwinID, linuxID}, deviceIDs(listed.Devices))
	})

	t.Run("matches one platform", func(t *testing.T) {
		t.Parallel()

		listed := listDevicesFiltered(t, owner.ForTest(t), orgID, map[string]any{
			"platforms": []string{"DARWIN"},
		})

		assert.Equal(t, 1, listed.Devices.TotalCount)
		assert.ElementsMatch(t, []string{darwinID}, deviceIDs(listed.Devices))
	})

	t.Run("matches any listed platform", func(t *testing.T) {
		t.Parallel()

		listed := listDevicesFiltered(t, owner.ForTest(t), orgID, map[string]any{
			"platforms": []string{"DARWIN", "LINUX"},
		})

		assert.Equal(t, 2, listed.Devices.TotalCount)
		assert.ElementsMatch(t, []string{darwinID, linuxID}, deviceIDs(listed.Devices))
	})

	t.Run("intersects state and platform", func(t *testing.T) {
		t.Parallel()

		listed := listDevicesFiltered(t, owner.ForTest(t), orgID, map[string]any{
			"states":    []string{"ACTIVE", "PENDING"},
			"platforms": []string{"DARWIN"},
		})

		assert.Equal(t, 1, listed.Devices.TotalCount)
		assert.ElementsMatch(t, []string{darwinID}, deviceIDs(listed.Devices))
	})

	t.Run("matches one agent version", func(t *testing.T) {
		t.Parallel()

		listed := listDevicesFiltered(t, owner.ForTest(t), orgID, map[string]any{
			"agentVersions": []string{"2.0.0"},
		})

		assert.Equal(t, 1, listed.Devices.TotalCount)
		assert.ElementsMatch(t, []string{linuxID}, deviceIDs(listed.Devices))
	})

	t.Run("matches any listed agent version", func(t *testing.T) {
		t.Parallel()

		listed := listDevicesFiltered(t, owner.ForTest(t), orgID, map[string]any{
			"agentVersions": []string{"1.0.0", "2.0.0"},
		})

		assert.Equal(t, 2, listed.Devices.TotalCount)
		assert.ElementsMatch(t, []string{darwinID, linuxID}, deviceIDs(listed.Devices))
	})

	t.Run("reports enrolled agent versions", func(t *testing.T) {
		t.Parallel()

		listed := listDevicesFiltered(t, owner.ForTest(t), orgID, map[string]any{})

		assert.ElementsMatch(t, []string{"1.0.0", "2.0.0"}, listed.AgentVersions)
	})
}

func TestDeviceList_PostureWarningFilter(t *testing.T) {
	t.Parallel()

	owner := testutil.NewClient(t, testutil.RoleOwner)
	orgID := owner.GetOrganizationID().String()
	now := time.Now().UTC()

	failing, failingKey := enrollActivateAndAuthenticateDevice(t, owner, orgID)
	passing, passingKey := enrollActivateAndAuthenticateDevice(t, owner, orgID)
	absent, absentKey := enrollActivateAndAuthenticateDevice(t, owner, orgID)

	failingID := failing.EnrollDevice.Device.ID
	passingID := passing.EnrollDevice.Device.ID
	absentID := absent.EnrollDevice.Device.ID

	require.Equal(t, http.StatusNoContent, reportPostures(t, failingKey, []map[string]any{
		ufwInactivePosture(now, newPostureCorrelationID(t, failingID)),
	}))
	require.Equal(t, http.StatusNoContent, reportPostures(t, passingKey, []map[string]any{
		osVersionPosture(now, "14.0", newPostureCorrelationID(t, passingID)),
	}))
	require.Equal(t, http.StatusNoContent, reportPostures(t, absentKey, []map[string]any{
		{
			"check_key":      "AUTO_UPDATE",
			"status":         "NOT_APPLICABLE",
			"observed_at":    now.Format(time.RFC3339Nano),
			"correlation_id": newPostureCorrelationID(t, absentID),
			"evidence": map[string]any{
				"note": "no known auto-update mechanism",
			},
		},
	}))

	warned := listDevicesFiltered(t, owner, orgID, map[string]any{"hasPostureWarning": true})
	require.ElementsMatch(t, []string{failingID}, deviceIDs(warned.Devices))
	require.NotContains(t, deviceIDs(warned.Devices), passingID)
	require.NotContains(t, deviceIDs(warned.Devices), absentID)
}

const listDevicesFilteredQuery = `
	query ListDevicesFiltered($orgId: ID!, $filter: DeviceFilter) {
		node(id: $orgId) {
			... on Organization {
				deviceAgentVersions
				devices(first: 20, filter: $filter) {
					totalCount
					edges {
						node { id }
					}
				}
			}
		}
	}`

type filteredDeviceList struct {
	AgentVersions []string        `json:"deviceAgentVersions"`
	Devices       ownerDeviceList `json:"devices"`
}

func listDevicesFiltered(
	t *testing.T,
	client *testutil.Client,
	organizationID string,
	filter map[string]any,
) filteredDeviceList {
	t.Helper()

	var result struct {
		Node filteredDeviceList `json:"node"`
	}
	client.MustExecute(
		listDevicesFilteredQuery,
		map[string]any{"orgId": organizationID, "filter": filter},
		&result,
	)

	return result.Node
}

func activateDevice(
	t *testing.T,
	enrollmentToken string,
	hardwareUUID string,
	platform string,
	agentVersion string,
) {
	t.Helper()

	status, payload := exchangeEnrollmentToken(t, enrollmentToken)
	require.Equal(t, http.StatusOK, status)
	require.NotEmpty(t, payload.APIKey)

	body, err := json.Marshal(map[string]any{
		"hardware_uuid": hardwareUUID,
		"hostname":      "e2e-host",
		"platform":      platform,
		"os_version":    "14.0",
		"agent_version": agentVersion,
	})
	require.NoError(t, err)

	req, err := http.NewRequest(
		http.MethodPost,
		testutil.GetBaseURL()+"/api/agent/v1/heartbeat",
		bytes.NewReader(body),
	)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", payload.APIKey))

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func deviceIDs(list ownerDeviceList) []string {
	ids := make([]string, len(list.Edges))
	for i := range list.Edges {
		ids[i] = list.Edges[i].Node.ID
	}

	return ids
}
