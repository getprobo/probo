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

package drivers

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
)

func TestMicrosoft365Driver(t *testing.T) {
	t.Parallel()

	rec := newRecorder(t, "testdata/microsoft_365", "MICROSOFT_365_TOKEN")
	client := newVCRClient(rec, bearerAuth(os.Getenv("MICROSOFT_365_TOKEN")))

	driver := NewMicrosoft365Driver(client, log.NewLogger(log.WithName("test")), "https://graph.microsoft.com/v1.0")
	records, err := driver.ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 4)

	recordsByEmail := make(map[string]AccountRecord, len(records))
	for _, record := range records {
		recordsByEmail[record.Email] = record
	}

	// Alice: Global Administrator with MFA registered (matched by user id).
	alice := recordsByEmail["alice@example.com"]
	assert.Equal(t, "Alice Admin", alice.FullName)
	assert.Equal(t, "11111111-1111-1111-1111-111111111111", alice.ExternalID)
	assert.Equal(t, []string{"Global Administrator"}, alice.Roles)
	assert.Equal(t, new(true), alice.IsAdmin)
	assert.Equal(t, coredata.MFAStatusEnabled, alice.MFAStatus)
	assert.Equal(t, "Security Engineer", alice.JobTitle)
	require.NotNil(t, alice.Active)
	assert.True(t, *alice.Active)
	require.NotNil(t, alice.CreatedAt)
	assert.Equal(t, coredata.AccessReviewEntryAuthMethodSSO, alice.AuthMethod)
	assert.Equal(t, coredata.AccessReviewEntryAccountTypeUser, alice.AccountType)

	// Bob: User Administrator with MFA not registered.
	bob := recordsByEmail["bob@example.com"]
	assert.Equal(t, []string{"User Administrator"}, bob.Roles)
	assert.Equal(t, new(true), bob.IsAdmin)
	assert.Equal(t, coredata.MFAStatusDisabled, bob.MFAStatus)
	require.NotNil(t, bob.Active)
	assert.True(t, *bob.Active)

	// FTR: Carol: no directory role (defaults to User); MFA matched by
	// case-insensitive UPN fallback when the report id differs.
	carol := recordsByEmail["carol@example.com"]
	assert.Equal(t, []string{"User"}, carol.Roles)
	assert.Equal(t, new(false), carol.IsAdmin)
	assert.Equal(t, coredata.MFAStatusEnabled, carol.MFAStatus)

	// Dana: inactive, absent from the MFA registration report → Unknown.
	dana := recordsByEmail["dana@example.com"]
	assert.Equal(t, []string{"User"}, dana.Roles)
	assert.Equal(t, new(false), dana.IsAdmin)
	assert.Equal(t, coredata.MFAStatusUnknown, dana.MFAStatus)
	require.NotNil(t, dana.Active)
	assert.False(t, *dana.Active)
}

func TestMicrosoft365Driver_MFAFetchFailureLeavesUnknown(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			header := http.Header{"Content-Type": []string{"application/json"}}

			switch {
			case strings.HasSuffix(r.URL.Path, "/directoryRoles"):
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader(`{"value":[]}`)),
				}, nil
			case strings.HasSuffix(r.URL.Path, "/users"):
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body: io.NopCloser(strings.NewReader(`{
						"value":[{
							"id":"user-1",
							"userPrincipalName":"alice@example.com",
							"mail":"alice@example.com",
							"displayName":"Alice",
							"accountEnabled":true
						}]
					}`)),
				}, nil
			case strings.Contains(r.URL.Path, "userRegistrationDetails"):
				return &http.Response{
					StatusCode: http.StatusForbidden,
					Header:     header,
					Body: io.NopCloser(strings.NewReader(`{
						"error":{
							"code":"Authentication_RequestFromNonPremiumTenantOrB2CTenant",
							"message":"Tenant is not a B2C tenant and doesn't have premium license"
						}
					}`)),
				}, nil
			default:
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader(`{}`)),
				}, nil
			}
		}),
	}

	driver := NewMicrosoft365Driver(client, log.NewLogger(log.WithName("test")), "https://graph.microsoft.com/v1.0")
	records, err := driver.ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, "alice@example.com", records[0].Email)
	assert.Equal(t, coredata.MFAStatusUnknown, records[0].MFAStatus)
}

func TestMicrosoft365Driver_MFAFetchCanceledPropagates(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			header := http.Header{"Content-Type": []string{"application/json"}}

			switch {
			case strings.HasSuffix(r.URL.Path, "/directoryRoles"):
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader(`{"value":[]}`)),
				}, nil
			case strings.HasSuffix(r.URL.Path, "/users"):
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body: io.NopCloser(strings.NewReader(`{
						"value":[{
							"id":"user-1",
							"userPrincipalName":"alice@example.com",
							"mail":"alice@example.com",
							"displayName":"Alice",
							"accountEnabled":true
						}]
					}`)),
				}, nil
			case strings.Contains(r.URL.Path, "userRegistrationDetails"):
				return nil, context.Canceled
			default:
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader(`{}`)),
				}, nil
			}
		}),
	}

	driver := NewMicrosoft365Driver(client, log.NewLogger(log.WithName("test")), "https://graph.microsoft.com/v1.0")
	_, err := driver.ListAccounts(context.Background())
	require.ErrorIs(t, err, context.Canceled)
}

func TestMicrosoft365Driver_GroupRoleMembersAndUnlistedRoles(t *testing.T) {
	t.Parallel()

	bodies := map[string]string{
		"/v1.0/directoryRoles": `{"value":[
			{"id":"role-ga","displayName":"Global Administrator"},
			{"id":"role-pra","displayName":"Privileged Role Administrator"},
			{"id":"role-exo","displayName":"Exchange Administrator"}
		]}`,
		"/v1.0/directoryRoles/role-ga/members": `{"value":[
			{"id":"user-alice","@odata.type":"#microsoft.graph.user"},
			{"id":"group-admins","@odata.type":"#microsoft.graph.group"}
		]}`,
		"/v1.0/directoryRoles/role-pra/members": `{"value":[
			{"id":"group-admins","@odata.type":"#microsoft.graph.group"}
		]}`,
		"/v1.0/directoryRoles/role-exo/members": `{"value":[
			{"id":"user-erin","@odata.type":"#microsoft.graph.user"}
		]}`,
		"/v1.0/groups/group-admins/transitiveMembers": `{
			"value":[{"id":"sp-automation","@odata.type":"#microsoft.graph.servicePrincipal"}],
			"@odata.nextLink":"https://graph.microsoft.com/v1.0/groups/group-admins/transitiveMembers?$skiptoken=page2"
		}`,
		"/v1.0/users": `{"value":[
			{"id":"user-alice","mail":"alice@example.com","accountEnabled":true},
			{"id":"user-erin","mail":"erin@example.com","accountEnabled":true},
			{"id":"user-frank","mail":"frank@example.com","accountEnabled":true}
		]}`,
		"/v1.0/reports/authenticationMethods/userRegistrationDetails": `{"value":[]}`,
	}

	groupFetches := 0

	client := &http.Client{
		Transport: roundTripperFunc(
			func(r *http.Request) (*http.Response, error) {
				body, ok := bodies[r.URL.Path]
				if r.URL.Query().Get("$skiptoken") == "page2" {
					body = `{"value":[{"id":"user-alice","@odata.type":"#microsoft.graph.user"}]}`
				} else if r.URL.Path == "/v1.0/groups/group-admins/transitiveMembers" {
					groupFetches++
				}

				status := http.StatusOK
				if !ok {
					status = http.StatusNotFound
				}

				return &http.Response{
					StatusCode: status,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			},
		),
	}

	driver := NewMicrosoft365Driver(client, log.NewLogger(log.WithName("test")), "https://graph.microsoft.com/v1.0")
	records, err := driver.ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 3)

	recordsByEmail := make(map[string]AccountRecord, len(records))
	for _, record := range records {
		recordsByEmail[record.Email] = record
	}

	alice := recordsByEmail["alice@example.com"]
	assert.Equal(t, []string{"Global Administrator", "Privileged Role Administrator"}, alice.Roles)
	assert.Equal(t, new(true), alice.IsAdmin)
	assert.Equal(t, 1, groupFetches)

	erin := recordsByEmail["erin@example.com"]
	assert.Equal(t, []string{"Exchange Administrator"}, erin.Roles)
	assert.Nil(t, erin.IsAdmin)

	frank := recordsByEmail["frank@example.com"]
	assert.Equal(t, []string{"User"}, frank.Roles)
	assert.Equal(t, new(false), frank.IsAdmin)
}

func TestMicrosoft365Driver_GroupMembersRefuseCrossHostPagination(t *testing.T) {
	t.Parallel()

	bodies := map[string]string{
		"/v1.0/directoryRoles":                 `{"value":[{"id":"role-ga","displayName":"Global Administrator"}]}`,
		"/v1.0/directoryRoles/role-ga/members": `{"value":[{"id":"group-admins","@odata.type":"#microsoft.graph.group"}]}`,
		"/v1.0/groups/group-admins/transitiveMembers": `{
			"value":[],
			"@odata.nextLink":"https://evil.example.com/v1.0/groups/group-admins/transitiveMembers?$skiptoken=page2"
		}`,
	}

	crossHostRequests := 0

	client := &http.Client{
		Transport: roundTripperFunc(
			func(r *http.Request) (*http.Response, error) {
				if r.URL.Hostname() == "evil.example.com" {
					crossHostRequests++
				}

				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(bodies[r.URL.Path])),
				}, nil
			},
		),
	}

	driver := NewMicrosoft365Driver(client, log.NewLogger(log.WithName("test")), "https://graph.microsoft.com/v1.0")
	_, err := driver.ListAccounts(context.Background())
	require.ErrorContains(t, err, "cross-host pagination is not allowed")
	assert.Zero(t, crossHostRequests)
}
