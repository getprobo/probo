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

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/redis/armredis/v4"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/redisenterprise/armredisenterprise/v4"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

// ListRedisCaches lists Microsoft.Cache/Redis in the session's subscription.
func ListRedisCaches(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "redis caches"); err != nil {
		return nil, err
	}

	client, err := armredis.NewClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list redis caches: %w", err)
	}

	pager := client.NewListBySubscriptionPager(nil)

	listed, err := listAzurePages(
		ctx,
		"redis caches",
		pager.More,
		func(ctx context.Context) ([]*armredis.ResourceInfo, error) {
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

	return mapAzureList(listed, mapRedisCache)
}

func mapRedisCache(cache *armredis.ResourceInfo) (AssetObservation, error) {
	if cache == nil {
		return AssetObservation{}, fmt.Errorf("cannot map redis cache: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(cache.ID),
		cache.Name,
		cache.Location,
		cache.Tags,
		"redis cache",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: redisCacheConfiguration(cache, identity.group),
		SchemaVersion: RedisCacheSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func redisCacheConfiguration(cache *armredis.ResourceInfo, group string) RedisCacheConfiguration {
	config := RedisCacheConfiguration{ResourceGroup: group}

	properties := cache.Properties
	if properties == nil {
		return config
	}

	config.RedisVersion = azureString(properties.RedisVersion)
	config.HostName = azureString(properties.HostName)
	config.MinimumTLSVersion = azureEnum(properties.MinimumTLSVersion)
	config.PublicNetworkAccess = azureEnum(properties.PublicNetworkAccess)
	config.ProvisioningState = azureEnum(properties.ProvisioningState)

	if sku := properties.SKU; sku != nil {
		config.SKU = azureEnum(sku.Name)
		config.SKUFamily = azureEnum(sku.Family)
		config.SKUCapacity = azureInt32(sku.Capacity)
	}

	return config
}

// ListRedisEnterpriseClusters lists Microsoft.Cache/RedisEnterprise, which
// includes Azure Managed Redis. Child databases and their keys are not read.
func ListRedisEnterpriseClusters(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "redis enterprise clusters"); err != nil {
		return nil, err
	}

	client, err := armredisenterprise.NewClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list redis enterprise clusters: %w", err)
	}

	pager := client.NewListPager(nil)

	listed, err := listAzurePages(
		ctx,
		"redis enterprise clusters",
		pager.More,
		func(ctx context.Context) ([]*armredisenterprise.Cluster, error) {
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

	return mapAzureList(listed, mapRedisEnterpriseCluster)
}

func mapRedisEnterpriseCluster(cluster *armredisenterprise.Cluster) (AssetObservation, error) {
	if cluster == nil {
		return AssetObservation{}, fmt.Errorf("cannot map redis enterprise cluster: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(cluster.ID),
		cluster.Name,
		cluster.Location,
		cluster.Tags,
		"redis enterprise cluster",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: redisEnterpriseClusterConfiguration(cluster, identity.group),
		SchemaVersion: RedisEnterpriseClusterSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func redisEnterpriseClusterConfiguration(
	cluster *armredisenterprise.Cluster,
	group string,
) RedisEnterpriseClusterConfiguration {
	config := RedisEnterpriseClusterConfiguration{
		Kind:          azureEnum(cluster.Kind),
		ResourceGroup: group,
	}

	if sku := cluster.SKU; sku != nil {
		config.SKU = azureEnum(sku.Name)
		config.SKUCapacity = azureInt32(sku.Capacity)
	}

	if properties := cluster.Properties; properties != nil {
		config.RedisVersion = azureString(properties.RedisVersion)
		config.HostName = azureString(properties.HostName)
		config.HighAvailability = azureEnum(properties.HighAvailability)
		config.MinimumTLSVersion = azureEnum(properties.MinimumTLSVersion)
		config.PublicNetworkAccess = azureEnum(properties.PublicNetworkAccess)
		config.ProvisioningState = azureEnum(properties.ProvisioningState)
	}

	return config
}
