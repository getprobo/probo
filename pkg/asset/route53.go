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
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	"github.com/aws/aws-sdk-go-v2/service/route53/types"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

const hostedZoneIDPrefix = "/hostedzone/"

func ListRoute53HostedZones(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list Route 53 hosted zones: missing session")
	}

	client := route53.NewFromConfig(session.Config())

	zones, err := collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, marker *string) ([]types.HostedZone, bool, *string, error) {
			out, err := client.ListHostedZones(ctx, &route53.ListHostedZonesInput{Marker: marker})
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list Route 53 hosted zones: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			return out.HostedZones, out.IsTruncated, out.NextMarker, nil
		},
	)
	if err != nil {
		return nil, err
	}

	observed := make([]AssetObservation, 0, len(zones))
	zoneIDs := make([]string, 0, len(zones))

	for _, zone := range zones {
		item, err := mapRoute53HostedZone(session, zone)
		if err != nil {
			return nil, err
		}

		observed = append(observed, item)
		zoneIDs = append(zoneIDs, hostedZoneID(stringOrEmpty(zone.Id)))
	}

	tagsByID, err := route53HostedZoneTags(ctx, client, zoneIDs)
	if err != nil {
		return nil, err
	}

	for i := range observed {
		observed[i].Tags = tagsByID[zoneIDs[i]]
	}

	return observed, nil
}

func mapRoute53HostedZone(session *aws.Session, item types.HostedZone) (AssetObservation, error) {
	id := hostedZoneID(stringOrEmpty(item.Id))
	if id == "" {
		return AssetObservation{}, fmt.Errorf("cannot map Route 53 hosted zone: missing id")
	}

	name := stringOrEmpty(item.Name)
	if name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map Route 53 hosted zone: missing name")
	}

	private := false
	if item.Config != nil {
		private = item.Config.PrivateZone
	}

	return AssetObservation{
		ExternalID: route53HostedZoneARN(session, id),
		Name:       name,
		Configuration: Route53HostedZoneConfiguration{
			Name:        name,
			Private:     private,
			RecordCount: int64OrZero(item.ResourceRecordSetCount),
		},
		SchemaVersion: Route53HostedZoneSchemaVersion,
	}, nil
}

type route53TagClient interface {
	ListTagsForResources(
		ctx context.Context,
		params *route53.ListTagsForResourcesInput,
		optFns ...func(*route53.Options),
	) (*route53.ListTagsForResourcesOutput, error)
}

func route53HostedZoneTags(
	ctx context.Context,
	client route53TagClient,
	zoneIDs []string,
) (map[string][]AssetTag, error) {
	tagsByID := make(map[string][]AssetTag, len(zoneIDs))

	const batchSize = 10

	for start := 0; start < len(zoneIDs); start += batchSize {
		end := min(start+batchSize, len(zoneIDs))
		ids := make([]string, 0, end-start)

		for _, id := range zoneIDs[start:end] {
			if id == "" {
				continue
			}

			ids = append(ids, id)
		}

		if len(ids) == 0 {
			continue
		}

		// A hosted zone deleted after it was listed makes the tag call fail
		// the whole batch. Split until that zone is alone, then leave it untagged.
		byID, err := splitMissingTagBatch(
			ctx,
			ids,
			func(ctx context.Context, batch []string) (map[string][]AssetTag, error) {
				out, err := client.ListTagsForResources(
					ctx,
					&route53.ListTagsForResourcesInput{
						ResourceType: types.TagResourceTypeHostedzone,
						ResourceIds:  batch,
					},
				)
				if err != nil {
					return nil, err
				}

				tags := make(map[string][]AssetTag, len(batch))
				if out == nil {
					return tags, nil
				}

				for _, set := range out.ResourceTagSets {
					if set.ResourceId == nil || *set.ResourceId == "" {
						continue
					}

					tags[*set.ResourceId] = pointerTags(
						set.Tags,
						func(tag types.Tag) (*string, *string) {
							return tag.Key, tag.Value
						},
					)
				}

				return tags, nil
			},
			func(err error) bool {
				_, missing := errors.AsType[*types.NoSuchHostedZone](err)

				return missing
			},
		)
		if err != nil {
			return nil, fmt.Errorf("cannot list Route 53 tags: %w", err)
		}

		maps.Copy(tagsByID, byID)
	}

	return tagsByID, nil
}

func hostedZoneID(raw string) string {
	return strings.TrimPrefix(raw, hostedZoneIDPrefix)
}

func route53HostedZoneARN(session *aws.Session, id string) string {
	return arn.ARN{
		Partition: session.Partition(),
		Service:   "route53",
		Resource:  "hostedzone/" + id,
	}.String()
}
