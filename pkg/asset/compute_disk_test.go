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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gcp "go.probo.inc/probo/pkg/cloud/gcp"
	"google.golang.org/api/compute/v1"
)

func TestMapComputeDisk_UsesTheZone(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeDisk(&compute.Disk{
		Name:     "data",
		SizeGb:   20,
		Status:   "READY",
		Type:     "https://www.googleapis.com/compute/v1/projects/my-proj/zones/europe-west1-b/diskTypes/pd-ssd",
		Zone:     "https://www.googleapis.com/compute/v1/projects/my-proj/zones/europe-west1-b",
		SelfLink: "https://www.googleapis.com/compute/v1/projects/my-proj/zones/europe-west1-b/disks/data",
		Labels:   map[string]string{"env": "prod"},
	})
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/zones/europe-west1-b/disks/data", observed.ExternalID)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "europe-west1", *observed.Region)
	assert.Equal(
		t,
		ComputeDiskConfiguration{
			DiskType: "pd-ssd",
			SizeGb:   20,
			Status:   "READY",
			Zone:     "europe-west1-b",
		},
		observed.Configuration,
	)
	assert.Equal(t, []AssetTag{{Key: "env", Value: "prod"}}, observed.Tags)
}

func TestMapComputeDisk_UsesTheRegion(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeDisk(&compute.Disk{
		Name:     "replica",
		SelfLink: "https://www.googleapis.com/compute/v1/projects/my-proj/regions/europe-west1/disks/replica",
		Region:   "https://www.googleapis.com/compute/v1/projects/my-proj/regions/europe-west1",
	})
	require.NoError(t, err)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "europe-west1", *observed.Region)
	assert.Empty(t, observed.Configuration.(ComputeDiskConfiguration).Zone)
}

func TestMapComputeAddress_IsGlobal(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeAddress(&compute.Address{
		Name:        "web",
		Address:     "34.1.2.3",
		AddressType: "EXTERNAL",
		Status:      "RESERVED",
		SelfLink:    "https://www.googleapis.com/compute/v1/projects/my-proj/global/addresses/web",
	})
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/global/addresses/web", observed.ExternalID)
	assert.Nil(t, observed.Region)
	assert.Equal(
		t,
		ComputeAddressConfiguration{
			Address:     "34.1.2.3",
			AddressType: "EXTERNAL",
			Status:      "RESERVED",
		},
		observed.Configuration,
	)
}

func TestMapComputeDisk_RejectsAMissingSelfLink(t *testing.T) {
	t.Parallel()

	_, err := mapComputeDisk(&compute.Disk{Name: "data"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "missing self link")
}

func TestListComputeDisks_RejectsMissingSession(t *testing.T) {
	t.Parallel()

	listers := []struct {
		name string
		list func(context.Context, *gcp.Session) ([]AssetObservation, error)
	}{
		{name: "disks", list: ListComputeDisks},
		{name: "addresses", list: ListComputeAddresses},
	}

	for _, lister := range listers {
		t.Run(lister.name, func(t *testing.T) {
			t.Parallel()

			_, err := lister.list(context.Background(), nil)
			require.Error(t, err)
			assert.ErrorContains(t, err, "missing session")
		})
	}
}
