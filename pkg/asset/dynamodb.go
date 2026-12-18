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

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

func ListDynamoDBTables(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list DynamoDB tables: missing session")
	}

	regions, err := enabledRegions(ctx, session)
	if err != nil {
		return nil, err
	}

	listed, err := listByRegion(
		ctx,
		regions,
		func(ctx context.Context, region string) ([]types.TableDescription, error) {
			tables, err := listDynamoDBTablesInRegion(ctx, session, region)
			if err != nil {
				return nil, fmt.Errorf("cannot list DynamoDB tables in %s: %w", region, err)
			}

			return tables, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if everyRegionDenied(len(regions), len(listed)) {
		return nil, fmt.Errorf("cannot list DynamoDB tables: access denied")
	}

	observed := make([]AssetObservation, 0)

	for _, page := range listed {
		for _, table := range page.items {
			item, err := mapDynamoDBTable(page.region, table)
			if err != nil {
				return nil, err
			}

			tags, err := dynamoDBTableTags(ctx, session, page.region, item.ExternalID)
			if err != nil {
				return nil, err
			}

			item.Tags = tags
			observed = append(observed, item)
		}
	}

	return observed, nil
}

func listDynamoDBTablesInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.TableDescription, error) {
	client := dynamodb.NewFromConfig(
		session.Config(),
		func(options *dynamodb.Options) {
			options.Region = region
		},
	)

	names, err := collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, marker *string) ([]string, bool, *string, error) {
			out, err := client.ListTables(
				ctx,
				&dynamodb.ListTablesInput{ExclusiveStartTableName: marker},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list DynamoDB tables: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.LastEvaluatedTableName)

			return out.TableNames, truncated, next, nil
		},
	)
	if err != nil {
		return nil, err
	}

	tables := make([]types.TableDescription, 0, len(names))

	for _, name := range names {
		if name == "" {
			continue
		}

		out, err := client.DescribeTable(
			ctx,
			&dynamodb.DescribeTableInput{TableName: new(name)},
		)
		if err != nil {
			return nil, fmt.Errorf("cannot describe DynamoDB table: %w", err)
		}

		if out == nil || out.Table == nil {
			return nil, fmt.Errorf("cannot describe DynamoDB table: missing table")
		}

		tables = append(tables, *out.Table)
	}

	return tables, nil
}

func mapDynamoDBTable(region string, item types.TableDescription) (AssetObservation, error) {
	if item.TableArn == nil || *item.TableArn == "" {
		return AssetObservation{}, fmt.Errorf("cannot map DynamoDB table: missing ARN")
	}

	if item.TableName == nil || *item.TableName == "" {
		return AssetObservation{}, fmt.Errorf("cannot map DynamoDB table: missing name")
	}

	return AssetObservation{
		ExternalID: *item.TableArn,
		Name:       *item.TableName,
		Region:     new(region),
		Configuration: DynamoDBTableConfiguration{
			Status:      string(item.TableStatus),
			BillingMode: dynamoBillingMode(item.BillingModeSummary),
			ItemCount:   int64OrZero(item.ItemCount),
		},
		SchemaVersion: DynamoDBTableSchemaVersion,
	}, nil
}

func dynamoDBTableTags(
	ctx context.Context,
	session *aws.Session,
	region string,
	tableARN string,
) ([]AssetTag, error) {
	client := dynamodb.NewFromConfig(
		session.Config(),
		func(options *dynamodb.Options) {
			options.Region = region
		},
	)

	var (
		token *string
		tags  []types.Tag
	)

	for range maxAssetListPages {
		out, err := client.ListTagsOfResource(
			ctx,
			&dynamodb.ListTagsOfResourceInput{
				ResourceArn: &tableARN,
				NextToken:   token,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("cannot list DynamoDB tags: %w", err)
		}

		if out == nil {
			return pointerTags(
				tags,
				func(tag types.Tag) (*string, *string) {
					return tag.Key, tag.Value
				},
			), nil
		}

		tags = append(tags, out.Tags...)

		if out.NextToken == nil || *out.NextToken == "" {
			return pointerTags(
				tags,
				func(tag types.Tag) (*string, *string) {
					return tag.Key, tag.Value
				},
			), nil
		}

		token = out.NextToken
	}

	return nil, errAssetPageLimit
}

// Tables that never left provisioned mode omit BillingModeSummary.
func dynamoBillingMode(summary *types.BillingModeSummary) string {
	if summary == nil || summary.BillingMode == "" {
		return string(types.BillingModeProvisioned)
	}

	return string(summary.BillingMode)
}

func int64OrZero(value *int64) int64 {
	if value == nil {
		return 0
	}

	return *value
}
