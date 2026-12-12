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

package itam

import (
	"context"
	"fmt"

	elb "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

func ListLoadBalancers(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list load balancers: missing session")
	}

	regions, err := enabledRegions(ctx, session)
	if err != nil {
		return nil, err
	}

	listed, err := listByRegion(
		ctx,
		regions,
		func(ctx context.Context, region string) ([]types.LoadBalancer, error) {
			balancers, err := listLoadBalancersInRegion(ctx, session, region)
			if err != nil {
				return nil, fmt.Errorf("cannot list load balancers in %s: %w", region, err)
			}

			return balancers, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if everyRegionDenied(len(regions), len(listed)) {
		return nil, fmt.Errorf("cannot list load balancers: access denied")
	}

	observed := make([]AssetObservation, 0)

	for _, page := range listed {
		for _, balancer := range page.items {
			item, err := mapLoadBalancer(page.region, balancer)
			if err != nil {
				return nil, err
			}

			observed = append(observed, item)
		}
	}

	return observed, nil
}

func listLoadBalancersInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.LoadBalancer, error) {
	client := elb.NewFromConfig(
		session.Config(),
		func(options *elb.Options) {
			options.Region = region
		},
	)

	balancers, err := collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, marker *string) ([]types.LoadBalancer, bool, *string, error) {
			out, err := client.DescribeLoadBalancers(
				ctx,
				&elb.DescribeLoadBalancersInput{Marker: marker},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list load balancers: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.NextMarker)

			return out.LoadBalancers, truncated, next, nil
		},
	)
	if err != nil {
		return nil, err
	}

	kept := make([]types.LoadBalancer, 0, len(balancers))
	for _, balancer := range balancers {
		if !applicationOrNetworkLoadBalancer(balancer.Type) {
			continue
		}

		kept = append(kept, balancer)
	}

	return kept, nil
}

func applicationOrNetworkLoadBalancer(kind types.LoadBalancerTypeEnum) bool {
	switch kind {
	case types.LoadBalancerTypeEnumApplication, types.LoadBalancerTypeEnumNetwork:
		return true
	default:
		return false
	}
}

func mapLoadBalancer(region string, item types.LoadBalancer) (AssetObservation, error) {
	if item.LoadBalancerArn == nil || *item.LoadBalancerArn == "" {
		return AssetObservation{}, fmt.Errorf("cannot map load balancer: missing ARN")
	}

	if item.LoadBalancerName == nil || *item.LoadBalancerName == "" {
		return AssetObservation{}, fmt.Errorf("cannot map load balancer: missing name")
	}

	state := ""
	if item.State != nil {
		state = string(item.State.Code)
	}

	return AssetObservation{
		ExternalID: *item.LoadBalancerArn,
		Name:       *item.LoadBalancerName,
		Region:     new(region),
		Configuration: LoadBalancerConfiguration{
			Type:    string(item.Type),
			Scheme:  string(item.Scheme),
			DNSName: stringOrEmpty(item.DNSName),
			State:   state,
		},
		SchemaVersion: LoadBalancerSchemaVersion,
	}, nil
}
