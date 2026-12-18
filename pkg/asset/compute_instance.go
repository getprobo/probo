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

// ListComputeInstances lists every VM in the project. TERMINATED is a
// stopped VM. Deleted instances are absent from the list.
func ListComputeInstances(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list compute instances: missing session")
	}

	svc, err := computeService(ctx, session)
	if err != nil {
		return nil, err
	}

	var (
		pages  int
		listed []*compute.Instance
	)

	err = svc.Instances.AggregatedList(session.AccountID()).Pages(
		ctx,
		func(page *compute.InstanceAggregatedList) error {
			if err := stopAtPageLimit(&pages); err != nil {
				return err
			}

			if page == nil {
				return nil
			}

			for _, scope := range page.Items {
				listed = append(listed, scope.Instances...)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list compute instances: %w", err)
	}

	return mapComputeList(listed, mapComputeInstance)
}

func mapComputeInstance(item *compute.Instance) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map compute instance: missing name")
	}

	path, err := computeResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map compute instance: %w", err)
	}

	configuration := ComputeInstanceConfiguration{
		MachineType: resourceShortName(item.MachineType),
		Status:      item.Status,
		Zone:        resourceShortName(item.Zone),
	}

	if len(item.NetworkInterfaces) > 0 && item.NetworkInterfaces[0] != nil {
		nic := item.NetworkInterfaces[0]
		configuration.Network = resourceShortName(nic.Network)
		configuration.Subnetwork = resourceShortName(nic.Subnetwork)
		configuration.InternalIP = nic.NetworkIP

		if len(nic.AccessConfigs) > 0 && nic.AccessConfigs[0] != nil {
			configuration.PublicIP = nic.AccessConfigs[0].NatIP
		}
	}

	var region *string
	if name := regionFromZone(item.Zone); name != "" {
		region = new(name)
	}

	return AssetObservation{
		ExternalID:    path,
		Name:          item.Name,
		Region:        region,
		Configuration: configuration,
		SchemaVersion: ComputeInstanceSchemaVersion,
		Tags:          mapTags(item.Labels),
	}, nil
}
