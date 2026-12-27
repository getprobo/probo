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

	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

func ListRDSDBParameterGroups(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list RDS parameter groups: missing session")
	}

	regions, err := enabledRegions(ctx, session)
	if err != nil {
		return nil, err
	}

	listed, err := listByRegion(
		ctx,
		regions,
		func(ctx context.Context, region string) ([]types.DBParameterGroup, error) {
			groups, err := listRDSDBParameterGroupsInRegion(ctx, session, region)
			if err != nil {
				return nil, fmt.Errorf("cannot list RDS parameter groups in %s: %w", region, err)
			}

			return groups, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if everyRegionDenied(len(regions), len(listed)) {
		return nil, fmt.Errorf("cannot list RDS parameter groups: access denied")
	}

	observed := make([]AssetObservation, 0)

	for _, page := range listed {
		for _, group := range page.items {
			item, err := mapRDSDBParameterGroup(page.region, group)
			if err != nil {
				return nil, err
			}

			tags, err := rdsResourceTags(ctx, session, page.region, item.ExternalID)
			if err != nil {
				return nil, err
			}

			item.Tags = tags
			observed = append(observed, item)
		}
	}

	return observed, nil
}

func listRDSDBParameterGroupsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.DBParameterGroup, error) {
	client := rds.NewFromConfig(session.Config(), func(options *rds.Options) {
		options.Region = region
	})

	return collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, marker *string) ([]types.DBParameterGroup, bool, *string, error) {
			out, err := client.DescribeDBParameterGroups(
				ctx,
				&rds.DescribeDBParameterGroupsInput{Marker: marker},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list RDS parameter groups: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.Marker)

			return out.DBParameterGroups, truncated, next, nil
		},
	)
}

func mapRDSDBParameterGroup(region string, item types.DBParameterGroup) (AssetObservation, error) {
	if item.DBParameterGroupArn == nil || *item.DBParameterGroupArn == "" {
		return AssetObservation{}, fmt.Errorf("cannot map RDS parameter group: missing ARN")
	}

	if item.DBParameterGroupName == nil || *item.DBParameterGroupName == "" {
		return AssetObservation{}, fmt.Errorf("cannot map RDS parameter group: missing name")
	}

	return AssetObservation{
		ExternalID: *item.DBParameterGroupArn,
		Name:       *item.DBParameterGroupName,
		Region:     new(region),
		Configuration: RDSDBParameterGroupConfiguration{
			Family:      stringOrEmpty(item.DBParameterGroupFamily),
			Description: stringOrEmpty(item.Description),
		},
		SchemaVersion: RDSDBParameterGroupSchemaVersion,
	}, nil
}
