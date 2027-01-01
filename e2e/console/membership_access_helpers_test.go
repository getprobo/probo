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
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.probo.inc/probo/e2e/internal/testutil"
	"go.probo.inc/probo/pkg/cli/config"
)

const (
	membershipAccessCreateOrganizationMutation = `
		mutation($input: CreateOrganizationInput!) {
			createOrganization(input: $input) {
				organization { id }
			}
		}
	`

	membershipAccessConsoleProbeQuery = `
		query {
			__typename
		}
	`

	membershipAccessCreateAccessTokenMutation = `
		mutation($input: CreateOAuth2AccessTokenInput!) {
			createOAuth2AccessToken(input: $input) {
				token
			}
		}
	`

	membershipAccessAuthorizeDeviceMutation = `
		mutation($input: AuthorizeDeviceInput!) {
			authorizeDevice(input: $input) {
				success
				consentId
			}
		}
	`

	membershipAccessDeactivateUserMutation = `
		mutation($input: DeactivateUserInput!) {
			deactivateUser(input: $input) {
				success
			}
		}
	`
)

func createOrganizationAs(
	t *testing.T,
	client *testutil.Client,
	name string,
) (string, error) {
	t.Helper()

	var result struct {
		CreateOrganization struct {
			Organization struct {
				ID string `json:"id"`
			} `json:"organization"`
		} `json:"createOrganization"`
	}

	err := client.ExecuteConnect(
		membershipAccessCreateOrganizationMutation,
		map[string]any{
			"input": map[string]any{
				"name": name,
			},
		},
		&result,
	)
	if err != nil {
		return "", err
	}

	return result.CreateOrganization.Organization.ID, nil
}

func createOrganizationShouldFail(
	t *testing.T,
	client *testutil.Client,
	name string,
) error {
	t.Helper()

	return client.ExecuteConnectShouldFail(
		membershipAccessCreateOrganizationMutation,
		map[string]any{
			"input": map[string]any{
				"name": name,
			},
		},
	)
}

func consoleProbeShouldFail(t *testing.T, client *testutil.Client) error {
	t.Helper()

	return client.ExecuteShouldFail(membershipAccessConsoleProbeQuery, nil)
}

func deactivateUser(
	t *testing.T,
	owner *testutil.Client,
	member *testutil.Client,
) error {
	t.Helper()

	var result struct {
		DeactivateUser struct {
			Success bool `json:"success"`
		} `json:"deactivateUser"`
	}

	err := owner.ExecuteConnect(
		membershipAccessDeactivateUserMutation,
		map[string]any{
			"input": map[string]any{
				"organizationId": owner.GetOrganizationID().String(),
				"profileId":      member.GetProfileID().String(),
			},
		},
		&result,
	)
	if err != nil {
		return fmt.Errorf("cannot deactivate user: %w", err)
	}

	if !result.DeactivateUser.Success {
		return fmt.Errorf("deactivate user returned success=false")
	}

	return nil
}

func membershipAccessAccessTokenVariables() map[string]any {
	return map[string]any{
		"input": map[string]any{
			"name":      "Membership access token",
			"expiresAt": time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339),
			"scopes":    []string{"v1:org:read"},
		},
	}
}

func createAccessTokenAs(t *testing.T, client *testutil.Client) (string, error) {
	t.Helper()

	var result struct {
		CreateOAuth2AccessToken struct {
			Token string `json:"token"`
		} `json:"createOAuth2AccessToken"`
	}

	err := client.ExecuteConnect(
		membershipAccessCreateAccessTokenMutation,
		membershipAccessAccessTokenVariables(),
		&result,
	)
	if err != nil {
		return "", err
	}

	return result.CreateOAuth2AccessToken.Token, nil
}

func createAccessTokenShouldFail(t *testing.T, client *testutil.Client) error {
	t.Helper()

	return client.ExecuteConnectShouldFail(
		membershipAccessCreateAccessTokenMutation,
		membershipAccessAccessTokenVariables(),
	)
}

func startCLIDeviceFlow(
	t *testing.T,
	client *testutil.Client,
) (*testutil.OAuth2DeviceAuthResponse, error) {
	t.Helper()

	deviceResp, raw, err := testutil.OAuth2DeviceAuth(
		client,
		config.CLIClientID,
		config.CLIClientScopes,
	)
	if err != nil {
		return nil, fmt.Errorf("cannot start device flow: %w", err)
	}

	if deviceResp == nil {
		return nil, fmt.Errorf(
			"device authorization returned %d: %s",
			raw.StatusCode,
			string(raw.Body),
		)
	}

	return deviceResp, nil
}

func authorizeDeviceShouldFail(
	t *testing.T,
	client *testutil.Client,
	userCode string,
) error {
	t.Helper()

	return client.ExecuteConnectShouldFail(
		membershipAccessAuthorizeDeviceMutation,
		map[string]any{
			"input": map[string]any{"userCode": userCode},
		},
	)
}

func requireDeviceFlowPending(
	t *testing.T,
	client *testutil.Client,
	deviceCode string,
) error {
	t.Helper()

	tokenResp, errResp, raw, err := testutil.OAuth2TokenWithDeviceCode(
		client,
		config.CLIClientID,
		deviceCode,
	)
	if err != nil {
		return fmt.Errorf("cannot poll device token: %w", err)
	}

	if tokenResp != nil {
		return fmt.Errorf("device flow issued a token")
	}

	if errResp == nil || errResp.Code != "authorization_pending" {
		return fmt.Errorf(
			"expected authorization_pending, got %d: %s",
			raw.StatusCode,
			string(raw.Body),
		)
	}

	return nil
}

func completeCLIDeviceFlow(t *testing.T, client *testutil.Client) error {
	t.Helper()

	deviceResp, err := startCLIDeviceFlow(t, client)
	if err != nil {
		return err
	}

	verifyResp, err := testutil.OAuth2DeviceVerify(client, deviceResp.UserCode)
	if err != nil {
		return fmt.Errorf("cannot verify device: %w", err)
	}

	if verifyResp.StatusCode != http.StatusOK {
		return fmt.Errorf("device verification failed: %s", string(verifyResp.Body))
	}

	time.Sleep(time.Duration(deviceResp.Interval+1) * time.Second)

	tokenResp, _, raw, err := testutil.OAuth2TokenWithDeviceCode(
		client,
		config.CLIClientID,
		deviceResp.DeviceCode,
	)
	if err != nil {
		return fmt.Errorf("cannot poll device token: %w", err)
	}

	if tokenResp == nil || tokenResp.AccessToken == "" {
		return fmt.Errorf(
			"device flow did not issue a token, got %d: %s",
			raw.StatusCode,
			string(raw.Body),
		)
	}

	return nil
}
