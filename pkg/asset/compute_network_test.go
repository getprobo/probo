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

func TestMapComputeNetwork_IsGlobal(t *testing.T) {
	t.Parallel()

	auto := true
	observed, err := mapComputeNetwork(&compute.Network{
		Name:                  "default",
		AutoCreateSubnetworks: auto,
		RoutingConfig:         &compute.NetworkRoutingConfig{RoutingMode: "REGIONAL"},
		SelfLink:              "https://www.googleapis.com/compute/v1/projects/my-proj/global/networks/default",
	})
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/global/networks/default", observed.ExternalID)
	assert.Nil(t, observed.Region)
	assert.Equal(t, ComputeNetworkConfiguration{AutoCreateSubnetworks: true, RoutingMode: "REGIONAL"}, observed.Configuration)
}

func TestMapComputeSubnetwork_KeepsTheRegion(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeSubnetwork(&compute.Subnetwork{
		Name:                  "default",
		IpCidrRange:           "10.132.0.0/20",
		Region:                "https://www.googleapis.com/compute/v1/projects/my-proj/regions/europe-west1",
		Network:               "https://www.googleapis.com/compute/v1/projects/my-proj/global/networks/default",
		PrivateIpGoogleAccess: true,
		SelfLink:              "https://www.googleapis.com/compute/v1/projects/my-proj/regions/europe-west1/subnetworks/default",
	})
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/regions/europe-west1/subnetworks/default", observed.ExternalID)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "europe-west1", *observed.Region)
	assert.Equal(t, "default", observed.Name)
}

func TestMapComputeFirewall_EncodesAllowedRules(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeFirewall(&compute.Firewall{
		Name:         "default-allow-ssh",
		Direction:    "INGRESS",
		Priority:     65534,
		Network:      "https://www.googleapis.com/compute/v1/projects/my-proj/global/networks/default",
		SourceRanges: []string{"0.0.0.0/0"},
		Allowed:      []*compute.FirewallAllowed{{IPProtocol: "tcp", Ports: []string{"22"}}},
		SelfLink:     "https://www.googleapis.com/compute/v1/projects/my-proj/global/firewalls/default-allow-ssh",
	})
	require.NoError(t, err)
	assert.Nil(t, observed.Region)
	assert.Equal(
		t,
		ComputeFirewallConfiguration{
			Network:      "default",
			Direction:    "INGRESS",
			Priority:     65534,
			SourceRanges: []string{"0.0.0.0/0"},
			Allowed:      []string{"tcp:22"},
		},
		observed.Configuration,
	)
}

func TestMapComputeRoute_UsesTheGatewayNextHop(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeRoute(&compute.Route{
		Name:           "default-route-abcd",
		DestRange:      "0.0.0.0/0",
		Priority:       1000,
		RouteType:      "STATIC",
		Network:        "https://www.googleapis.com/compute/v1/projects/my-proj/global/networks/default",
		NextHopGateway: "https://www.googleapis.com/compute/v1/projects/my-proj/global/gateways/default-internet-gateway",
		SelfLink:       "https://www.googleapis.com/compute/v1/projects/my-proj/global/routes/default-route-abcd",
	})
	require.NoError(t, err)
	assert.Nil(t, observed.Region)
	assert.Equal(t, "default-internet-gateway", observed.Configuration.(ComputeRouteConfiguration).NextHop)
	assert.Equal(t, "0.0.0.0/0", observed.Configuration.(ComputeRouteConfiguration).DestRange)
}

func TestMapComputeNetwork_RejectsAMissingSelfLink(t *testing.T) {
	t.Parallel()

	_, err := mapComputeNetwork(&compute.Network{Name: "default"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "missing self link")
}

func TestListComputeNetworks_RejectsMissingSession(t *testing.T) {
	t.Parallel()

	listers := []struct {
		name string
		list func(context.Context, *gcp.Session) ([]AssetObservation, error)
	}{
		{name: "networks", list: ListComputeNetworks},
		{name: "subnetworks", list: ListComputeSubnetworks},
		{name: "firewalls", list: ListComputeFirewalls},
		{name: "routes", list: ListComputeRoutes},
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
