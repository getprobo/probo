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

	gcp "go.probo.inc/probo/pkg/cloud/gcp"
	"google.golang.org/api/compute/v1"
)

func ListComputeDisks(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list compute disks: missing session")
	}

	svc, err := computeService(ctx, session)
	if err != nil {
		return nil, err
	}

	var (
		pages  int
		listed []*compute.Disk
	)

	err = svc.Disks.AggregatedList(session.AccountID()).Pages(
		ctx,
		func(page *compute.DiskAggregatedList) error {
			if err := stopAtPageLimit(&pages); err != nil {
				return err
			}

			if page == nil {
				return nil
			}

			for _, scope := range page.Items {
				listed = append(listed, scope.Disks...)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list compute disks: %w", err)
	}

	return mapComputeList(listed, mapComputeDisk)
}

func ListComputeAddresses(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list compute addresses: missing session")
	}

	svc, err := computeService(ctx, session)
	if err != nil {
		return nil, err
	}

	var (
		pages  int
		listed []*compute.Address
	)

	err = svc.Addresses.AggregatedList(session.AccountID()).Pages(
		ctx,
		func(page *compute.AddressAggregatedList) error {
			if err := stopAtPageLimit(&pages); err != nil {
				return err
			}

			if page == nil {
				return nil
			}

			for _, scope := range page.Items {
				listed = append(listed, scope.Addresses...)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list compute addresses: %w", err)
	}

	return mapComputeList(listed, mapComputeAddress)
}

func mapComputeDisk(item *compute.Disk) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map compute disk: missing name")
	}

	path, err := computeResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map compute disk: %w", err)
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Region:     observedRegion(diskRegion(item)),
		Configuration: ComputeDiskConfiguration{
			DiskType: resourceShortName(item.Type),
			SizeGb:   item.SizeGb,
			Status:   item.Status,
			Zone:     resourceShortName(item.Zone),
		},
		SchemaVersion: ComputeDiskSchemaVersion,
		Tags:          mapTags(item.Labels),
	}, nil
}

func mapComputeAddress(item *compute.Address) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map compute address: missing name")
	}

	path, err := computeResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map compute address: %w", err)
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Region:     observedRegion(resourceShortName(item.Region)),
		Configuration: ComputeAddressConfiguration{
			Address:     item.Address,
			AddressType: item.AddressType,
			Status:      item.Status,
		},
		SchemaVersion: ComputeAddressSchemaVersion,
		Tags:          mapTags(item.Labels),
	}, nil
}

func diskRegion(item *compute.Disk) string {
	if item.Zone != "" {
		return regionFromZone(item.Zone)
	}

	return resourceShortName(item.Region)
}
