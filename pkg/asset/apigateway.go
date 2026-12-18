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

	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/apigateway"
	"github.com/aws/aws-sdk-go-v2/service/apigateway/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

const (
	apiGatewayRESTProtocol = "REST"
)

func ListAPIGatewayRestAPIs(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list API Gateway REST APIs: missing session")
	}

	regions, err := enabledRegions(ctx, session)
	if err != nil {
		return nil, err
	}

	listed, err := listByRegion(
		ctx,
		regions,
		func(ctx context.Context, region string) ([]types.RestApi, error) {
			apis, err := listAPIGatewayRestAPIsInRegion(ctx, session, region)
			if err != nil {
				return nil, fmt.Errorf("cannot list API Gateway REST APIs in %s: %w", region, err)
			}

			return apis, nil
		},
	)
	if err != nil {
		return nil, err
	}

	if everyRegionDenied(len(regions), len(listed)) {
		return nil, fmt.Errorf("cannot list API Gateway REST APIs: access denied")
	}

	observed := make([]AssetObservation, 0)

	for _, page := range listed {
		for _, api := range page.items {
			item, err := mapAPIGatewayRestAPI(session, page.region, api)
			if err != nil {
				return nil, err
			}

			observed = append(observed, item)
		}
	}

	return observed, nil
}

func listAPIGatewayRestAPIsInRegion(
	ctx context.Context,
	session *aws.Session,
	region string,
) ([]types.RestApi, error) {
	client := apigateway.NewFromConfig(
		session.Config(),
		func(options *apigateway.Options) {
			options.Region = region
		},
	)

	return collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, marker *string) ([]types.RestApi, bool, *string, error) {
			out, err := client.GetRestApis(
				ctx,
				&apigateway.GetRestApisInput{Position: marker},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list API Gateway REST APIs: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.Position)

			return out.Items, truncated, next, nil
		},
	)
}

func mapAPIGatewayRestAPI(
	session *aws.Session,
	region string,
	item types.RestApi,
) (AssetObservation, error) {
	if item.Id == nil || *item.Id == "" {
		return AssetObservation{}, fmt.Errorf("cannot map API Gateway REST API: missing id")
	}

	if item.Name == nil || *item.Name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map API Gateway REST API: missing name")
	}

	return AssetObservation{
		ExternalID: arn.ARN{
			Partition: session.Partition(),
			Service:   "apigateway",
			Region:    region,
			Resource:  "/restapis/" + *item.Id,
		}.String(),
		Name:   *item.Name,
		Region: new(region),
		Configuration: APIGatewayRestAPIConfiguration{
			Name:         *item.Name,
			Protocol:     apiGatewayRESTProtocol,
			EndpointType: apiGatewayEndpointType(item.EndpointConfiguration),
		},
		SchemaVersion: APIGatewayRestAPISchemaVersion,
		Tags:          mapTags(item.Tags),
	}, nil
}

func apiGatewayEndpointType(configuration *types.EndpointConfiguration) string {
	if configuration == nil {
		return ""
	}

	parts := make([]string, 0, len(configuration.Types))
	for _, item := range configuration.Types {
		if item == "" {
			continue
		}

		parts = append(parts, string(item))
	}

	return strings.Join(parts, ",")
}
