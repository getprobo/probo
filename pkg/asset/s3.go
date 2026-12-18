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
	"time"

	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	aws "go.probo.inc/probo/pkg/cloud/aws"
)

// ListBuckets omits BucketRegion unless the request sets a parameter.
const s3ListPageSize int32 = 1000

func ListS3Buckets(
	ctx context.Context,
	session *aws.Session,
) ([]AssetObservation, error) {
	if session == nil {
		return nil, fmt.Errorf("cannot list S3 buckets: missing session")
	}

	client := s3.NewFromConfig(session.Config())

	buckets, err := collectPages(
		ctx,
		maxAssetListPages,
		func(ctx context.Context, marker *string) ([]types.Bucket, bool, *string, error) {
			pageSize := s3ListPageSize

			out, err := client.ListBuckets(
				ctx,
				&s3.ListBucketsInput{
					ContinuationToken: marker,
					MaxBuckets:        &pageSize,
				},
			)
			if err != nil {
				return nil, false, nil, fmt.Errorf("cannot list S3 buckets: %w", err)
			}

			if out == nil {
				return nil, false, nil, nil
			}

			truncated, next := pageToken(out.ContinuationToken)

			return out.Buckets, truncated, next, nil
		},
	)
	if err != nil {
		return nil, err
	}

	observed := make([]AssetObservation, 0, len(buckets))

	for _, bucket := range buckets {
		item, err := mapS3Bucket(session, bucket)
		if err != nil {
			return nil, err
		}

		tags, err := s3BucketTags(ctx, session, item.Name, stringOrEmpty(bucket.BucketRegion))
		if err != nil {
			return nil, err
		}

		item.Tags = tags
		observed = append(observed, item)
	}

	return observed, nil
}

func mapS3Bucket(session *aws.Session, item types.Bucket) (AssetObservation, error) {
	name := stringOrEmpty(item.Name)
	if name == "" {
		return AssetObservation{}, fmt.Errorf("cannot map S3 bucket: missing name")
	}

	region := stringOrEmpty(item.BucketRegion)

	return AssetObservation{
		ExternalID: arn.ARN{
			Partition: session.Partition(),
			Service:   "s3",
			Resource:  name,
		}.String(),
		Name:   name,
		Region: observedRegion(region),
		Configuration: S3BucketConfiguration{
			Name:         name,
			Region:       region,
			CreationDate: formatTimeUTC(item.CreationDate),
		},
		SchemaVersion: S3BucketSchemaVersion,
	}, nil
}

func s3BucketTags(
	ctx context.Context,
	session *aws.Session,
	name string,
	region string,
) ([]AssetTag, error) {
	client := s3.NewFromConfig(
		session.Config(),
		func(options *s3.Options) {
			if region != "" {
				options.Region = region
			}
		},
	)

	out, err := client.GetBucketTagging(ctx, &s3.GetBucketTaggingInput{Bucket: &name})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && apiErr.ErrorCode() == "NoSuchTagSet" {
			return nil, nil
		}

		return nil, fmt.Errorf("cannot list S3 bucket tags: %w", err)
	}

	if out == nil {
		return nil, nil
	}

	return pointerTags(
		out.TagSet,
		func(tag types.Tag) (*string, *string) {
			return tag.Key, tag.Value
		},
	), nil
}

func observedRegion(region string) *string {
	if region == "" {
		return nil
	}

	return new(region)
}

func formatTimeUTC(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}

	return value.UTC().Format(time.RFC3339Nano)
}
