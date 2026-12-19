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

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/postgresql/armpostgresqlflexibleservers/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

func TestMapAzurePostgreSQLFlexibleServer_UsesServerFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.DBforPostgreSQL/flexibleServers/orders"
	observed, err := mapPostgreSQLFlexibleServer(
		&armpostgresqlflexibleservers.Server{
			ID:       &id,
			Name:     new("orders"),
			Location: new("westeurope"),
			Tags:     map[string]*string{"Environment": new("test")},
			SKU:      &armpostgresqlflexibleservers.SKU{Name: new("Standard_D2s_v3")},
			Properties: &armpostgresqlflexibleservers.ServerProperties{
				Version:                    new("16"),
				State:                      new(armpostgresqlflexibleservers.ServerStateReady),
				FullyQualifiedDomainName:   new("orders.postgres.database.azure.com"),
				AdministratorLogin:         new("omitted-login"),
				AdministratorLoginPassword: new("omitted-password"),
				Storage: &armpostgresqlflexibleservers.Storage{
					StorageSizeGB: new(int32(128)),
				},
				Network: &armpostgresqlflexibleservers.Network{
					PublicNetworkAccess: new(armpostgresqlflexibleservers.ServerPublicNetworkAccessStateDisabled),
				},
				Backup: &armpostgresqlflexibleservers.Backup{
					BackupRetentionDays: new(int32(14)),
				},
				HighAvailability: &armpostgresqlflexibleservers.HighAvailability{
					Mode: new(armpostgresqlflexibleservers.HighAvailabilityModeZoneRedundant),
				},
			},
		},
	)
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "orders", observed.Name)
	assert.Equal(t, new("westeurope"), observed.Region)
	assert.Equal(t, []AssetTag{{Key: "Environment", Value: "test"}}, observed.Tags)
	assert.Equal(t, PostgreSQLFlexibleServerSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{
			"version": "16",
			"state": "Ready",
			"sku": "Standard_D2s_v3",
			"fully_qualified_domain_name": "orders.postgres.database.azure.com",
			"storage_size_gb": 128,
			"public_network_access": "Disabled",
			"backup_retention_days": 14,
			"high_availability_mode": "ZoneRedundant",
			"resource_group": "app"
		}`,
		string(raw),
	)
}

func TestMapAzurePostgreSQLFlexibleServer_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.DBforPostgreSQL/flexibleServers/orders"

	for _, properties := range []*armpostgresqlflexibleservers.ServerProperties{nil, {}} {
		observed, err := mapPostgreSQLFlexibleServer(
			&armpostgresqlflexibleservers.Server{ID: &id, Properties: properties},
		)
		require.NoError(t, err)
		assert.Equal(t, "orders", observed.Name)
		assert.Equal(t, PostgreSQLFlexibleServerConfiguration{ResourceGroup: "app"}, observed.Configuration)
	}
}

func TestMapAzurePostgreSQLFlexibleServer_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapPostgreSQLFlexibleServer(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapPostgreSQLFlexibleServer(&armpostgresqlflexibleservers.Server{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListPostgreSQLFlexibleServers_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListPostgreSQLFlexibleServers(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list postgresql flexible servers: missing subscription")

	_, err = ListPostgreSQLFlexibleServers(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list postgresql flexible servers: missing subscription")
}
