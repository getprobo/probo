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
	"strings"

	gcp "go.probo.inc/probo/pkg/cloud/gcp"
	"google.golang.org/api/container/v1"
	"google.golang.org/api/dns/v1"
	"google.golang.org/api/sqladmin/v1"
	"google.golang.org/api/storage/v1"
)

func ListStorageBuckets(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list storage buckets: missing session")
	}

	svc, err := storage.NewService(ctx, session.ServiceOptions()...)
	if err != nil {
		return nil, fmt.Errorf("cannot create storage client: %w", err)
	}

	var (
		pages  int
		listed []*storage.Bucket
	)

	err = svc.Buckets.List(session.AccountID()).Pages(ctx, func(page *storage.Buckets) error {
		if err := stopAtPageLimit(&pages); err != nil {
			return err
		}

		if page == nil {
			return nil
		}

		if len(page.Unreachable) > 0 {
			return fmt.Errorf("incomplete list")
		}

		listed = append(listed, page.Items...)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot list storage buckets: %w", err)
	}

	return mapComputeList(listed, mapStorageBucket)
}

func ListSQLInstances(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list sql instances: missing session")
	}

	svc, err := sqladmin.NewService(ctx, session.ServiceOptions()...)
	if err != nil {
		return nil, fmt.Errorf("cannot create sql client: %w", err)
	}

	var (
		pages  int
		listed []*sqladmin.DatabaseInstance
	)

	err = svc.Instances.List(session.AccountID()).Pages(
		ctx,
		func(page *sqladmin.InstancesListResponse) error {
			if err := stopAtPageLimit(&pages); err != nil {
				return err
			}

			if page == nil {
				return nil
			}

			listed = append(listed, page.Items...)

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list sql instances: %w", err)
	}

	return mapComputeList(listed, mapSQLInstance)
}

func ListContainerClusters(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list container clusters: missing session")
	}

	svc, err := container.NewService(ctx, session.ServiceOptions()...)
	if err != nil {
		return nil, fmt.Errorf("cannot create container client: %w", err)
	}

	parent := "projects/" + session.AccountID() + "/locations/-"

	page, err := svc.Projects.Locations.Clusters.List(parent).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("cannot list container clusters: %w", err)
	}

	if page != nil && len(page.MissingZones) > 0 {
		return nil, fmt.Errorf("cannot list container clusters: incomplete list")
	}

	var listed []*container.Cluster
	if page != nil {
		listed = page.Clusters
	}

	return mapComputeList(listed, mapContainerCluster)
}

// ListDNSManagedZones lists every managed zone in the project. The list
// response has no self link, so the external id is the project the call
// used plus the zone name.
func ListDNSManagedZones(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list dns managed zones: missing session")
	}

	svc, err := dns.NewService(ctx, session.ServiceOptions()...)
	if err != nil {
		return nil, fmt.Errorf("cannot create dns client: %w", err)
	}

	var (
		pages  int
		listed []*dns.ManagedZone
	)

	err = svc.ManagedZones.List(session.AccountID()).Pages(
		ctx,
		func(page *dns.ManagedZonesListResponse) error {
			if err := stopAtPageLimit(&pages); err != nil {
				return err
			}

			if page == nil {
				return nil
			}

			listed = append(listed, page.ManagedZones...)

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list dns managed zones: %w", err)
	}

	return mapComputeList(listed, func(item *dns.ManagedZone) (AssetObservation, error) {
		return mapDNSManagedZone(session.AccountID(), item)
	})
}

func mapStorageBucket(item *storage.Bucket) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map storage bucket: missing name")
	}

	path, err := storageBucketPath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Region:     bucketRegion(item),
		Configuration: StorageBucketConfiguration{
			Location:     item.Location,
			LocationType: item.LocationType,
			StorageClass: item.StorageClass,
		},
		SchemaVersion: StorageBucketSchemaVersion,
		Tags:          mapTags(item.Labels),
	}, nil
}

func mapSQLInstance(item *sqladmin.DatabaseInstance) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map sql instance: missing name")
	}

	path, err := serviceResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map sql instance: %w", err)
	}

	var (
		tier   string
		labels map[string]string
	)

	if item.Settings != nil {
		tier = item.Settings.Tier
		labels = item.Settings.UserLabels
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Region:     observedRegion(item.Region),
		Configuration: SQLInstanceConfiguration{
			DatabaseVersion: item.DatabaseVersion,
			State:           item.State,
			Tier:            tier,
			ConnectionName:  item.ConnectionName,
			PublicIP:        sqlPublicIP(item),
		},
		SchemaVersion: SQLInstanceSchemaVersion,
		Tags:          mapTags(labels),
	}, nil
}

func mapContainerCluster(item *container.Cluster) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map container cluster: missing name")
	}

	path, err := serviceResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map container cluster: %w", err)
	}

	privateEndpoint := false
	if item.PrivateClusterConfig != nil {
		privateEndpoint = item.PrivateClusterConfig.EnablePrivateEndpoint
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Region:     observedRegion(regionFromZone(item.Location)),
		Configuration: ContainerClusterConfiguration{
			Version:         item.CurrentMasterVersion,
			Status:          item.Status,
			Location:        item.Location,
			Network:         resourceShortName(item.Network),
			PrivateEndpoint: privateEndpoint,
		},
		SchemaVersion: ContainerClusterSchemaVersion,
		Tags:          mapTags(item.ResourceLabels),
	}, nil
}

func mapDNSManagedZone(project string, item *dns.ManagedZone) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map dns managed zone: missing name")
	}

	if project == "" {
		return AssetObservation{}, fmt.Errorf("cannot map dns managed zone: missing project")
	}

	return AssetObservation{
		ExternalID: "projects/" + project + "/managedZones/" + item.Name,
		Name:       item.Name,
		Configuration: DNSManagedZoneConfiguration{
			DNSName:    item.DnsName,
			Visibility: item.Visibility,
		},
		SchemaVersion: DNSManagedZoneSchemaVersion,
		Tags:          mapTags(item.Labels),
	}, nil
}

func bucketRegion(item *storage.Bucket) *string {
	if item.LocationType != "region" {
		return nil
	}

	return observedRegion(strings.ToLower(item.Location))
}

func sqlPublicIP(item *sqladmin.DatabaseInstance) string {
	for _, address := range item.IpAddresses {
		if address != nil && address.Type == "PRIMARY" {
			return address.IpAddress
		}
	}

	return ""
}
