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
	"google.golang.org/api/compute/v1"
)

func TestMapComputeInstance_UsesTheFirstNic(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeInstance(
		&compute.Instance{
			Name:        "web",
			Status:      "RUNNING",
			Zone:        "https://www.googleapis.com/compute/v1/projects/my-proj/zones/europe-west1-b",
			MachineType: "https://www.googleapis.com/compute/v1/projects/my-proj/zones/europe-west1-b/machineTypes/e2-medium",
			SelfLink:    "https://www.googleapis.com/compute/v1/projects/my-proj/zones/europe-west1-b/instances/web",
			Labels:      map[string]string{"env": "prod"},
			NetworkInterfaces: []*compute.NetworkInterface{
				{
					Network:    "https://www.googleapis.com/compute/v1/projects/my-proj/global/networks/default",
					Subnetwork: "https://www.googleapis.com/compute/v1/projects/my-proj/regions/europe-west1/subnetworks/default",
					NetworkIP:  "10.132.0.2",
					AccessConfigs: []*compute.AccessConfig{
						{NatIP: "34.1.2.3"},
					},
				},
			},
		},
	)
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/zones/europe-west1-b/instances/web", observed.ExternalID)
	assert.Equal(t, "web", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "europe-west1", *observed.Region)
	assert.Equal(t, ComputeInstanceSchemaVersion, observed.SchemaVersion)
	assert.Equal(
		t,
		ComputeInstanceConfiguration{
			MachineType: "e2-medium",
			Status:      "RUNNING",
			Zone:        "europe-west1-b",
			Network:     "default",
			Subnetwork:  "default",
			PublicIP:    "34.1.2.3",
			InternalIP:  "10.132.0.2",
		},
		observed.Configuration,
	)
	assert.Equal(t, []AssetTag{{Key: "env", Value: "prod"}}, observed.Tags)
}

func TestMapComputeInstance_KeepsAStoppedVM(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeInstance(
		&compute.Instance{
			Name:     "stopped",
			Status:   "TERMINATED",
			SelfLink: "https://www.googleapis.com/compute/v1/projects/my-proj/zones/us-central1-a/instances/stopped",
			Zone:     "https://www.googleapis.com/compute/v1/projects/my-proj/zones/us-central1-a",
		},
	)
	require.NoError(t, err)
	assert.Equal(t, "TERMINATED", observed.Configuration.(ComputeInstanceConfiguration).Status)
}

func TestListComputeInstances_RejectsMissingSession(t *testing.T) {
	t.Parallel()

	_, err := ListComputeInstances(context.Background(), nil)
	require.Error(t, err)
	assert.ErrorContains(t, err, "missing session")
}

func TestComputeResourcePath_StripsTheHost(t *testing.T) {
	t.Parallel()

	path, err := computeResourcePath(
		"https://compute.s3nsapis.fr/compute/v1/projects/my-proj/global/networks/default",
	)
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/global/networks/default", path)
}

func TestRegionFromZone(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "europe-west1", regionFromZone("zones/europe-west1-b"))
	assert.Equal(t, "us-central1", regionFromZone("us-central1-a"))
	assert.Equal(t, "europe-west1", regionFromZone("europe-west1"))
}
