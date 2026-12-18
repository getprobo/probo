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

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

type azureIdentity struct {
	id     string
	name   string
	region *string
	group  string
	tags   []AssetTag
}

func requireAzureSubscription(session *azure.Session, label string) error {
	if session == nil || session.AccountID() == "" {
		return fmt.Errorf("cannot list %s: missing subscription", label)
	}

	return nil
}

// listAzurePages walks one subscription-wide pager. The cap returns no items,
// so a caller that hits it writes nothing for that kind.
func listAzurePages[T any](
	ctx context.Context,
	label string,
	more func() bool,
	next func(context.Context) ([]T, error),
) ([]T, error) {
	var all []T

	for page := 0; more(); page++ {
		if page >= maxAssetListPages {
			return nil, errAssetPageLimit
		}

		items, err := next(ctx)
		if err != nil {
			return nil, azureListError(label, err)
		}

		all = append(all, items...)
	}

	return all, nil
}

// azureListError keeps an ARM failure's status and code. A ResponseError's
// Error method includes the body, and that body can name the subscription.
func azureListError(label string, err error) error {
	apiErr, ok := errors.AsType[*azcore.ResponseError](err)
	if !ok {
		return fmt.Errorf("cannot list %s: %w", label, err)
	}

	return fmt.Errorf(
		"cannot list %s: status %d %s",
		label,
		apiErr.StatusCode,
		apiErr.ErrorCode,
	)
}

func mapAzureList[T any](
	items []*T,
	mapOne func(*T) (AssetObservation, error),
) ([]AssetObservation, error) {
	observations := make([]AssetObservation, 0, len(items))

	for _, item := range items {
		if item == nil {
			continue
		}

		observed, err := mapOne(item)
		if err != nil {
			return nil, err
		}

		observations = append(observations, observed)
	}

	return observations, nil
}

func azureIdentityFrom(
	id string,
	name *string,
	location *string,
	tags map[string]*string,
	label string,
) (azureIdentity, error) {
	if id == "" {
		return azureIdentity{}, fmt.Errorf("cannot map %s: missing resource id", label)
	}

	parsed, err := arm.ParseResourceID(id)
	if err != nil {
		return azureIdentity{}, fmt.Errorf("cannot map %s: %w", label, err)
	}

	assetName := parsed.Name
	if name != nil && *name != "" {
		assetName = *name
	}

	if assetName == "" {
		assetName = id
	}

	return azureIdentity{
		id:     id,
		name:   assetName,
		region: copyAzureLocation(location),
		group:  parsed.ResourceGroupName,
		tags:   azureTags(tags),
	}, nil
}

func copyAzureLocation(location *string) *string {
	if location == nil || *location == "" {
		return nil
	}

	copied := *location

	return &copied
}

func azureString(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func azureInt32(value *int32) int64 {
	if value == nil {
		return 0
	}

	return int64(*value)
}

func azureInt64(value *int64) int64 {
	if value == nil {
		return 0
	}

	return *value
}

func azureEnum[T ~string](value *T) string {
	if value == nil {
		return ""
	}

	return string(*value)
}

func azureStrings(values []*string) []string {
	copied := make([]string, 0, len(values))
	for _, value := range values {
		if value == nil {
			continue
		}

		copied = append(copied, *value)
	}

	return copied
}

func azureTags(tags map[string]*string) []AssetTag {
	if len(tags) == 0 {
		return nil
	}

	values := make(map[string]string, len(tags))
	for key, value := range tags {
		values[key] = azureString(value)
	}

	return mapTags(values)
}
