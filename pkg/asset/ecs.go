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

	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

// DescribeServices accepts at most 10 services.
const ecsDescribeServiceLimit = 10

func ListECSServices(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list ECS services: missing session")
	}

	regions, err := enabledRegions(ctx, session)
	if err != nil {
		return nil, err
	}

	listed, err := listByRegion(
		ctx,
		regions,
		func(ctx context.Context, region string) ([]types.Service, error) {
			services, err := listECSServicesInRegion(ctx, session, region)
			if err != nil {
				return nil, fmt.Errorf("cannot list ECS services in %s: %w", region, err)
			}

			return services, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if everyRegionDenied(len(regions), len(listed)) {
		return nil, fmt.Errorf("cannot list ECS services: access denied")
	}

	observed := make([]AssetObservation, 0)

	for _, page := range listed {
		for _, service := range page.items {
			item, err := mapECSService(page.region, service)
			if err != nil {
				return nil, err
			}

			observed = append(observed, item)
		}
	}

	return observed, nil
}

func listECSServicesInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.Service, error) {
	client := ecs.NewFromConfig(
		session.Config(),
		func(options *ecs.Options) {
			options.Region = region
		},
	)

	clusters, err := collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, token *string) ([]string, bool, *string, error) {
			out, err := client.ListClusters(
				ctx,
				&ecs.ListClustersInput{NextToken: token},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list ECS clusters: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.NextToken)

			return out.ClusterArns, truncated, next, nil
		},
	)
	if err != nil {
		return nil, err
	}

	services := make([]types.Service, 0)

	for _, cluster := range clusters {
		if cluster == "" {
			continue
		}

		arns, err := listECSServiceARNs(ctx, client, cluster)
		if err != nil {
			return nil, err
		}

		described, err := describeECSServices(ctx, client, cluster, arns)
		if err != nil {
			return nil, err
		}

		services = append(services, described...)
	}

	return services, nil
}

func listECSServiceARNs(
	ctx context.Context,
	client *ecs.Client,
	cluster string,
) ([]string, error) {
	return collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, token *string) ([]string, bool, *string, error) {
			out, err := client.ListServices(
				ctx,
				&ecs.ListServicesInput{
					Cluster:   new(cluster),
					NextToken: token,
				},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list ECS services: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.NextToken)

			return out.ServiceArns, truncated, next, nil
		},
	)
}

func describeECSServices(
	ctx context.Context,
	client *ecs.Client,
	cluster string,
	arns []string,
) ([]types.Service, error) {
	described := make([]types.Service, 0, len(arns))

	for start := 0; start < len(arns); start += ecsDescribeServiceLimit {
		end := min(start+ecsDescribeServiceLimit, len(arns))
		batch := arns[start:end]

		out, err := client.DescribeServices(
			ctx,
			&ecs.DescribeServicesInput{
				Cluster:  new(cluster),
				Services: batch,
				Include:  []types.ServiceField{types.ServiceFieldTags},
			},
		)
		if err != nil {
			return nil, fmt.Errorf("cannot describe ECS services: %w", err)
		}

		if out == nil || len(out.Failures) > 0 || len(out.Services) != len(batch) {
			return nil, fmt.Errorf("cannot describe ECS services: incomplete page")
		}

		described = append(described, out.Services...)
	}

	return described, nil
}

func mapECSService(region string, item types.Service) (AssetObservation, error) {
	if item.ServiceArn == nil || *item.ServiceArn == "" {
		return AssetObservation{}, fmt.Errorf("cannot map ECS service: missing ARN")
	}

	if item.ServiceName == nil || *item.ServiceName == "" {
		return AssetObservation{}, fmt.Errorf("cannot map ECS service: missing name")
	}

	return AssetObservation{
		ExternalID: *item.ServiceArn,
		Name:       *item.ServiceName,
		Region:     new(region),
		Configuration: ECSServiceConfiguration{
			Cluster:      ecsClusterName(stringOrEmpty(item.ClusterArn)),
			LaunchType:   string(item.LaunchType),
			DesiredCount: int(item.DesiredCount),
			RunningCount: int(item.RunningCount),
		},
		SchemaVersion: ECSServiceSchemaVersion,
		Tags: pointerTags(
			item.Tags,
			func(tag types.Tag) (*string, *string) {
				return tag.Key, tag.Value
			},
		),
	}, nil
}

func ecsClusterName(cluster string) string {
	const marker = "cluster/"

	index := strings.LastIndex(cluster, marker)
	if index < 0 {
		return cluster
	}

	name := cluster[index+len(marker):]
	if name == "" {
		return cluster
	}

	return name
}
