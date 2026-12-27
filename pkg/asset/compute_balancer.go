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

func ListComputeForwardingRules(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list compute forwarding rules: missing session")
	}

	svc, err := computeService(ctx, session)
	if err != nil {
		return nil, err
	}

	var (
		pages  int
		listed []*compute.ForwardingRule
	)

	err = svc.ForwardingRules.AggregatedList(session.AccountID()).Pages(
		ctx,
		func(page *compute.ForwardingRuleAggregatedList) error {
			if err := stopAtPageLimit(&pages); err != nil {
				return err
			}

			if page == nil {
				return nil
			}

			for _, scope := range page.Items {
				listed = append(listed, scope.ForwardingRules...)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list compute forwarding rules: %w", err)
	}

	return mapComputeList(listed, mapComputeForwardingRule)
}

func ListComputeBackendServices(ctx context.Context, session *gcp.Session) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list compute backend services: missing session")
	}

	svc, err := computeService(ctx, session)
	if err != nil {
		return nil, err
	}

	var (
		pages  int
		listed []*compute.BackendService
	)

	err = svc.BackendServices.AggregatedList(session.AccountID()).Pages(
		ctx,
		func(page *compute.BackendServiceAggregatedList) error {
			if err := stopAtPageLimit(&pages); err != nil {
				return err
			}

			if page == nil {
				return nil
			}

			for _, scope := range page.Items {
				listed = append(listed, scope.BackendServices...)
			}

			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list compute backend services: %w", err)
	}

	return mapComputeList(listed, mapComputeBackendService)
}

func mapComputeForwardingRule(item *compute.ForwardingRule) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map compute forwarding rule: missing name")
	}

	path, err := computeResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map compute forwarding rule: %w", err)
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Region:     observedRegion(resourceShortName(item.Region)),
		Configuration: ComputeForwardingRuleConfiguration{
			IPAddress:           item.IPAddress,
			IPProtocol:          item.IPProtocol,
			PortRange:           item.PortRange,
			LoadBalancingScheme: item.LoadBalancingScheme,
			BackendService:      resourceShortName(item.BackendService),
			Target:              resourceShortName(item.Target),
		},
		SchemaVersion: ComputeForwardingRuleSchemaVersion,
		Tags:          mapTags(item.Labels),
	}, nil
}

func mapComputeBackendService(item *compute.BackendService) (AssetObservation, error) {
	if item == nil || item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map compute backend service: missing name")
	}

	path, err := computeResourcePath(item.SelfLink)
	if err != nil {
		return AssetObservation{}, fmt.Errorf("cannot map compute backend service: %w", err)
	}

	return AssetObservation{
		ExternalID: path,
		Name:       item.Name,
		Region:     observedRegion(resourceShortName(item.Region)),
		Configuration: ComputeBackendServiceConfiguration{
			Protocol:            item.Protocol,
			LoadBalancingScheme: item.LoadBalancingScheme,
		},
		SchemaVersion: ComputeBackendServiceSchemaVersion,
	}, nil
}
