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

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v3"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/dns/armdns"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/sql/armsql"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/v4"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

// ListStorageAccounts lists Microsoft.Storage/storageAccounts in the
// session's subscription. Account keys and blob containers are not read.
func ListStorageAccounts(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "storage accounts"); err != nil {
		return nil, err
	}

	client, err := armstorage.NewAccountsClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list storage accounts: %w", err)
	}

	pager := client.NewListPager(nil)

	listed, err := listAzurePages(
		ctx,
		"storage accounts",
		pager.More,
		func(ctx context.Context) ([]*armstorage.Account, error) {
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

	return mapAzureList(listed, mapStorageAccount)
}

func mapStorageAccount(account *armstorage.Account) (AssetObservation, error) {
	if account == nil {
		return AssetObservation{}, fmt.Errorf("cannot map storage account: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(account.ID),
		account.Name,
		account.Location,
		account.Tags,
		"storage account",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: storageAccountConfiguration(account, identity.group),
		SchemaVersion: StorageAccountSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func storageAccountConfiguration(account *armstorage.Account, group string) StorageAccountConfiguration {
	return StorageAccountConfiguration{
		Kind:              azureEnum(account.Kind),
		SKU:               storageAccountSKU(account),
		AccessTier:        storageAccountTier(account),
		ProvisioningState: storageAccountState(account),
		ResourceGroup:     group,
	}
}

func storageAccountSKU(account *armstorage.Account) string {
	if account.SKU == nil {
		return ""
	}

	return azureEnum(account.SKU.Name)
}

func storageAccountTier(account *armstorage.Account) string {
	if account.Properties == nil {
		return ""
	}

	return azureEnum(account.Properties.AccessTier)
}

func storageAccountState(account *armstorage.Account) string {
	if account.Properties == nil {
		return ""
	}

	return azureEnum(account.Properties.ProvisioningState)
}

// ListSQLServers lists Microsoft.Sql/servers. Databases and managed
// instances are different ARM types and are not returned here.
func ListSQLServers(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "sql servers"); err != nil {
		return nil, err
	}

	client, err := armsql.NewServersClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list sql servers: %w", err)
	}

	pager := client.NewListPager(nil)

	listed, err := listAzurePages(
		ctx,
		"sql servers",
		pager.More,
		func(ctx context.Context) ([]*armsql.Server, error) {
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

	return mapAzureList(listed, mapSQLServer)
}

func mapSQLServer(server *armsql.Server) (AssetObservation, error) {
	if server == nil {
		return AssetObservation{}, fmt.Errorf("cannot map sql server: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(server.ID),
		server.Name,
		server.Location,
		server.Tags,
		"sql server",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: sqlServerConfiguration(server, identity.group),
		SchemaVersion: SQLServerSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func sqlServerConfiguration(server *armsql.Server, group string) SQLServerConfiguration {
	return SQLServerConfiguration{
		Version:                  sqlServerVersion(server),
		State:                    sqlServerState(server),
		FullyQualifiedDomainName: sqlServerFQDN(server),
		PublicNetworkAccess:      sqlServerPublicAccess(server),
		ResourceGroup:            group,
	}
}

func sqlServerVersion(server *armsql.Server) string {
	if server.Properties == nil {
		return ""
	}

	return azureString(server.Properties.Version)
}

func sqlServerState(server *armsql.Server) string {
	if server.Properties == nil {
		return ""
	}

	return azureString(server.Properties.State)
}

func sqlServerFQDN(server *armsql.Server) string {
	if server.Properties == nil {
		return ""
	}

	return azureString(server.Properties.FullyQualifiedDomainName)
}

func sqlServerPublicAccess(server *armsql.Server) string {
	if server.Properties == nil {
		return ""
	}

	return azureEnum(server.Properties.PublicNetworkAccess)
}

// ListManagedClusters lists Microsoft.ContainerService/managedClusters.
// Agent pools and cluster credentials are not read.
func ListManagedClusters(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "managed clusters"); err != nil {
		return nil, err
	}

	client, err := armcontainerservice.NewManagedClustersClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list managed clusters: %w", err)
	}

	pager := client.NewListPager(nil)

	listed, err := listAzurePages(
		ctx,
		"managed clusters",
		pager.More,
		func(ctx context.Context) ([]*armcontainerservice.ManagedCluster, error) {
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

	return mapAzureList(listed, mapManagedCluster)
}

func mapManagedCluster(cluster *armcontainerservice.ManagedCluster) (AssetObservation, error) {
	if cluster == nil {
		return AssetObservation{}, fmt.Errorf("cannot map managed cluster: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(cluster.ID),
		cluster.Name,
		cluster.Location,
		cluster.Tags,
		"managed cluster",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: managedClusterConfiguration(cluster, identity.group),
		SchemaVersion: ManagedClusterSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func managedClusterConfiguration(
	cluster *armcontainerservice.ManagedCluster,
	group string,
) ManagedClusterConfiguration {
	return ManagedClusterConfiguration{
		KubernetesVersion: managedClusterVersion(cluster),
		ProvisioningState: managedClusterState(cluster),
		FQDN:              managedClusterFQDN(cluster),
		NetworkPlugin:     managedClusterNetwork(cluster),
		PrivateCluster:    managedClusterPrivate(cluster),
		ResourceGroup:     group,
	}
}

func managedClusterVersion(cluster *armcontainerservice.ManagedCluster) string {
	if cluster.Properties == nil {
		return ""
	}

	return azureString(cluster.Properties.KubernetesVersion)
}

func managedClusterState(cluster *armcontainerservice.ManagedCluster) string {
	if cluster.Properties == nil {
		return ""
	}

	return azureString(cluster.Properties.ProvisioningState)
}

func managedClusterFQDN(cluster *armcontainerservice.ManagedCluster) string {
	if cluster.Properties == nil {
		return ""
	}

	return azureString(cluster.Properties.Fqdn)
}

func managedClusterNetwork(cluster *armcontainerservice.ManagedCluster) string {
	if cluster.Properties == nil || cluster.Properties.NetworkProfile == nil {
		return ""
	}

	return azureEnum(cluster.Properties.NetworkProfile.NetworkPlugin)
}

func managedClusterPrivate(cluster *armcontainerservice.ManagedCluster) bool {
	if cluster.Properties == nil || cluster.Properties.APIServerAccessProfile == nil {
		return false
	}

	profile := cluster.Properties.APIServerAccessProfile
	if profile.EnablePrivateCluster == nil {
		return false
	}

	return *profile.EnablePrivateCluster
}

// ListDNSZones lists Microsoft.Network/dnsZones. Record sets are counted,
// not copied. Private DNS zones are a different ARM type.
func ListDNSZones(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "dns zones"); err != nil {
		return nil, err
	}

	client, err := armdns.NewZonesClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list dns zones: %w", err)
	}

	pager := client.NewListPager(nil)

	listed, err := listAzurePages(
		ctx,
		"dns zones",
		pager.More,
		func(ctx context.Context) ([]*armdns.Zone, error) {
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

	return mapAzureList(listed, mapDNSZone)
}

func mapDNSZone(zone *armdns.Zone) (AssetObservation, error) {
	if zone == nil {
		return AssetObservation{}, fmt.Errorf("cannot map dns zone: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(zone.ID),
		zone.Name,
		zone.Location,
		zone.Tags,
		"dns zone",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: dnsZoneConfiguration(zone, identity.group),
		SchemaVersion: DNSZoneSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func dnsZoneConfiguration(zone *armdns.Zone, group string) DNSZoneConfiguration {
	return DNSZoneConfiguration{
		ZoneType:           dnsZoneType(zone),
		NameServers:        dnsZoneNameServers(zone),
		NumberOfRecordSets: dnsZoneRecordSets(zone),
		ResourceGroup:      group,
	}
}

func dnsZoneType(zone *armdns.Zone) string {
	if zone.Properties == nil {
		return ""
	}

	return azureEnum(zone.Properties.ZoneType)
}

func dnsZoneNameServers(zone *armdns.Zone) []string {
	if zone.Properties == nil {
		return []string{}
	}

	return azureStrings(zone.Properties.NameServers)
}

func dnsZoneRecordSets(zone *armdns.Zone) int64 {
	if zone.Properties == nil {
		return 0
	}

	return azureInt64(zone.Properties.NumberOfRecordSets)
}
