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

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v3"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/dns/armdns"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/sql/armsql"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

func TestMapAzureStorageAccount_UsesAccountFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Storage/storageAccounts/appdata"
	kind := armstorage.KindStorageV2
	sku := armstorage.SKUNameStandardLRS
	tier := armstorage.AccessTierHot
	state := armstorage.ProvisioningStateSucceeded
	observed, err := mapStorageAccount(&armstorage.Account{
		ID:       &id,
		Name:     new("appdata"),
		Location: new("westeurope"),
		Kind:     &kind,
		SKU:      &armstorage.SKU{Name: &sku},
		Properties: &armstorage.AccountProperties{
			AccessTier:        &tier,
			ProvisioningState: &state,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "appdata", observed.Name)
	assert.Equal(t, StorageAccountSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"kind": "StorageV2",
		"sku": "Standard_LRS",
		"access_tier": "Hot",
		"provisioning_state": "Succeeded",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureStorageAccount_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Storage/storageAccounts/appdata"
	observed, err := mapStorageAccount(&armstorage.Account{ID: &id, Name: new("appdata")})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"kind": "",
		"sku": "",
		"access_tier": "",
		"provisioning_state": "",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureStorageAccount_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapStorageAccount(nil)
	require.ErrorContains(t, err, "missing resource id")
}

func TestListStorageAccounts_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListStorageAccounts(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list storage accounts: missing subscription")

	_, err = ListStorageAccounts(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list storage accounts: missing subscription")
}

func TestMapAzureSQLServer_UsesServerFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Sql/servers/app"
	version := "12.0"
	state := "Ready"
	fqdn := "app.database.windows.net"
	access := armsql.ServerNetworkAccessFlagEnabled
	observed, err := mapSQLServer(&armsql.Server{
		ID:       &id,
		Name:     new("app"),
		Location: new("westeurope"),
		Properties: &armsql.ServerProperties{
			Version:                  &version,
			State:                    &state,
			FullyQualifiedDomainName: &fqdn,
			PublicNetworkAccess:      &access,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, SQLServerSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"version": "12.0",
		"state": "Ready",
		"fully_qualified_domain_name": "app.database.windows.net",
		"public_network_access": "Enabled",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureSQLServer_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Sql/servers/app"
	observed, err := mapSQLServer(&armsql.Server{ID: &id, Name: new("app")})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"version": "",
		"state": "",
		"fully_qualified_domain_name": "",
		"public_network_access": "",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureSQLServer_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapSQLServer(nil)
	require.ErrorContains(t, err, "missing resource id")
}

func TestListSQLServers_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListSQLServers(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list sql servers: missing subscription")

	_, err = ListSQLServers(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list sql servers: missing subscription")
}

func TestMapAzureManagedCluster_UsesClusterFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.ContainerService/managedClusters/app"
	version := "1.31.1"
	state := "Succeeded"
	fqdn := "app.hcp.westeurope.azmk8s.io"
	plugin := armcontainerservice.NetworkPluginAzure
	private := true
	observed, err := mapManagedCluster(&armcontainerservice.ManagedCluster{
		ID:       &id,
		Name:     new("app"),
		Location: new("westeurope"),
		Properties: &armcontainerservice.ManagedClusterProperties{
			KubernetesVersion: &version,
			ProvisioningState: &state,
			Fqdn:              &fqdn,
			NetworkProfile:    &armcontainerservice.NetworkProfile{NetworkPlugin: &plugin},
			APIServerAccessProfile: &armcontainerservice.ManagedClusterAPIServerAccessProfile{
				EnablePrivateCluster: &private,
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, ManagedClusterSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"kubernetes_version": "1.31.1",
		"provisioning_state": "Succeeded",
		"fqdn": "app.hcp.westeurope.azmk8s.io",
		"network_plugin": "azure",
		"private_cluster": true,
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureManagedCluster_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.ContainerService/managedClusters/app"
	observed, err := mapManagedCluster(&armcontainerservice.ManagedCluster{ID: &id, Name: new("app")})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"kubernetes_version": "",
		"provisioning_state": "",
		"fqdn": "",
		"network_plugin": "",
		"private_cluster": false,
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureManagedCluster_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapManagedCluster(nil)
	require.ErrorContains(t, err, "missing resource id")
}

func TestListManagedClusters_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListManagedClusters(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list managed clusters: missing subscription")

	_, err = ListManagedClusters(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list managed clusters: missing subscription")
}

func TestMapAzureDNSZone_UsesZoneFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/dnszones/example.com"
	zoneType := armdns.ZoneTypePublic
	records := int64(3)
	ns1 := "ns1-01.azure-dns.com."
	observed, err := mapDNSZone(&armdns.Zone{
		ID:       &id,
		Name:     new("example.com"),
		Location: new("global"),
		Properties: &armdns.ZoneProperties{
			ZoneType:           &zoneType,
			NameServers:        []*string{nil, &ns1},
			NumberOfRecordSets: &records,
		},
	})
	require.NoError(t, err)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "global", *observed.Region)
	assert.Equal(t, DNSZoneSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"zone_type": "Public",
		"name_servers": ["ns1-01.azure-dns.com."],
		"number_of_record_sets": 3,
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureDNSZone_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/dnszones/example.com"
	observed, err := mapDNSZone(&armdns.Zone{ID: &id, Name: new("example.com")})
	require.NoError(t, err)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"zone_type": "",
		"name_servers": [],
		"number_of_record_sets": 0,
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureDNSZone_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapDNSZone(nil)
	require.ErrorContains(t, err, "missing resource id")
}

func TestListDNSZones_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListDNSZones(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list dns zones: missing subscription")

	_, err = ListDNSZones(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list dns zones: missing subscription")
}
