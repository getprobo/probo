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

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/redis/armredis/v4"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/redisenterprise/armredisenterprise/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

func TestMapAzureRedisCache_UsesCacheMetadataOnly(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Cache/Redis/cache"
	cache := &armredis.ResourceInfo{
		ID:       &id,
		Name:     new("cache"),
		Location: new("westeurope"),
		Tags:     map[string]*string{"Environment": new("test")},
		Properties: &armredis.Properties{
			SKU: &armredis.SKU{
				Name:     new(armredis.SKUNamePremium),
				Family:   new(armredis.SKUFamilyP),
				Capacity: new(int32(2)),
			},
			RedisVersion:        new("6"),
			HostName:            new("cache.redis.cache.windows.net"),
			MinimumTLSVersion:   new(armredis.TLSVersionOne2),
			PublicNetworkAccess: new(armredis.PublicNetworkAccessDisabled),
			ProvisioningState:   new(armredis.ProvisioningStateSucceeded),
			AccessKeys:          &armredis.AccessKeys{PrimaryKey: new("omitted")},
			RedisConfiguration: &armredis.CommonPropertiesRedisConfiguration{
				RdbStorageConnectionString: new("omitted"),
			},
		},
	}

	observed, err := mapRedisCache(cache)
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "cache", observed.Name)
	assert.Equal(t, new("westeurope"), observed.Region)
	assert.Equal(t, []AssetTag{{Key: "Environment", Value: "test"}}, observed.Tags)
	assert.Equal(t, RedisCacheSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{
            "sku": "Premium",
            "sku_family": "P",
            "sku_capacity": 2,
            "redis_version": "6",
            "host_name": "cache.redis.cache.windows.net",
            "minimum_tls_version": "1.2",
            "public_network_access": "Disabled",
            "provisioning_state": "Succeeded",
            "resource_group": "app"
        }`,
		string(raw),
	)
}

func TestMapAzureRedisCache_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Cache/redis/cache"
	observed, err := mapRedisCache(&armredis.ResourceInfo{ID: &id})
	require.NoError(t, err)
	assert.Equal(t, "cache", observed.Name)
	assert.Nil(t, observed.Region)
	assert.Equal(t, RedisCacheConfiguration{ResourceGroup: "app"}, observed.Configuration)
}

func TestMapAzureRedisCache_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapRedisCache(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapRedisCache(&armredis.ResourceInfo{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListRedisCaches_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListRedisCaches(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list redis caches: missing subscription")

	_, err = ListRedisCaches(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list redis caches: missing subscription")
}

func TestMapAzureRedisEnterpriseCluster_MapsManagedRedis(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Cache/redisEnterprise/cache"
	cluster := &armredisenterprise.Cluster{
		ID:       &id,
		Name:     new("cache"),
		Location: new("westeurope"),
		Tags:     map[string]*string{"Environment": new("test")},
		Kind:     new(armredisenterprise.KindV2),
		SKU:      &armredisenterprise.SKU{Name: new(armredisenterprise.SKUNameBalancedB10)},
		Properties: &armredisenterprise.ClusterCreateProperties{
			RedisVersion:        new("7.4"),
			HostName:            new("cache.westeurope.redis.azure.net"),
			HighAvailability:    new(armredisenterprise.HighAvailabilityEnabled),
			MinimumTLSVersion:   new(armredisenterprise.TLSVersionOne2),
			PublicNetworkAccess: new(armredisenterprise.PublicNetworkAccessDisabled),
			ProvisioningState:   new(armredisenterprise.ProvisioningStateSucceeded),
		},
	}

	observed, err := mapRedisEnterpriseCluster(cluster)
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "cache", observed.Name)
	assert.Equal(t, new("westeurope"), observed.Region)
	assert.Equal(t, []AssetTag{{Key: "Environment", Value: "test"}}, observed.Tags)
	assert.Equal(t, RedisEnterpriseClusterSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{
            "kind": "v2",
            "sku": "Balanced_B10",
            "sku_capacity": 0,
            "redis_version": "7.4",
            "host_name": "cache.westeurope.redis.azure.net",
            "high_availability": "Enabled",
            "minimum_tls_version": "1.2",
            "public_network_access": "Disabled",
            "provisioning_state": "Succeeded",
            "resource_group": "app"
        }`,
		string(raw),
	)
}

func TestMapAzureRedisEnterpriseCluster_MapsEnterpriseWithoutProperties(t *testing.T) {
	t.Parallel()

	cluster := &armredisenterprise.Cluster{
		ID: new("/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Cache/redisEnterprise/legacy"),
		SKU: &armredisenterprise.SKU{
			Name:     new(armredisenterprise.SKUNameEnterpriseE10),
			Capacity: new(int32(2)),
		},
	}

	observed, err := mapRedisEnterpriseCluster(cluster)
	require.NoError(t, err)
	assert.Equal(t, "legacy", observed.Name)
	assert.Nil(t, observed.Region)
	assert.Equal(
		t,
		RedisEnterpriseClusterConfiguration{
			SKU:           "Enterprise_E10",
			SKUCapacity:   2,
			ResourceGroup: "app",
		},
		observed.Configuration,
	)
}

func TestMapAzureRedisEnterpriseCluster_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapRedisEnterpriseCluster(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapRedisEnterpriseCluster(&armredisenterprise.Cluster{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListRedisEnterpriseClusters_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListRedisEnterpriseClusters(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list redis enterprise clusters: missing subscription")

	_, err = ListRedisEnterpriseClusters(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list redis enterprise clusters: missing subscription")
}
