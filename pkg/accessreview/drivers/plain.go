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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.probo.inc/probo/pkg/coredata"
)

const (
	// The two data regions Plain runs its GraphQL API in. An API key belongs
	// to a workspace in exactly one of them and nothing in the key says
	// which, so the customer names it.
	plainRegionUK = "uk"
	plainRegionUS = "us"

	plainUKEndpoint = "https://core-api.uk.plain.com/graphql/v1"
	plainUSEndpoint = "https://core-api.us.plain.com/graphql/v1"

	// plainUsersPageSize is the largest page Plain's connections serve.
	plainUsersPageSize = 100

	// plainMachineUsersPageSize is smaller because every machine user carries
	// a nested page of API keys.
	plainMachineUsersPageSize = 50

	// plainAPIKeysPageSize is the number of API keys read per machine user.
	// A machine user holding more reports no last-used time rather than one
	// computed from a partial list.
	plainAPIKeysPageSize = 100

	// The values of Plain's RoleKey enum. A custom role reports the key of
	// the preset it was built from, which is why the key alone is never the
	// role label.
	plainRoleKeyOwner   = "OWNER"
	plainRoleKeyAdmin   = "ADMIN"
	plainRoleKeySupport = "SUPPORT"
	plainRoleKeyViewer  = "VIEWER"
	plainRoleKeyNone    = "NONE"

	plainMachineUserTypeAPIUser = "API_USER"
	plainMachineUserTypeAIAgent = "AI_AGENT"

	plainUsersQuery = `query($first: Int!, $after: String) {
  users(first: $first, after: $after) {
    pageInfo { hasNextPage endCursor }
    edges { node {
      id fullName email isDeleted
      role { name key customRoleId }
      createdAt { iso8601 }
    } }
  }
}`

	plainMachineUsersQuery = `query($first: Int!, $after: String, $keysFirst: Int!) {
  machineUsers(first: $first, after: $after) {
    pageInfo { hasNextPage endCursor }
    edges { node {
      id fullName type isDeleted
      createdAt { iso8601 }
      apiKeys(first: $keysFirst) {
        pageInfo { hasNextPage }
        edges { node { isDeleted lastUsedAt { iso8601 } } }
      }
    } }
  }
}`

	plainWorkspaceQuery = `{ myWorkspace { name } }`
)

// errPlainGraphQL reports a query Plain answered with an errors array.
// Provider messages may carry workspace identifiers, so none is embedded.
var errPlainGraphQL = errors.New("cannot query plain: graphql error")

// PlainRegion canonicalises a customer-supplied region. Trimming and
// lowercasing happen here rather than at each use, so one region is not
// stored as "uk", "UK" and "  uk  ".
func PlainRegion(region string) (string, error) {
	switch r := strings.ToLower(strings.TrimSpace(region)); r {
	case plainRegionUK, plainRegionUS:
		return r, nil
	default:
		return "", fmt.Errorf("unsupported plain region")
	}
}

// PlainWrongRegion is the code for an API key that belongs to a workspace in
// a Plain region other than the one the connector names.
const PlainWrongRegion = "plain_wrong_region"

// PlainOtherRegions lists the regions a key refused in region could belong
// to instead. Plain answers a key from another region with the same 401 as a
// dead key, so asking the others is the only way to tell the two apart.
func PlainOtherRegions(region string) []string {
	var others []string

	for _, r := range []string{plainRegionUK, plainRegionUS} {
		if r != strings.ToLower(strings.TrimSpace(region)) {
			others = append(others, r)
		}
	}

	return others
}

// PlainWrongRegionRejection is the refusal for a key that actual, another
// region, accepts.
func PlainWrongRegionRejection(actual string, statusCode int) *SettingRejectedError {
	return &SettingRejectedError{
		Code:       PlainWrongRegion,
		StatusCode: statusCode,
		Message:    fmt.Sprintf("This API key belongs to a Plain workspace in the %s region. Set the region to %s.", actual, actual),
	}
}

// PlainEndpoint maps a region to its GraphQL endpoint. It is the single place
// the two hosts are written down, so the driver, the name resolver and the
// connection probe cannot drift onto different regions for one connector.
func PlainEndpoint(region string) (string, error) {
	r, err := PlainRegion(region)
	if err != nil {
		return "", err
	}

	if r == plainRegionUS {
		return plainUSEndpoint, nil
	}

	return plainUKEndpoint, nil
}

// PlainDriver lists everyone who can act in one Plain workspace: its users,
// and its machine users, which are what API keys and AI agents belong to.
//
// Plain exposes no per-user MFA, sign-in method or last sign-in, so those are
// reported as unknown rather than guessed.
type PlainDriver struct {
	httpClient *http.Client
	endpoint   string
}

var _ Driver = (*PlainDriver)(nil)

// NewPlainDriver builds a driver against endpoint, the region's GraphQL
// endpoint. It is the only endpoint the driver calls, so there is no path to
// join onto it.
func NewPlainDriver(httpClient *http.Client, endpoint string) *PlainDriver {
	client := *httpClient
	client.Transport = &retryRoundTripper{
		next:       httpClient.Transport,
		maxRetries: 3,
	}

	return &PlainDriver{httpClient: &client, endpoint: endpoint}
}

type (
	plainDateTime struct {
		ISO8601 string `json:"iso8601"`
	}

	plainPageInfo struct {
		HasNextPage bool   `json:"hasNextPage"`
		EndCursor   string `json:"endCursor"`
	}

	plainRole struct {
		Name         string  `json:"name"`
		Key          *string `json:"key"`
		CustomRoleID *string `json:"customRoleId"`
	}

	plainUser struct {
		ID        string         `json:"id"`
		FullName  string         `json:"fullName"`
		Email     string         `json:"email"`
		IsDeleted bool           `json:"isDeleted"`
		Role      *plainRole     `json:"role"`
		CreatedAt *plainDateTime `json:"createdAt"`
	}

	plainAPIKey struct {
		IsDeleted  bool           `json:"isDeleted"`
		LastUsedAt *plainDateTime `json:"lastUsedAt"`
	}

	plainMachineUser struct {
		ID        string         `json:"id"`
		FullName  string         `json:"fullName"`
		Type      string         `json:"type"`
		IsDeleted bool           `json:"isDeleted"`
		CreatedAt *plainDateTime `json:"createdAt"`
		APIKeys   struct {
			PageInfo plainPageInfo `json:"pageInfo"`
			Edges    []struct {
				Node plainAPIKey `json:"node"`
			} `json:"edges"`
		} `json:"apiKeys"`
	}

	plainResponse struct {
		Data struct {
			Users *struct {
				PageInfo plainPageInfo `json:"pageInfo"`
				Edges    []struct {
					Node plainUser `json:"node"`
				} `json:"edges"`
			} `json:"users"`
			MachineUsers *struct {
				PageInfo plainPageInfo `json:"pageInfo"`
				Edges    []struct {
					Node plainMachineUser `json:"node"`
				} `json:"edges"`
			} `json:"machineUsers"`
			MyWorkspace *struct {
				Name string `json:"name"`
			} `json:"myWorkspace"`
		} `json:"data"`
		Errors []json.RawMessage `json:"errors"`
	}
)

func (d *PlainDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	users, err := d.listUsers(ctx)
	if err != nil {
		return nil, err
	}

	machineUsers, err := d.listMachineUsers(ctx)
	if err != nil {
		return nil, err
	}

	return append(users, machineUsers...), nil
}

func (d *PlainDriver) listUsers(ctx context.Context) ([]AccountRecord, error) {
	var (
		records []AccountRecord
		after   string
	)

	for range maxPaginationPages {
		variables := map[string]any{"first": plainUsersPageSize}
		if after != "" {
			variables["after"] = after
		}

		resp, err := d.query(ctx, plainUsersQuery, variables)
		if err != nil {
			return nil, fmt.Errorf("cannot list plain users: %w", err)
		}

		page := resp.Data.Users
		if page == nil {
			return nil, fmt.Errorf("cannot list plain users: response has no users")
		}

		for _, edge := range page.Edges {
			records = append(records, plainUserRecord(edge.Node))
		}

		if !page.PageInfo.HasNextPage {
			return records, nil
		}

		// Plain says there is more but will not say where to resume. Ending
		// here would hand back a short roster with no error, and a member
		// missing from a campaign is reviewed by nobody.
		if page.PageInfo.EndCursor == "" || page.PageInfo.EndCursor == after {
			return nil, fmt.Errorf("cannot list all plain users: next page has no new cursor")
		}

		after = page.PageInfo.EndCursor
	}

	return nil, fmt.Errorf("cannot list all plain users: %w", ErrPaginationLimitReached)
}

func (d *PlainDriver) listMachineUsers(ctx context.Context) ([]AccountRecord, error) {
	var (
		records []AccountRecord
		after   string
	)

	for range maxPaginationPages {
		variables := map[string]any{
			"first":     plainMachineUsersPageSize,
			"keysFirst": plainAPIKeysPageSize,
		}
		if after != "" {
			variables["after"] = after
		}

		resp, err := d.query(ctx, plainMachineUsersQuery, variables)
		if err != nil {
			return nil, fmt.Errorf("cannot list plain machine users: %w", err)
		}

		page := resp.Data.MachineUsers
		if page == nil {
			return nil, fmt.Errorf("cannot list plain machine users: response has no machine users")
		}

		for _, edge := range page.Edges {
			records = append(records, plainMachineUserRecord(edge.Node))
		}

		if !page.PageInfo.HasNextPage {
			return records, nil
		}

		if page.PageInfo.EndCursor == "" || page.PageInfo.EndCursor == after {
			return nil, fmt.Errorf("cannot list all plain machine users: next page has no new cursor")
		}

		after = page.PageInfo.EndCursor
	}

	return nil, fmt.Errorf("cannot list all plain machine users: %w", ErrPaginationLimitReached)
}

func (d *PlainDriver) query(ctx context.Context, query string, variables map[string]any) (*plainResponse, error) {
	body := map[string]any{"query": query}
	if variables != nil {
		body["variables"] = variables
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal plain request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("cannot create plain request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute plain request: %w", err)
	}

	defer func() {
		_ = httpResp.Body.Close()
	}()

	// Plain answers a bad key with 401 and a body that is not a GraphQL
	// envelope, so the status is read before anything is decoded.
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, &plainStatusError{statusCode: httpResp.StatusCode}
	}

	var resp plainResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("cannot decode plain response: %w", err)
	}

	// Plain answers a key missing a permission with 403, but an execution
	// failure can still arrive as 200 with an errors array beside whatever
	// part of the data resolved. Partial data is a short roster, so any
	// error fails the call.
	if len(resp.Errors) > 0 {
		return nil, errPlainGraphQL
	}

	return &resp, nil
}

// plainStatusError carries the status of a refused call so the name resolver
// can hand it to nameStatusError, the package's shared
// permanent-versus-transient table. The driver only propagates it.
type plainStatusError struct {
	statusCode int
}

func (e *plainStatusError) Error() string {
	return fmt.Sprintf("cannot query plain: unexpected status %d", e.statusCode)
}

// plainUserRecord maps a workspace user. Plain keeps returning a user after
// they are removed, flagged isDeleted, and that flag is the only lifecycle
// state it has: there is no suspended or deactivated user.
func plainUserRecord(u plainUser) AccountRecord {
	email := strings.TrimSpace(u.Email)

	fullName := strings.TrimSpace(u.FullName)
	if fullName == "" {
		fullName = email
	}

	return AccountRecord{
		Email:       email,
		FullName:    fullName,
		Roles:       plainRoles(u.Role),
		Active:      new(!u.IsDeleted),
		IsAdmin:     plainIsAdmin(u.Role),
		MFAStatus:   coredata.MFAStatusUnknown,
		AuthMethod:  coredata.AccessReviewEntryAuthMethodUnknown,
		AccountType: coredata.AccessReviewEntryAccountTypeUser,
		CreatedAt:   plainTime(u.CreatedAt),
		ExternalID:  strings.TrimSpace(u.ID),
	}
}

// plainRoles reports the role by its name, which is the custom role's own
// name when the user holds one. The key would report the preset the custom
// role was built from instead.
func plainRoles(role *plainRole) []string {
	if role == nil {
		return []string{}
	}

	if name := strings.TrimSpace(role.Name); name != "" {
		return []string{name}
	}

	if role.Key != nil && *role.Key != "" {
		return []string{*role.Key}
	}

	return []string{}
}

// plainIsAdmin reads the built-in roles only. A custom role reports the key
// of the preset it started from but may grant more or less than it, so it
// reports no signal rather than one inherited from the preset.
func plainIsAdmin(role *plainRole) *bool {
	if role == nil || role.Key == nil {
		return nil
	}

	if role.CustomRoleID != nil && *role.CustomRoleID != "" {
		return nil
	}

	switch *role.Key {
	case plainRoleKeyOwner, plainRoleKeyAdmin:
		return new(true)
	case plainRoleKeySupport, plainRoleKeyViewer, plainRoleKeyNone:
		return new(false)
	default:
		return nil
	}
}

// plainMachineUserRecord maps a machine user, the identity Plain's API keys
// and AI agents act as. It has no email and no workspace role: what it may do
// is set per API key, so it reports no admin signal.
//
// A machine user authenticates with its API keys. One that holds no live
// key, as an AI agent running inside Plain does, reports no sign-in method
// rather than a key it does not have. A deleted key no longer signs anything
// in, though its last use still counts toward the last login.
func plainMachineUserRecord(m plainMachineUser) AccountRecord {
	authMethod := coredata.AccessReviewEntryAuthMethodUnknown

	for _, edge := range m.APIKeys.Edges {
		if !edge.Node.IsDeleted {
			authMethod = coredata.AccessReviewEntryAuthMethodAPIKey

			break
		}
	}

	return AccountRecord{
		FullName:    strings.TrimSpace(m.FullName),
		Roles:       plainMachineUserRoles(m.Type),
		Active:      new(!m.IsDeleted),
		MFAStatus:   coredata.MFAStatusUnknown,
		AuthMethod:  authMethod,
		AccountType: coredata.AccessReviewEntryAccountTypeServiceAccount,
		LastLogin:   plainLastKeyUse(m),
		CreatedAt:   plainTime(m.CreatedAt),
		ExternalID:  strings.TrimSpace(m.ID),
	}
}

func plainMachineUserRoles(machineUserType string) []string {
	switch machineUserType {
	case plainMachineUserTypeAPIUser:
		return []string{"API user"}
	case plainMachineUserTypeAIAgent:
		return []string{"AI agent"}
	default:
		if t := strings.TrimSpace(machineUserType); t != "" {
			return []string{t}
		}

		return []string{}
	}
}

// plainLastKeyUse is the most recent use of any of the machine user's API
// keys, deleted ones included: a key used last week and deleted since still
// says the machine user was active last week. A machine user holding more
// keys than one page reports nothing, because the latest use may be on a key
// that was not read.
func plainLastKeyUse(m plainMachineUser) *time.Time {
	if m.APIKeys.PageInfo.HasNextPage {
		return nil
	}

	var latest *time.Time

	for _, edge := range m.APIKeys.Edges {
		used := plainTime(edge.Node.LastUsedAt)
		if used == nil {
			continue
		}

		if latest == nil || used.After(*latest) {
			latest = used
		}
	}

	return latest
}

func plainTime(dt *plainDateTime) *time.Time {
	if dt == nil {
		return nil
	}

	return parseRFC3339Ptr(dt.ISO8601)
}

// plainNameResolver names the source after the Plain workspace the API key
// belongs to.
type plainNameResolver struct {
	driver *PlainDriver
}

// NewPlainNameResolver resolves the workspace name against endpoint, the
// region's GraphQL endpoint. It reuses the driver so the query path, the error
// handling and the retry transport cannot drift from the roster's.
func NewPlainNameResolver(httpClient *http.Client, endpoint string) NameResolver {
	return &plainNameResolver{driver: NewPlainDriver(httpClient, endpoint)}
}

func (r *plainNameResolver) ResolveInstanceName(ctx context.Context) (string, error) {
	resp, err := r.driver.query(ctx, plainWorkspaceQuery, nil)
	if err != nil {
		if statusErr, ok := errors.AsType[*plainStatusError](err); ok {
			return "", nameStatusError("plain workspace", statusErr.statusCode)
		}

		// A GraphQL errors array stays retryable: Plain reports execution
		// failures that way as well as refusals.
		return "", fmt.Errorf("cannot fetch plain workspace: %w", err)
	}

	if resp.Data.MyWorkspace == nil {
		return "", nil
	}

	return strings.TrimSpace(resp.Data.MyWorkspace.Name), nil
}
