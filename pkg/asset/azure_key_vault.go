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
	"context"
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/keyvault/armkeyvault/v2"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

// ListKeyVaults lists Microsoft.KeyVault/vaults in the session's subscription.
// The collector never requests keys, secrets or certificates.
func ListKeyVaults(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "key vaults"); err != nil {
		return nil, err
	}

	client, err := armkeyvault.NewVaultsClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list key vaults: %w", err)
	}

	pager := client.NewListBySubscriptionPager(nil)

	listed, err := listAzurePages(
		ctx,
		"key vaults",
		pager.More,
		func(ctx context.Context) ([]*armkeyvault.Vault, error) {
			page, err := pager.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			return page.Value, nil
		},
	)
	if err != nil {
		return nil, err
	}

	return mapAzureList(listed, mapKeyVault)
}

func mapKeyVault(vault *armkeyvault.Vault) (AssetObservation, error) {
	if vault == nil {
		return AssetObservation{}, fmt.Errorf("cannot map key vault: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(vault.ID),
		vault.Name,
		vault.Location,
		vault.Tags,
		"key vault",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: keyVaultConfiguration(vault, identity.group),
		SchemaVersion: KeyVaultSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func keyVaultConfiguration(vault *armkeyvault.Vault, group string) KeyVaultConfiguration {
	config := KeyVaultConfiguration{ResourceGroup: group}

	properties := vault.Properties
	if properties == nil {
		return config
	}

	config.ProvisioningState = azureEnum(properties.ProvisioningState)
	config.PublicNetworkAccess = azureString(properties.PublicNetworkAccess)
	config.RBACAuthorizationEnabled = properties.EnableRbacAuthorization
	config.SoftDeleteEnabled = properties.EnableSoftDelete
	config.PurgeProtectionEnabled = properties.EnablePurgeProtection

	if sku := properties.SKU; sku != nil {
		config.SKU = azureEnum(sku.Name)
	}

	return config
}
