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
	"strings"

	gcp "go.probo.inc/probo/pkg/cloud/gcp"
	"google.golang.org/api/compute/v1"
)

func computeService(ctx context.Context, session *gcp.Session) (*compute.Service, error) {
	svc, err := compute.NewService(ctx, session.ServiceOptions()...)
	if err != nil {
		return nil, fmt.Errorf("cannot create compute client: %w", err)
	}

	return svc, nil
}

func stopAtPageLimit(pages *int) error {
	*pages++
	if *pages > maxAssetListPages {
		return errAssetPageLimit
	}

	return nil
}

func computeResourcePath(selfLink string) (string, error) {
	_, path, ok := strings.Cut(selfLink, "/compute/v1/")
	if i := strings.Index(path, "?"); i >= 0 {
		path = path[:i]
	}

	if !ok || !strings.HasPrefix(path, "projects/") {
		return "", fmt.Errorf("cannot map compute resource: missing self link")
	}

	return path, nil
}

func serviceResourcePath(selfLink string) (string, error) {
	path := selfLink
	if i := strings.Index(path, "?"); i >= 0 {
		path = path[:i]
	}

	path = strings.TrimSpace(path)
	if i := strings.Index(path, "/projects/"); i >= 0 {
		return path[i+1:], nil
	}

	if strings.HasPrefix(path, "projects/") {
		return path, nil
	}

	return "", fmt.Errorf("cannot map resource: missing self link")
}

func storageBucketPath(selfLink string) (string, error) {
	_, path, ok := strings.Cut(selfLink, "/storage/v1/")
	if i := strings.Index(path, "?"); i >= 0 {
		path = path[:i]
	}

	if !ok || !strings.HasPrefix(path, "b/") || path == "b/" {
		return "", fmt.Errorf("cannot map storage bucket: missing self link")
	}

	return path, nil
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}

	return new(value)
}

func resourceShortName(link string) string {
	link = strings.TrimSpace(link)
	if i := strings.Index(link, "?"); i >= 0 {
		link = link[:i]
	}

	link = strings.TrimRight(link, "/")
	if i := strings.LastIndex(link, "/"); i >= 0 {
		return link[i+1:]
	}

	return link
}

func regionFromZone(zone string) string {
	name := resourceShortName(zone)

	i := strings.LastIndex(name, "-")
	if i <= 0 || i == len(name)-1 {
		return name
	}

	suffix := name[i+1:]
	if len(suffix) == 1 && suffix[0] >= 'a' && suffix[0] <= 'z' {
		return name[:i]
	}

	return name
}

func mapComputeList[T any](
	listed []T,
	mapItem func(T) (AssetObservation, error),
) ([]AssetObservation, error) {
	observed := make([]AssetObservation, 0, len(listed))

	for _, item := range listed {
		mapped, err := mapItem(item)
		if err != nil {
			return nil, err
		}

		observed = append(observed, mapped)
	}

	return observed, nil
}
