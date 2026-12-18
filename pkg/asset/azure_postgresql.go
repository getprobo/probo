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

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/postgresql/armpostgresqlflexibleservers/v6"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

// ListPostgreSQLFlexibleServers lists Microsoft.DBforPostgreSQL/flexibleServers
// in the session's subscription without connecting to any databases.
func ListPostgreSQLFlexibleServers(
	ctx context.Context,
	session *azure.Session,
) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "postgresql flexible servers"); err != nil {
		return nil, err
	}

	client, err := armpostgresqlflexibleservers.NewServersClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list postgresql flexible servers: %w", err)
	}

	pager := client.NewListBySubscriptionPager(nil)

	listed, err := listAzurePages(
		ctx,
		"postgresql flexible servers",
		pager.More,
		func(ctx context.Context) ([]*armpostgresqlflexibleservers.Server, error) {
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

	return mapAzureList(listed, mapPostgreSQLFlexibleServer)
}

func mapPostgreSQLFlexibleServer(
	server *armpostgresqlflexibleservers.Server,
) (AssetObservation, error) {
	if server == nil {
		return AssetObservation{}, fmt.Errorf("cannot map postgresql flexible server: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(server.ID),
		server.Name,
		server.Location,
		server.Tags,
		"postgresql flexible server",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: postgreSQLFlexibleServerConfiguration(server, identity.group),
		SchemaVersion: PostgreSQLFlexibleServerSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func postgreSQLFlexibleServerConfiguration(
	server *armpostgresqlflexibleservers.Server,
	group string,
) PostgreSQLFlexibleServerConfiguration {
	config := PostgreSQLFlexibleServerConfiguration{ResourceGroup: group}

	if server.SKU != nil {
		config.SKU = azureString(server.SKU.Name)
	}

	properties := server.Properties
	if properties == nil {
		return config
	}

	config.Version = azureString(properties.Version)
	config.State = azureEnum(properties.State)
	config.FullyQualifiedDomainName = azureString(properties.FullyQualifiedDomainName)

	if storage := properties.Storage; storage != nil {
		config.StorageSizeGB = azureInt32(storage.StorageSizeGB)
	}

	if network := properties.Network; network != nil {
		config.PublicNetworkAccess = azureEnum(network.PublicNetworkAccess)
	}

	if backup := properties.Backup; backup != nil {
		config.BackupRetentionDays = azureInt32(backup.BackupRetentionDays)
	}

	if ha := properties.HighAvailability; ha != nil {
		config.HighAvailabilityMode = azureEnum(ha.Mode)
	}

	return config
}
