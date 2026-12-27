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
	"slices"
	"testing"

	elb "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
	elbtypes "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	route53types "github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const missingTagResource = "missing"

type stubLoadBalancerTags struct {
	calls [][]string
	fail  error
}

func (s *stubLoadBalancerTags) DescribeTags(
	_ context.Context,
	params *elb.DescribeTagsInput,
	_ ...func(*elb.Options),
) (*elb.DescribeTagsOutput, error) {
	arns := append([]string(nil), params.ResourceArns...)
	s.calls = append(s.calls, arns)

	if s.fail != nil {
		return nil, s.fail
	}

	if slices.Contains(arns, missingTagResource) {
		return nil, &elbtypes.LoadBalancerNotFoundException{Message: new("gone")}
	}

	descriptions := make([]elbtypes.TagDescription, 0, len(arns))

	for _, arn := range arns {
		key := "Name"
		value := arn
		descriptions = append(descriptions, elbtypes.TagDescription{
			ResourceArn: new(arn),
			Tags:        []elbtypes.Tag{{Key: new(key), Value: new(value)}},
		})
	}

	// Return tags out of request order so a mapping by index fails.
	slices.Reverse(descriptions)

	return &elb.DescribeTagsOutput{TagDescriptions: descriptions}, nil
}

type stubRoute53Tags struct {
	calls [][]string
	fail  error
}

func (s *stubRoute53Tags) ListTagsForResources(
	_ context.Context,
	params *route53.ListTagsForResourcesInput,
	_ ...func(*route53.Options),
) (*route53.ListTagsForResourcesOutput, error) {
	ids := append([]string(nil), params.ResourceIds...)
	s.calls = append(s.calls, ids)

	if s.fail != nil {
		return nil, s.fail
	}

	if slices.Contains(ids, missingTagResource) {
		return nil, &route53types.NoSuchHostedZone{Message: new("gone")}
	}

	sets := make([]route53types.ResourceTagSet, 0, len(ids))

	for _, id := range ids {
		key := "Name"
		value := id
		sets = append(sets, route53types.ResourceTagSet{
			ResourceId: new(id),
			Tags:       []route53types.Tag{{Key: new(key), Value: new(value)}},
		})
	}

	// Return tags out of request order so a mapping by index fails.
	slices.Reverse(sets)

	return &route53.ListTagsForResourcesOutput{ResourceTagSets: sets}, nil
}

func TestLoadBalancerTagsByARN_MissingARNInBatch(t *testing.T) {
	t.Parallel()

	client := &stubLoadBalancerTags{}
	tags, err := loadBalancerTagsByARN(
		context.Background(),
		client,
		[]string{"arn-a", missingTagResource, "arn-b"},
	)

	require.NoError(t, err)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "arn-a"}}, tags["arn-a"])
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "arn-b"}}, tags["arn-b"])
	assert.NotContains(t, tags, missingTagResource)
	assert.Greater(t, len(client.calls), 1)
}

func TestLoadBalancerTagsByARN_LoneMissingARN(t *testing.T) {
	t.Parallel()

	client := &stubLoadBalancerTags{}
	tags, err := loadBalancerTagsByARN(
		context.Background(),
		client,
		[]string{missingTagResource},
	)

	require.NoError(t, err)
	assert.Empty(t, tags)
	assert.Equal(t, [][]string{{missingTagResource}}, client.calls)
}

func TestLoadBalancerTagsByARN_OtherErrorFails(t *testing.T) {
	t.Parallel()

	client := &stubLoadBalancerTags{fail: errors.New("throttled")}
	tags, err := loadBalancerTagsByARN(
		context.Background(),
		client,
		[]string{"arn-a", "arn-b"},
	)

	require.Error(t, err)
	assert.ErrorContains(t, err, "cannot list load balancer tags")
	assert.Nil(t, tags)
	assert.Equal(t, [][]string{{"arn-a", "arn-b"}}, client.calls)
}

func TestRoute53HostedZoneTags_MissingZoneInBatch(t *testing.T) {
	t.Parallel()

	client := &stubRoute53Tags{}
	tags, err := route53HostedZoneTags(
		context.Background(),
		client,
		[]string{"Z1", missingTagResource, "Z2"},
	)

	require.NoError(t, err)
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "Z1"}}, tags["Z1"])
	assert.Equal(t, []AssetTag{{Key: "Name", Value: "Z2"}}, tags["Z2"])
	assert.NotContains(t, tags, missingTagResource)
	assert.Greater(t, len(client.calls), 1)
}

func TestRoute53HostedZoneTags_LoneMissingZone(t *testing.T) {
	t.Parallel()

	client := &stubRoute53Tags{}
	tags, err := route53HostedZoneTags(
		context.Background(),
		client,
		[]string{missingTagResource},
	)

	require.NoError(t, err)
	assert.Empty(t, tags)
	assert.Equal(t, [][]string{{missingTagResource}}, client.calls)
}

func TestRoute53HostedZoneTags_OtherErrorFails(t *testing.T) {
	t.Parallel()

	client := &stubRoute53Tags{fail: errors.New("throttled")}
	tags, err := route53HostedZoneTags(
		context.Background(),
		client,
		[]string{"Z1", "Z2"},
	)

	require.Error(t, err)
	assert.ErrorContains(t, err, "cannot list Route 53 tags")
	assert.Nil(t, tags)
	assert.Equal(t, [][]string{{"Z1", "Z2"}}, client.calls)
}
