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
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
)

// Microsoft365Driver fetches user accounts from a Microsoft 365 / Microsoft
// Entra ID tenant via the Microsoft Graph API using a pre-authenticated
// HTTP client (Bearer token).
type Microsoft365Driver struct {
	httpClient *http.Client
	logger     *log.Logger
	baseURL    string
}

var _ Driver = (*Microsoft365Driver)(nil)

const (
	// Microsoft Graph path elements joined onto the driver's base URL.
	microsoft365UsersPath                   = "users"
	microsoft365DirectoryRolesPath          = "directoryRoles"
	microsoft365RoleMembersPath             = "members"
	microsoft365GroupsPath                  = "groups"
	microsoft365TransitiveMembersPath       = "transitiveMembers"
	microsoft365ReportsPath                 = "reports"
	microsoft365AuthenticationMethodsPath   = "authenticationMethods"
	microsoft365UserRegistrationDetailsPath = "userRegistrationDetails"
	microsoft365OrganizationPath            = "organization"

	microsoft365UsersSelect          = "id,userPrincipalName,mail,displayName,givenName,surname,accountEnabled,jobTitle,department,createdDateTime"
	microsoft365UserTypeMemberFilter = "userType eq 'Member'"
	microsoft365UsersPageSize        = 999
	microsoft365UserODataType        = "#microsoft.graph.user"
	microsoft365GroupODataType       = "#microsoft.graph.group"
	microsoft365MaxPaginationOK      = maxPaginationPages
)

// adminRoleDisplayNames lists the directory role display names that the
// driver treats as administrative. Microsoft splits administration across
// many roles; matching by display name keeps the driver readable.
var adminRoleDisplayNames = map[string]bool{
	"Global Administrator":                    true,
	"Company Administrator":                   true,
	"Privileged Role Administrator":           true,
	"Privileged Authentication Administrator": true,
	"Security Administrator":                  true,
	"User Administrator":                      true,
	"Conditional Access Administrator":        true,
	"Compliance Administrator":                true,
	"Application Administrator":               true,
	"Cloud Application Administrator":         true,
	"Authentication Administrator":            true,
}

// NewMicrosoft365Driver builds a driver against baseURL, the versioned
// Microsoft Graph origin (e.g. https://graph.microsoft.com/v1.0).
func NewMicrosoft365Driver(httpClient *http.Client, logger *log.Logger, baseURL string) *Microsoft365Driver {
	return &Microsoft365Driver{
		httpClient: &http.Client{
			Transport: &retryRoundTripper{
				next:       httpClient.Transport,
				maxRetries: 3,
			},
		},
		logger:  logger,
		baseURL: baseURL,
	}
}

type microsoft365User struct {
	ID                string `json:"id"`
	UserPrincipalName string `json:"userPrincipalName"`
	Mail              string `json:"mail"`
	DisplayName       string `json:"displayName"`
	GivenName         string `json:"givenName"`
	Surname           string `json:"surname"`
	AccountEnabled    bool   `json:"accountEnabled"`
	JobTitle          string `json:"jobTitle"`
	Department        string `json:"department"`
	CreatedDateTime   string `json:"createdDateTime"`
}

type microsoft365UsersPage struct {
	Value    []microsoft365User `json:"value"`
	NextLink string             `json:"@odata.nextLink"`
}

type microsoft365DirectoryRole struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

type microsoft365RolesPage struct {
	Value    []microsoft365DirectoryRole `json:"value"`
	NextLink string                      `json:"@odata.nextLink"`
}

type microsoft365DirectoryObject struct {
	ID        string `json:"id"`
	ODataType string `json:"@odata.type"`
}

type microsoft365MembersPage struct {
	Value    []microsoft365DirectoryObject `json:"value"`
	NextLink string                        `json:"@odata.nextLink"`
}

type microsoft365UserRegistrationDetails struct {
	ID                string `json:"id"`
	UserPrincipalName string `json:"userPrincipalName"`
	IsMFARegistered   *bool  `json:"isMfaRegistered"`
}

type microsoft365UserRegistrationDetailsPage struct {
	Value    []microsoft365UserRegistrationDetails `json:"value"`
	NextLink string                                `json:"@odata.nextLink"`
}

func (d *Microsoft365Driver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	roles, err := d.listDirectoryRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("cannot list directory roles: %w", err)
	}

	rolesByUser := make(map[string][]string)
	usersByGroup := make(map[string][]string)

	for _, role := range roles {
		members, err := d.listRoleMembers(ctx, role.ID)
		if err != nil {
			return nil, fmt.Errorf("cannot list members of role %q: %w", role.DisplayName, err)
		}

		for _, m := range members {
			userIDs := []string{m.ID}

			switch m.ODataType {
			case "", microsoft365UserODataType:
			case microsoft365GroupODataType:
				groupUserIDs, ok := usersByGroup[m.ID]
				if !ok {
					groupUserIDs, err = d.listGroupUserIDs(ctx, m.ID)
					if err != nil {
						return nil, fmt.Errorf("cannot list members of group %q in role %q: %w", m.ID, role.DisplayName, err)
					}

					usersByGroup[m.ID] = groupUserIDs
				}

				userIDs = groupUserIDs
			default:
				continue
			}

			for _, id := range userIDs {
				if !slices.Contains(rolesByUser[id], role.DisplayName) {
					rolesByUser[id] = append(rolesByUser[id], role.DisplayName)
				}
			}
		}
	}

	users, err := d.listUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("cannot list users: %w", err)
	}

	// MFA registration details require AuditLog.Read.All and an Entra ID
	// P1/P2 licence. A failure here must not abort the account fetch — leave
	// MFA unknown so the campaign can still proceed. Context cancel/deadline
	// still fail the fetch so a timed-out source does not commit an
	// incomplete result as success.
	mfaStatuses, err := d.listMFAStatuses(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("cannot list MFA statuses: %w", err)
		}

		d.logger.WarnCtx(ctx, "cannot list microsoft 365 MFA statuses, reporting MFA unknown", log.Error(err))

		mfaStatuses = map[string]coredata.MFAStatus{}
	}

	records := make([]AccountRecord, 0, len(users))
	for _, u := range users {
		email := u.Mail
		if email == "" {
			email = u.UserPrincipalName
		}

		// Skip accounts without any usable identifier so the access
		// review only lists real members, matching the SCIM bridge.
		if email == "" {
			continue
		}

		userRoles := rolesByUser[u.ID]

		roles := userRoles
		if len(roles) == 0 {
			roles = []string{"User"}
		}

		active := u.AccountEnabled
		rec := AccountRecord{
			Email:       email,
			FullName:    u.DisplayName,
			Roles:       roles,
			JobTitle:    u.JobTitle,
			Active:      &active,
			IsAdmin:     microsoft365IsAdmin(userRoles),
			MFAStatus:   microsoft365MFAStatus(u, mfaStatuses),
			AuthMethod:  coredata.AccessReviewEntryAuthMethodSSO,
			AccountType: coredata.AccessReviewEntryAccountTypeUser,
			ExternalID:  u.ID,
		}

		if u.CreatedDateTime != "" {
			if t, err := time.Parse(time.RFC3339, u.CreatedDateTime); err == nil {
				rec.CreatedAt = &t
			}
		}

		records = append(records, rec)
	}

	return records, nil
}

// microsoft365IsAdmin leaves roles outside adminRoleDisplayNames unknown:
// the allowlist is not an exhaustive map of privileged roles.
func microsoft365IsAdmin(roles []string) *bool {
	if len(roles) == 0 {
		return new(false)
	}

	for _, r := range roles {
		if adminRoleDisplayNames[r] {
			return new(true)
		}
	}

	return nil
}

func microsoft365MFAStatus(u microsoft365User, statuses map[string]coredata.MFAStatus) coredata.MFAStatus {
	if status, ok := statuses[u.ID]; ok {
		return status
	}

	if status, ok := statuses[strings.ToLower(u.UserPrincipalName)]; ok {
		return status
	}

	return coredata.MFAStatusUnknown
}

func microsoft365RegistrationMFAStatus(
	details microsoft365UserRegistrationDetails,
) coredata.MFAStatus {
	if details.IsMFARegistered == nil {
		return coredata.MFAStatusUnknown
	}

	if *details.IsMFARegistered {
		return coredata.MFAStatusEnabled
	}

	return coredata.MFAStatusDisabled
}

func (d *Microsoft365Driver) listUsers(ctx context.Context) ([]microsoft365User, error) {
	pageURL, err := buildMicrosoft365UsersURL(d.baseURL)
	if err != nil {
		return nil, err
	}

	var all []microsoft365User

	for range microsoft365MaxPaginationOK {
		var page microsoft365UsersPage
		if err := d.fetchJSON(ctx, pageURL, &page); err != nil {
			return nil, err
		}

		all = append(all, page.Value...)
		if page.NextLink == "" {
			return all, nil
		}

		pageURL, err = d.nextPageURL(page.NextLink)
		if err != nil {
			return nil, err
		}
	}

	return nil, fmt.Errorf("cannot list all microsoft 365 users: %w", ErrPaginationLimitReached)
}

// nextPageURL guards the @odata.nextLink Graph hands back: every Graph
// collection the driver reads pages through an absolute URL, and the tenant's
// bearer token rides along on each one.
func (d *Microsoft365Driver) nextPageURL(next string) (string, error) {
	return sameHostNextPageURL("microsoft 365", d.baseURL, next)
}

func buildMicrosoft365UsersURL(baseURL string) (string, error) {
	endpoint, err := url.JoinPath(baseURL, microsoft365UsersPath)
	if err != nil {
		return "", fmt.Errorf("cannot build graph users URL: %w", err)
	}

	u, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("cannot parse graph users URL: %w", err)
	}

	q := u.Query()
	q.Set("$select", microsoft365UsersSelect)
	q.Set("$top", strconv.Itoa(microsoft365UsersPageSize))
	q.Set("$filter", microsoft365UserTypeMemberFilter)
	u.RawQuery = q.Encode()

	return u.String(), nil
}

func (d *Microsoft365Driver) listMFAStatuses(ctx context.Context) (map[string]coredata.MFAStatus, error) {
	pageURL, err := buildMicrosoft365UserRegistrationDetailsURL(d.baseURL)
	if err != nil {
		return nil, err
	}

	statuses := make(map[string]coredata.MFAStatus)

	for range microsoft365MaxPaginationOK {
		var page microsoft365UserRegistrationDetailsPage
		if err := d.fetchJSON(ctx, pageURL, &page); err != nil {
			return nil, err
		}

		for _, details := range page.Value {
			status := microsoft365RegistrationMFAStatus(details)
			if details.ID != "" {
				statuses[details.ID] = status
			}

			if details.UserPrincipalName != "" {
				statuses[strings.ToLower(details.UserPrincipalName)] = status
			}
		}

		if page.NextLink == "" {
			return statuses, nil
		}

		pageURL, err = d.nextPageURL(page.NextLink)
		if err != nil {
			return nil, err
		}
	}

	return nil, fmt.Errorf("cannot list all microsoft 365 MFA statuses: %w", ErrPaginationLimitReached)
}

func buildMicrosoft365UserRegistrationDetailsURL(baseURL string) (string, error) {
	endpoint, err := url.JoinPath(
		baseURL,
		microsoft365ReportsPath,
		microsoft365AuthenticationMethodsPath,
		microsoft365UserRegistrationDetailsPath,
	)
	if err != nil {
		return "", fmt.Errorf("cannot build graph user registration details URL: %w", err)
	}

	u, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("cannot parse graph user registration details URL: %w", err)
	}

	return u.String(), nil
}

func (d *Microsoft365Driver) listDirectoryRoles(ctx context.Context) ([]microsoft365DirectoryRole, error) {
	endpoint, err := url.JoinPath(d.baseURL, microsoft365DirectoryRolesPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build graph directory roles URL: %w", err)
	}

	var all []microsoft365DirectoryRole

	for range microsoft365MaxPaginationOK {
		var page microsoft365RolesPage
		if err := d.fetchJSON(ctx, endpoint, &page); err != nil {
			return nil, err
		}

		all = append(all, page.Value...)
		if page.NextLink == "" {
			return all, nil
		}

		endpoint, err = d.nextPageURL(page.NextLink)
		if err != nil {
			return nil, err
		}
	}

	return nil, fmt.Errorf("cannot list all microsoft 365 directory roles: %w", ErrPaginationLimitReached)
}

func (d *Microsoft365Driver) listRoleMembers(ctx context.Context, roleID string) ([]microsoft365DirectoryObject, error) {
	endpoint, err := url.JoinPath(d.baseURL, microsoft365DirectoryRolesPath, url.PathEscape(roleID), microsoft365RoleMembersPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build graph role members URL: %w", err)
	}

	members, err := d.listMembers(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("cannot list role members: %w", err)
	}

	return members, nil
}

// listGroupUserIDs returns the users of a role-assignable group so they
// inherit the group's role.
func (d *Microsoft365Driver) listGroupUserIDs(ctx context.Context, groupID string) ([]string, error) {
	endpoint, err := url.JoinPath(d.baseURL, microsoft365GroupsPath, url.PathEscape(groupID), microsoft365TransitiveMembersPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build graph group transitive members URL: %w", err)
	}

	members, err := d.listMembers(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("cannot list group transitive members: %w", err)
	}

	var userIDs []string

	for _, m := range members {
		if m.ODataType == microsoft365UserODataType {
			userIDs = append(userIDs, m.ID)
		}
	}

	return userIDs, nil
}

func (d *Microsoft365Driver) listMembers(ctx context.Context, endpoint string) ([]microsoft365DirectoryObject, error) {
	var all []microsoft365DirectoryObject

	for range microsoft365MaxPaginationOK {
		var page microsoft365MembersPage
		if err := d.fetchJSON(ctx, endpoint, &page); err != nil {
			return nil, err
		}

		all = append(all, page.Value...)
		if page.NextLink == "" {
			return all, nil
		}

		next, err := d.nextPageURL(page.NextLink)
		if err != nil {
			return nil, err
		}

		endpoint = next
	}

	return nil, fmt.Errorf("cannot list all members: %w", ErrPaginationLimitReached)
}

func (d *Microsoft365Driver) fetchJSON(ctx context.Context, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("cannot create graph request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("cannot execute graph request: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("microsoft graph error: status %d, body: %s", resp.StatusCode, string(body))
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("cannot decode graph response: %w", err)
	}

	return nil
}

// microsoft365NameResolver resolves the Microsoft 365 tenant display name
// via the Microsoft Graph organization endpoint.
type microsoft365NameResolver struct {
	httpClient *http.Client
	baseURL    string
}

// NewMicrosoft365NameResolver resolves the tenant name against baseURL, the
// versioned Microsoft Graph origin (e.g. https://graph.microsoft.com/v1.0).
func NewMicrosoft365NameResolver(httpClient *http.Client, baseURL string) NameResolver {
	return &microsoft365NameResolver{httpClient: httpClient, baseURL: baseURL}
}

func (r *microsoft365NameResolver) ResolveInstanceName(ctx context.Context) (string, error) {
	endpoint, err := url.JoinPath(r.baseURL, microsoft365OrganizationPath)
	if err != nil {
		return "", fmt.Errorf("cannot build microsoft 365 organization URL: %w", err)
	}

	msURL, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("cannot parse microsoft 365 organization URL: %w", err)
	}

	q := msURL.Query()
	q.Set("$select", "displayName,verifiedDomains")
	msURL.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, msURL.String(), nil)
	if err != nil {
		return "", fmt.Errorf("cannot create microsoft 365 organization request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := r.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("cannot execute microsoft 365 organization request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return "", nameStatusError("microsoft 365 organization", httpResp.StatusCode)
	}

	var resp struct {
		Value []struct {
			DisplayName     string `json:"displayName"`
			VerifiedDomains []struct {
				Name      string `json:"name"`
				IsDefault bool   `json:"isDefault"`
			} `json:"verifiedDomains"`
		} `json:"value"`
	}
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return "", fmt.Errorf("cannot decode microsoft 365 organization response: %w", err)
	}

	if len(resp.Value) == 0 {
		return "", nil
	}

	org := resp.Value[0]
	if org.DisplayName != "" {
		return org.DisplayName, nil
	}

	for _, d := range org.VerifiedDomains {
		if d.IsDefault {
			return d.Name, nil
		}
	}

	if len(org.VerifiedDomains) > 0 {
		return org.VerifiedDomains[0].Name, nil
	}

	return "", nil
}
