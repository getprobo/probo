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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
)

// sanitizePlainRoster replaces identity in a recorded users or machine users
// response with synthetic values.
//
// It walks the decoded JSON rather than re-marshalling plainResponse, which
// would rewrite the body as a serialization of the type under test and drop
// whatever the driver does not model.
//
// Role keys, machine user types, isDeleted and the timestamps are left as
// recorded: they are the authority and lifecycle signals the assertions are
// about, and none of them identifies a person. A custom role's name is the
// workspace's own wording, so it is replaced; a built-in role's is Plain's.
//
// The hook runs on save, so a recording run still sees live data and its
// assertions fail. Re-record, then run again without PLAIN_API_KEY.
func sanitizePlainRoster(i *cassette.Interaction) error {
	if i.Response.Code != http.StatusOK {
		return fmt.Errorf("refusing to sanitize plain response with status %d", i.Response.Code)
	}

	decoder := json.NewDecoder(strings.NewReader(i.Response.Body))
	decoder.UseNumber()

	var body map[string]any
	if err := decoder.Decode(&body); err != nil {
		return fmt.Errorf("cannot decode recorded plain response: %w", err)
	}

	if _, ok := body["errors"]; ok {
		return fmt.Errorf("refusing to sanitize a plain response carrying graphql errors")
	}

	data, ok := body["data"].(map[string]any)
	if !ok {
		return fmt.Errorf("recorded plain response has no data object")
	}

	sanitizedConnections := 0

	for _, kind := range []struct {
		field    string
		idPrefix string
		name     string
		hasEmail bool
	}{
		{field: "users", idPrefix: "plain-user", name: "Member%d Example", hasEmail: true},
		{field: "machineUsers", idPrefix: "plain-machine-user", name: "Machine User %d"},
	} {
		connection, ok := data[kind.field].(map[string]any)
		if !ok {
			continue
		}

		sanitizedConnections++

		edges, ok := connection["edges"].([]any)
		if !ok {
			return fmt.Errorf("recorded plain %s response has no edges array", kind.field)
		}

		if len(edges) == 0 {
			return fmt.Errorf("recorded plain %s response lists nothing", kind.field)
		}

		for idx, rawEdge := range edges {
			edge, ok := rawEdge.(map[string]any)
			if !ok {
				return fmt.Errorf("recorded plain %s edge %d is not an object", kind.field, idx)
			}

			node, ok := edge["node"].(map[string]any)
			if !ok {
				return fmt.Errorf("recorded plain %s edge %d has no node object", kind.field, idx)
			}

			replacements := map[string]string{
				"id":       fmt.Sprintf("%s-%04d", kind.idPrefix, idx+1),
				"fullName": fmt.Sprintf(kind.name, idx+1),
			}
			if kind.hasEmail {
				replacements["email"] = fmt.Sprintf("member%d@example.com", idx+1)
			}

			for field, replacement := range replacements {
				if _, ok := node[field].(string); !ok {
					return fmt.Errorf("recorded plain %s node %d has no string %s", kind.field, idx, field)
				}

				node[field] = replacement
			}

			if role, ok := node["role"].(map[string]any); ok {
				if id, ok := role["customRoleId"].(string); ok && id != "" {
					role["customRoleId"] = "plain-custom-role"
					role["name"] = "Custom Role"
				}
			}
		}

		// Plain's cursor is base64 JSON that embeds the last row's full name
		// and id, so it is identity. A single page never replays it.
		pageInfo, ok := connection["pageInfo"].(map[string]any)
		if !ok {
			return fmt.Errorf("recorded plain %s response has no pageInfo", kind.field)
		}

		if hasNext, _ := pageInfo["hasNextPage"].(bool); hasNext {
			return fmt.Errorf("refusing to sanitize a multi-page plain %s recording: its cursors embed names", kind.field)
		}

		pageInfo["endCursor"] = ""
	}

	// A response this hook has no rewriter for would be saved as recorded.
	if sanitizedConnections != len(data) {
		return fmt.Errorf("refusing to sanitize a plain response with an unreviewed field")
	}

	sanitized, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("cannot re-encode sanitized plain response: %w", err)
	}

	replaceCassetteBody(i, string(sanitized))

	return nil
}

func TestPlainDriver(t *testing.T) {
	t.Parallel()

	// Plain echoes the workspace and the API key the request ran as in its
	// response headers, beside per-request trace ids.
	rec := newRecorder(
		t,
		"testdata/plain",
		"PLAIN_API_KEY",
		sanitizePlainRoster,
		dropResponseHeaders(
			"Plain-Workspace-Id",
			"Plain-Api-Key-Id",
			"Plain-Correlation-Id",
			"Apigw-Requestid",
			"Cf-Ray",
		),
	)
	client := newVCRClient(rec, bearerAuth(os.Getenv("PLAIN_API_KEY")))

	endpoint, err := PlainEndpoint("uk")
	require.NoError(t, err)

	driver := NewPlainDriver(client, endpoint)
	records, err := driver.ListAccounts(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, records)

	var users, machineUsers []AccountRecord

	for _, r := range records {
		switch r.AccountType {
		case coredata.AccessReviewEntryAccountTypeUser:
			users = append(users, r)
		case coredata.AccessReviewEntryAccountTypeServiceAccount:
			machineUsers = append(machineUsers, r)
		}
	}

	// Cassette recorded live, then anonymized: 24 users on built-in roles and
	// 6 machine users.
	require.Len(t, users, 24)
	require.Len(t, machineUsers, 6)

	// A user on the None role is in the workspace with no permissions, which
	// is still a live seat.
	first := users[0]
	assert.Equal(t, "plain-user-0001", first.ExternalID)
	assert.Equal(t, "member1@example.com", first.Email)
	assert.Equal(t, "Member1 Example", first.FullName)
	assert.Equal(t, []string{"None"}, first.Roles)
	assert.Equal(t, new(false), first.IsAdmin)
	assert.Equal(t, new(true), first.Active)
	require.NotNil(t, first.CreatedAt)
	assert.Equal(t, coredata.MFAStatusUnknown, first.MFAStatus)
	assert.Equal(t, coredata.AccessReviewEntryAuthMethodUnknown, first.AuthMethod)
	assert.Nil(t, first.LastLogin)

	owners := 0

	for _, u := range users {
		if len(u.Roles) == 1 && u.Roles[0] == "Owner" {
			owners++

			assert.Equal(t, new(true), u.IsAdmin)
		}
	}

	assert.Equal(t, 3, owners)

	// An AI agent holds no API key, so nothing says when it last acted.
	agent := machineUsers[0]
	assert.Equal(t, "plain-machine-user-0001", agent.ExternalID)
	assert.Empty(t, agent.Email)
	assert.Equal(t, "Machine User 1", agent.FullName)
	assert.Equal(t, []string{"AI agent"}, agent.Roles)
	assert.Nil(t, agent.IsAdmin)
	assert.Equal(t, new(true), agent.Active)
	assert.Nil(t, agent.LastLogin)
	require.NotNil(t, agent.CreatedAt)
	assert.Equal(t, coredata.AccessReviewEntryAuthMethodUnknown, agent.AuthMethod)

	// An API user whose keys were never used reports no last login, and one
	// whose key was used reports that use.
	assert.Equal(t, []string{"API user"}, machineUsers[1].Roles)
	assert.Equal(t, coredata.AccessReviewEntryAuthMethodAPIKey, machineUsers[1].AuthMethod)
	assert.Nil(t, machineUsers[1].LastLogin)

	used := machineUsers[5]
	require.NotNil(t, used.LastLogin)
	assert.Equal(t, time.Date(2026, 12, 22, 19, 0, 55, 373000000, time.UTC), used.LastLogin.UTC())
}

func TestSanitizePlainRoster(t *testing.T) {
	t.Parallel()

	newInteraction := func(body string) *cassette.Interaction {
		i := &cassette.Interaction{}
		i.Response.Code = http.StatusOK
		i.Response.Body = body

		return i
	}

	const recordedUser = `{"id":"u_recorded","fullName":"Recorded Person","email":"recorded.person@acme.test","isDeleted":false,` +
		`"role":{"name":"Recorded Desk","key":"ADMIN","customRoleId":"cr_recorded"},"createdAt":{"iso8601":"2026-01-01T00:00:00.000Z"}}`

	t.Run(
		"rewrites users, custom roles and cursors",
		func(t *testing.T) {
			t.Parallel()

			i := newInteraction(`{"data":{"users":{"pageInfo":{"hasNextPage":false,"endCursor":"cmVjb3JkZWQ="},"edges":[{"node":` + recordedUser + `}]}}}`)

			require.NoError(t, sanitizePlainRoster(i))
			assert.NotContains(t, i.Response.Body, "ecorded")
			assert.NotContains(t, i.Response.Body, "acme")
			assert.Contains(t, i.Response.Body, `"email":"member1@example.com"`)
			assert.Contains(t, i.Response.Body, `"name":"Custom Role"`)
			assert.Contains(t, i.Response.Body, `"key":"ADMIN"`)
			assert.Contains(t, i.Response.Body, `"endCursor":""`)
		},
	)

	t.Run(
		"rewrites machine users",
		func(t *testing.T) {
			t.Parallel()

			i := newInteraction(`{"data":{"machineUsers":{"pageInfo":{"hasNextPage":false,"endCursor":"cmVjb3JkZWQ="},"edges":[{"node":` +
				`{"id":"mu_recorded","fullName":"Recorded Bot","type":"API_USER","isDeleted":false,"createdAt":{"iso8601":"2026-01-01T00:00:00.000Z"},` +
				`"apiKeys":{"pageInfo":{"hasNextPage":false},"edges":[]}}}]}}}`)

			require.NoError(t, sanitizePlainRoster(i))
			assert.NotContains(t, i.Response.Body, "ecorded")
			assert.Contains(t, i.Response.Body, `"fullName":"Machine User 1"`)
			assert.Contains(t, i.Response.Body, `"type":"API_USER"`)
		},
	)

	for name, tt := range map[string]struct {
		code int
		body string
		want string
	}{
		"a refused request": {
			code: http.StatusForbidden,
			body: `{"errors":[{"message":"x"}],"data":null}`,
			want: "status 403",
		},
		"graphql errors": {
			code: http.StatusOK,
			body: `{"errors":[{"message":"x"}],"data":{"users":null}}`,
			want: "graphql errors",
		},
		"a multi-page recording, whose cursor embeds a name": {
			code: http.StatusOK,
			body: `{"data":{"users":{"pageInfo":{"hasNextPage":true,"endCursor":"cmVjb3JkZWQ="},"edges":[{"node":` + recordedUser + `}]}}}`,
			want: "multi-page",
		},
		"a field it has no rewriter for": {
			code: http.StatusOK,
			body: `{"data":{"myWorkspace":{"name":"Recorded Workspace"}}}`,
			want: "unreviewed field",
		},
	} {
		t.Run(
			"refuses "+name,
			func(t *testing.T) {
				t.Parallel()

				i := newInteraction(tt.body)
				i.Response.Code = tt.code

				require.ErrorContains(t, sanitizePlainRoster(i), tt.want)
			},
		)
	}
}

func TestPlainEndpoint(t *testing.T) {
	t.Parallel()

	uk, err := PlainEndpoint(" UK ")
	require.NoError(t, err)
	assert.Equal(t, "https://core-api.uk.plain.com/graphql/v1", uk)

	us, err := PlainEndpoint("us")
	require.NoError(t, err)
	assert.Equal(t, "https://core-api.us.plain.com/graphql/v1", us)

	// An unset region must not silently default to one host: the other
	// region's key is refused there, which reads as a dead credential.
	for _, invalid := range []string{"", "eu", "uk.evil.com", "us/"} {
		_, err := PlainEndpoint(invalid)
		require.Errorf(t, err, "expected %q to be refused", invalid)
	}
}

func TestPlainUserRecord(t *testing.T) {
	t.Parallel()

	role := func(name, key, customRoleID string) *plainRole {
		r := &plainRole{Name: name}
		if key != "" {
			r.Key = &key
		}

		if customRoleID != "" {
			r.CustomRoleID = &customRoleID
		}

		return r
	}

	tests := []struct {
		name      string
		user      plainUser
		wantRoles []string
		wantAdmin *bool
		wantLive  bool
	}{
		{
			name:      "owner is an admin",
			user:      plainUser{Role: role("Owner", plainRoleKeyOwner, "")},
			wantRoles: []string{"Owner"},
			wantAdmin: new(true),
			wantLive:  true,
		},
		{
			name:      "admin is an admin",
			user:      plainUser{Role: role("Admin", plainRoleKeyAdmin, "")},
			wantRoles: []string{"Admin"},
			wantAdmin: new(true),
			wantLive:  true,
		},
		{
			name:      "support is not an admin",
			user:      plainUser{Role: role("Support", plainRoleKeySupport, "")},
			wantRoles: []string{"Support"},
			wantAdmin: new(false),
			wantLive:  true,
		},
		{
			name:      "a custom role reports its own name and no admin signal",
			user:      plainUser{Role: role("Billing Desk", plainRoleKeyAdmin, "cr_1")},
			wantRoles: []string{"Billing Desk"},
			wantAdmin: nil,
			wantLive:  true,
		},
		{
			name:      "an unknown future key reports no admin signal",
			user:      plainUser{Role: role("Auditor", "AUDITOR", "")},
			wantRoles: []string{"Auditor"},
			wantAdmin: nil,
			wantLive:  true,
		},
		{
			name:      "no role is no role, never a nil slice",
			user:      plainUser{},
			wantRoles: []string{},
			wantAdmin: nil,
			wantLive:  true,
		},
		{
			name:      "a deleted user is still listed, as inactive",
			user:      plainUser{IsDeleted: true, Role: role("Viewer", plainRoleKeyViewer, "")},
			wantRoles: []string{"Viewer"},
			wantAdmin: new(false),
			wantLive:  false,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				record := plainUserRecord(tt.user)

				assert.Equal(t, tt.wantRoles, record.Roles)
				assert.Equal(t, tt.wantAdmin, record.IsAdmin)
				assert.Equal(t, new(tt.wantLive), record.Active)
				assert.Equal(t, coredata.AccessReviewEntryAccountTypeUser, record.AccountType)
			},
		)
	}
}

func TestPlainUserRecordFallsBackToEmailForName(t *testing.T) {
	t.Parallel()

	record := plainUserRecord(plainUser{Email: " nameless@example.com ", FullName: " "})

	assert.Equal(t, "nameless@example.com", record.Email)
	assert.Equal(t, "nameless@example.com", record.FullName)
}

func TestPlainMachineUserRecord(t *testing.T) {
	t.Parallel()

	key := func(lastUsed string, deleted bool) plainAPIKey {
		k := plainAPIKey{IsDeleted: deleted}
		if lastUsed != "" {
			k.LastUsedAt = &plainDateTime{ISO8601: lastUsed}
		}

		return k
	}

	withKeys := func(hasNext bool, keys ...plainAPIKey) plainMachineUser {
		m := plainMachineUser{ID: "mu_1", FullName: "Sync Bot", Type: plainMachineUserTypeAPIUser}
		m.APIKeys.PageInfo.HasNextPage = hasNext

		for _, k := range keys {
			m.APIKeys.Edges = append(
				m.APIKeys.Edges,
				struct {
					Node plainAPIKey `json:"node"`
				}{Node: k},
			)
		}

		return m
	}

	// The latest use wins, and a deleted key's use still counts.
	record := plainMachineUserRecord(
		withKeys(
			false,
			key("2026-03-01T10:00:00.000Z", false),
			key("2026-05-01T10:00:00.000Z", true),
			key("", false),
		),
	)

	assert.Empty(t, record.Email)
	assert.Equal(t, "Sync Bot", record.FullName)
	assert.Equal(t, "mu_1", record.ExternalID)
	assert.Equal(t, []string{"API user"}, record.Roles)
	assert.Equal(t, new(true), record.Active)
	assert.Nil(t, record.IsAdmin)
	assert.Equal(t, coredata.AccessReviewEntryAuthMethodAPIKey, record.AuthMethod)
	assert.Equal(t, coredata.AccessReviewEntryAccountTypeServiceAccount, record.AccountType)
	require.NotNil(t, record.LastLogin)
	assert.Equal(t, time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC), record.LastLogin.UTC())

	// A machine user whose only keys are deleted signs in with nothing, though
	// the deleted key's use is still its last login.
	revoked := plainMachineUserRecord(withKeys(false, key("2026-05-01T10:00:00.000Z", true)))
	assert.Equal(t, coredata.AccessReviewEntryAuthMethodUnknown, revoked.AuthMethod)
	require.NotNil(t, revoked.LastLogin)

	// More keys than one page: the latest use may be on one that was not read.
	assert.Nil(t, plainMachineUserRecord(withKeys(true, key("2026-03-01T10:00:00.000Z", false))).LastLogin)

	// No key was ever used.
	assert.Nil(t, plainMachineUserRecord(withKeys(false, key("", false))).LastLogin)

	deleted := withKeys(false)
	deleted.IsDeleted = true
	deleted.Type = plainMachineUserTypeAIAgent

	// It holds no key, so nothing says how it signs in.
	deletedRecord := plainMachineUserRecord(deleted)
	assert.Equal(t, new(false), deletedRecord.Active)
	assert.Equal(t, coredata.AccessReviewEntryAuthMethodUnknown, deletedRecord.AuthMethod)
	assert.Equal(t, []string{"AI agent"}, deletedRecord.Roles)

	// An unrecognised future type is preserved rather than dropped.
	unknown := withKeys(false)
	unknown.Type = "WORKFLOW"
	assert.Equal(t, []string{"WORKFLOW"}, plainMachineUserRecord(unknown).Roles)
}

// plainStub answers each request from the queue for the connection it asks
// for, recording the decoded `after` variable of every request.
func plainStub(t *testing.T, users []string, machineUsers []string) (*httptest.Server, *[]any) {
	t.Helper()

	cursors := &[]any{}

	// t.Errorf rather than require: this runs on the server's goroutine, where
	// require's FailNow would leave the handler dead without a response.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("stub could not decode the driver's request: %v", err)
			http.Error(w, "{}", http.StatusBadRequest)

			return
		}

		*cursors = append(*cursors, req.Variables["after"])

		queue := &users
		if strings.Contains(req.Query, "machineUsers") {
			queue = &machineUsers
		}

		if len(*queue) == 0 {
			t.Errorf("driver asked for a page the stub does not serve")
			http.Error(w, "{}", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte((*queue)[0]))
		*queue = (*queue)[1:]
	}))

	t.Cleanup(server.Close)

	return server, cursors
}

func plainUsersPage(id, email string, hasNext bool, endCursor string) string {
	return fmt.Sprintf(`{"data":{"users":{
      "pageInfo":{"hasNextPage":%t,"endCursor":%q},
      "edges":[{"node":{"id":%q,"fullName":"A B","email":%q,"isDeleted":false,
        "role":{"name":"Support","key":"SUPPORT","customRoleId":null},
        "createdAt":{"iso8601":"2026-01-01T00:00:00.000Z"}}}]}}}`, hasNext, endCursor, id, email)
}

const plainNoMachineUsers = `{"data":{"machineUsers":{"pageInfo":{"hasNextPage":false,"endCursor":null},"edges":[]}}}`

func TestPlainDriverPaginates(t *testing.T) {
	t.Parallel()

	server, cursors := plainStub(
		t,
		[]string{
			plainUsersPage("u1", "one@example.com", true, "cursor-1"),
			plainUsersPage("u2", "two@example.com", false, ""),
		},
		[]string{
			`{"data":{"machineUsers":{"pageInfo":{"hasNextPage":false,"endCursor":"m"},"edges":[
        {"node":{"id":"mu1","fullName":"Bot","type":"API_USER","isDeleted":false,
          "createdAt":{"iso8601":"2026-01-01T00:00:00.000Z"},
          "apiKeys":{"pageInfo":{"hasNextPage":false},"edges":[
            {"node":{"isDeleted":false,"lastUsedAt":{"iso8601":"2026-02-01T00:00:00.000Z"}}}]}}}]}}}`,
		},
	)

	driver := NewPlainDriver(server.Client(), server.URL)
	records, err := driver.ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 3)

	assert.Equal(t, "one@example.com", records[0].Email)
	assert.Equal(t, "two@example.com", records[1].Email)
	assert.Equal(t, "mu1", records[2].ExternalID)
	require.NotNil(t, records[2].LastLogin)

	// The second users request resumes from the cursor the first returned,
	// and the machine users listing starts its own.
	require.Len(t, *cursors, 3)
	assert.Nil(t, (*cursors)[0])
	assert.Equal(t, "cursor-1", (*cursors)[1])
	assert.Nil(t, (*cursors)[2])
}

func TestPlainDriverRefusesNextPageWithoutCursor(t *testing.T) {
	t.Parallel()

	// Plain says there is more and will not say where to resume. Returning
	// what we have would be a short roster with no error.
	server, _ := plainStub(t, []string{plainUsersPage("u1", "one@example.com", true, "")}, nil)

	driver := NewPlainDriver(server.Client(), server.URL)
	_, err := driver.ListAccounts(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no new cursor")
}

func TestPlainDriverFailsOnGraphQLErrors(t *testing.T) {
	t.Parallel()

	// Partial data beside an errors array is a short roster, and the provider
	// message never reaches the returned error.
	server, _ := plainStub(
		t,
		[]string{plainUsersPage("u1", "one@example.com", false, "")},
		[]string{`{"errors":[{"message":"secret workspace detail"}],"data":null}`},
	)

	driver := NewPlainDriver(server.Client(), server.URL)
	_, err := driver.ListAccounts(context.Background())
	require.Error(t, err)
	require.ErrorIs(t, err, errPlainGraphQL)
	assert.NotContains(t, err.Error(), "secret workspace detail")
}

func TestPlainDriverReportsRefusedStatus(t *testing.T) {
	t.Parallel()

	// Plain answers a key missing a permission with 403, and a bad key with
	// 401 and a body that is not a GraphQL envelope.
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"message":"Unauthorized"}`))
		}))

		t.Cleanup(server.Close)

		driver := NewPlainDriver(server.Client(), server.URL)
		_, err := driver.ListAccounts(context.Background())
		require.Error(t, err)

		statusErr, ok := errors.AsType[*plainStatusError](err)
		require.True(t, ok)
		assert.Equal(t, status, statusErr.statusCode)
	}
}

func TestPlainNameResolver(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"myWorkspace":{"name":" Acme Support "}}}`))
	}))

	t.Cleanup(server.Close)

	name, err := NewPlainNameResolver(server.Client(), server.URL).ResolveInstanceName(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "Acme Support", name)

	// A refused key will be refused every time, so the worker stops retrying.
	refused := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))

	t.Cleanup(refused.Close)

	_, err = NewPlainNameResolver(refused.Client(), refused.URL).ResolveInstanceName(context.Background())
	require.ErrorIs(t, err, ErrTerminalNameResolution)
}
