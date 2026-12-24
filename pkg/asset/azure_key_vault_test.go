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

package asset

import (
	"encoding/json"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/keyvault/armkeyvault/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

func TestMapAzureKeyVault_UsesVaultFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.KeyVault/vaults/orders-vault"
	observed, err := mapKeyVault(
		&armkeyvault.Vault{
			ID:       &id,
			Name:     new("orders-vault"),
			Location: new("westeurope"),
			Tags:     map[string]*string{"Environment": new("test")},
			Properties: &armkeyvault.VaultProperties{
				SKU:                     &armkeyvault.SKU{Name: new(armkeyvault.SKUNameStandard)},
				ProvisioningState:       new(armkeyvault.VaultProvisioningStateSucceeded),
				PublicNetworkAccess:     new("Disabled"),
				EnableRbacAuthorization: new(true),
				EnableSoftDelete:        new(true),
				EnablePurgeProtection:   new(false),
				TenantID:                new("omitted-tenant"),
				AccessPolicies:          []*armkeyvault.AccessPolicyEntry{{ObjectID: new("omitted-principal")}},
			},
		},
	)
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "orders-vault", observed.Name)
	assert.Equal(t, new("westeurope"), observed.Region)
	assert.Equal(t, []AssetTag{{Key: "Environment", Value: "test"}}, observed.Tags)
	assert.Equal(t, KeyVaultSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{
			"sku": "standard",
			"provisioning_state": "Succeeded",
			"public_network_access": "Disabled",
			"rbac_authorization_enabled": true,
			"soft_delete_enabled": true,
			"purge_protection_enabled": false,
			"resource_group": "app"
		}`,
		string(raw),
	)
}

func TestMapAzureKeyVault_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.KeyVault/vaults/orders-vault"

	for _, properties := range []*armkeyvault.VaultProperties{nil, {}} {
		observed, err := mapKeyVault(&armkeyvault.Vault{ID: &id, Properties: properties})
		require.NoError(t, err)
		assert.Equal(t, "orders-vault", observed.Name)
		assert.Equal(t, KeyVaultConfiguration{ResourceGroup: "app"}, observed.Configuration)
	}
}

func TestMapAzureKeyVault_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapKeyVault(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapKeyVault(&armkeyvault.Vault{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListKeyVaults_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListKeyVaults(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list key vaults: missing subscription")

	_, err = ListKeyVaults(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list key vaults: missing subscription")
}
