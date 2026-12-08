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

	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

func ListLambdaFunctions(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list Lambda functions: missing session")
	}

	regions, err := enabledRegions(ctx, session)
	if err != nil {
		return nil, err
	}

	listed, err := listByRegion(
		ctx,
		regions,
		func(ctx context.Context, region string) ([]types.FunctionConfiguration, error) {
			functions, err := listLambdaFunctionsInRegion(ctx, session, region)
			if err != nil {
				return nil, fmt.Errorf("cannot list Lambda functions in %s: %w", region, err)
			}

			return functions, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if everyRegionDenied(len(regions), len(listed)) {
		return nil, fmt.Errorf("cannot list Lambda functions: access denied")
	}

	observed := make([]AssetObservation, 0)

	for _, page := range listed {
		for _, function := range page.items {
			item, err := mapLambdaFunction(page.region, function)
			if err != nil {
				return nil, err
			}

			observed = append(observed, item)
		}
	}

	return observed, nil
}

func listLambdaFunctionsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.FunctionConfiguration, error) {
	client := lambda.NewFromConfig(
		session.Config(),
		func(options *lambda.Options) {
			options.Region = region
		},
	)

	return collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, marker *string) ([]types.FunctionConfiguration, bool, *string, error) {
			out, err := client.ListFunctions(
				ctx,
				&lambda.ListFunctionsInput{Marker: marker},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list Lambda functions: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.NextMarker)

			return out.Functions, truncated, next, nil
		},
	)
}

func mapLambdaFunction(region string, item types.FunctionConfiguration) (AssetObservation, error) {
	if item.FunctionArn == nil || *item.FunctionArn == "" {
		return AssetObservation{}, fmt.Errorf("cannot map Lambda function: missing ARN")
	}

	if item.FunctionName == nil || *item.FunctionName == "" {
		return AssetObservation{}, fmt.Errorf("cannot map Lambda function: missing name")
	}

	return AssetObservation{
		ExternalID: *item.FunctionArn,
		Name:       *item.FunctionName,
		Region:     new(region),
		Configuration: LambdaFunctionConfiguration{
			Runtime:      string(item.Runtime),
			Memory:       int32OrZero(item.MemorySize),
			Timeout:      int32OrZero(item.Timeout),
			LastModified: stringOrEmpty(item.LastModified),
		},
		SchemaVersion: LambdaFunctionSchemaVersion,
	}, nil
}

func int32OrZero(value *int32) int {
	if value == nil {
		return 0
	}

	return int(*value)
}
