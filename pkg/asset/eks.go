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

	"github.com/aws/aws-sdk-go-v2/service/eks"
	"github.com/aws/aws-sdk-go-v2/service/eks/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

func ListEKSClusters(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list EKS clusters: missing session")
	}

	regions, err := enabledRegions(ctx, session)
	if err != nil {
		return nil, err
	}

	listed, err := listByRegion(
		ctx,
		regions,
		func(ctx context.Context, region string) ([]types.Cluster, error) {
			clusters, err := listEKSClustersInRegion(ctx, session, region)
			if err != nil {
				return nil, fmt.Errorf("cannot list EKS clusters in %s: %w", region, err)
			}

			return clusters, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if everyRegionDenied(len(regions), len(listed)) {
		return nil, fmt.Errorf("cannot list EKS clusters: access denied")
	}

	observed := make([]AssetObservation, 0)

	for _, page := range listed {
		for _, cluster := range page.items {
			item, err := mapEKSCluster(page.region, cluster)
			if err != nil {
				return nil, err
			}

			observed = append(observed, item)
		}
	}

	return observed, nil
}

func listEKSClustersInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.Cluster, error) {
	client := eks.NewFromConfig(
		session.Config(),
		func(options *eks.Options) {
			options.Region = region
		},
	)

	names, err := collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, token *string) ([]string, bool, *string, error) {
			out, err := client.ListClusters(
				ctx,
				&eks.ListClustersInput{NextToken: token},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list EKS clusters: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.NextToken)

			return out.Clusters, truncated, next, nil
		},
	)
	if err != nil {
		return nil, err
	}

	clusters := make([]types.Cluster, 0, len(names))

	for _, name := range names {
		if name == "" {
			continue
		}

		out, err := client.DescribeCluster(
			ctx,
			&eks.DescribeClusterInput{Name: new(name)},
		)
		if err != nil {
			return nil, fmt.Errorf("cannot describe EKS cluster: %w", err)
		}

		if out == nil || out.Cluster == nil {
			return nil, fmt.Errorf("cannot describe EKS cluster: missing cluster")
		}

		clusters = append(clusters, *out.Cluster)
	}

	return clusters, nil
}

func mapEKSCluster(region string, item types.Cluster) (AssetObservation, error) {
	if item.Arn == nil || *item.Arn == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EKS cluster: missing ARN")
	}

	if item.Name == nil || *item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map EKS cluster: missing name")
	}

	publicAccess := false
	if item.ResourcesVpcConfig != nil {
		publicAccess = item.ResourcesVpcConfig.EndpointPublicAccess
	}

	return AssetObservation{
		ExternalID: *item.Arn,
		Name:       *item.Name,
		Region:     new(region),
		Configuration: EKSClusterConfiguration{
			Version:              stringOrEmpty(item.Version),
			Status:               string(item.Status),
			EndpointPublicAccess: publicAccess,
		},
		SchemaVersion: EKSClusterSchemaVersion,
		Tags:          mapTags(item.Tags),
	}, nil
}
