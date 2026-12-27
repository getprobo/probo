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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gcp "go.probo.inc/probo/pkg/cloud/gcp"
	"google.golang.org/api/container/v1"
	"google.golang.org/api/dns/v1"
	"google.golang.org/api/sqladmin/v1"
	"google.golang.org/api/storage/v1"
)

func TestMapStorageBucket_StripsTheHost(t *testing.T) {
	t.Parallel()

	observed, err := mapStorageBucket(&storage.Bucket{
		Name:         "assets",
		Location:     "EUROPE-WEST1",
		LocationType: "region",
		StorageClass: "STANDARD",
		SelfLink:     "https://storage.s3nsapis.fr/storage/v1/b/assets",
		Labels:       map[string]string{"env": "prod"},
	})
	require.NoError(t, err)
	assert.Equal(t, "b/assets", observed.ExternalID)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "europe-west1", *observed.Region)
	assert.Equal(
		t,
		StorageBucketConfiguration{
			Location:     "EUROPE-WEST1",
			LocationType: "region",
			StorageClass: "STANDARD",
		},
		observed.Configuration,
	)
	assert.Equal(t, []AssetTag{{Key: "env", Value: "prod"}}, observed.Tags)
}

func TestMapStorageBucket_LeavesAMultiRegionUnset(t *testing.T) {
	t.Parallel()

	observed, err := mapStorageBucket(&storage.Bucket{
		Name:         "logs",
		Location:     "EU",
		LocationType: "multi-region",
		SelfLink:     "https://www.googleapis.com/storage/v1/b/logs",
	})
	require.NoError(t, err)
	assert.Nil(t, observed.Region)
}

func TestMapSQLInstance_UsesTheProjectPath(t *testing.T) {
	t.Parallel()

	observed, err := mapSQLInstance(&sqladmin.DatabaseInstance{
		Name:            "app",
		DatabaseVersion: "POSTGRES_16",
		State:           "RUNNABLE",
		Region:          "europe-west1",
		ConnectionName:  "my-proj:europe-west1:app",
		SelfLink:        "https://sqladmin.googleapis.com/sql/v1beta4/projects/my-proj/instances/app",
		Settings: &sqladmin.Settings{
			Tier:       "db-custom-1-3840",
			UserLabels: map[string]string{"env": "prod"},
		},
		IpAddresses: []*sqladmin.IpMapping{
			{Type: "PRIVATE", IpAddress: "10.0.0.2"},
			{Type: "PRIMARY", IpAddress: "34.1.2.3"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/instances/app", observed.ExternalID)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "europe-west1", *observed.Region)
	assert.Equal(
		t,
		SQLInstanceConfiguration{
			DatabaseVersion: "POSTGRES_16",
			State:           "RUNNABLE",
			Tier:            "db-custom-1-3840",
			ConnectionName:  "my-proj:europe-west1:app",
			PublicIP:        "34.1.2.3",
		},
		observed.Configuration,
	)
	assert.Equal(t, []AssetTag{{Key: "env", Value: "prod"}}, observed.Tags)
}

func TestMapContainerCluster_UsesTheZoneLocation(t *testing.T) {
	t.Parallel()

	observed, err := mapContainerCluster(&container.Cluster{
		Name:                 "prod",
		Location:             "europe-west1-b",
		CurrentMasterVersion: "1.31.1-gke.1",
		Status:               "RUNNING",
		Network:              "https://www.googleapis.com/compute/v1/projects/my-proj/global/networks/default",
		PrivateClusterConfig: &container.PrivateClusterConfig{EnablePrivateEndpoint: true},
		SelfLink:             "https://container.googleapis.com/v1/projects/my-proj/locations/europe-west1-b/clusters/prod",
		ResourceLabels:       map[string]string{"env": "prod"},
	})
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/locations/europe-west1-b/clusters/prod", observed.ExternalID)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "europe-west1", *observed.Region)
	assert.Equal(
		t,
		ContainerClusterConfiguration{
			Version:         "1.31.1-gke.1",
			Status:          "RUNNING",
			Location:        "europe-west1-b",
			Network:         "default",
			PrivateEndpoint: true,
		},
		observed.Configuration,
	)
	assert.Equal(t, []AssetTag{{Key: "env", Value: "prod"}}, observed.Tags)
}

func TestMapDNSManagedZone_UsesTheProject(t *testing.T) {
	t.Parallel()

	observed, err := mapDNSManagedZone("123456789012", &dns.ManagedZone{
		Name:       "corp",
		DnsName:    "corp.example.",
		Visibility: "private",
		Labels:     map[string]string{"env": "prod"},
	})
	require.NoError(t, err)
	assert.Equal(t, "projects/123456789012/managedZones/corp", observed.ExternalID)
	assert.Nil(t, observed.Region)
	assert.Equal(t, "corp", observed.Name)
	assert.Equal(
		t,
		DNSManagedZoneConfiguration{DNSName: "corp.example.", Visibility: "private"},
		observed.Configuration,
	)
	assert.Equal(t, []AssetTag{{Key: "env", Value: "prod"}}, observed.Tags)
}

func TestMapStorageBucket_RejectsAMissingSelfLink(t *testing.T) {
	t.Parallel()

	_, err := mapStorageBucket(&storage.Bucket{Name: "assets"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "missing self link")
}

func TestMapDNSManagedZone_RejectsAMissingProject(t *testing.T) {
	t.Parallel()

	_, err := mapDNSManagedZone("", &dns.ManagedZone{Name: "corp"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "missing project")
}

func TestListStorageBuckets_RejectsMissingSession(t *testing.T) {
	t.Parallel()

	listers := []struct {
		name string
		list func(context.Context, *gcp.Session) ([]AssetObservation, error)
	}{
		{name: "buckets", list: ListStorageBuckets},
		{name: "sql", list: ListSQLInstances},
		{name: "clusters", list: ListContainerClusters},
		{name: "dns", list: ListDNSManagedZones},
	}

	for _, lister := range listers {
		t.Run(lister.name, func(t *testing.T) {
			t.Parallel()

			_, err := lister.list(context.Background(), nil)
			require.Error(t, err)
			assert.ErrorContains(t, err, "missing session")
		})
	}
}
