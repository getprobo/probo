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

func TestMapComputeForwardingRule_UsesTheBackendService(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeForwardingRule(&compute.ForwardingRule{
		Name:                "web",
		IPAddress:           "34.1.2.3",
		IPProtocol:          "TCP",
		PortRange:           "443-443",
		LoadBalancingScheme: "EXTERNAL_MANAGED",
		BackendService:      "https://www.googleapis.com/compute/v1/projects/my-proj/global/backendServices/web-backend",
		SelfLink:            "https://www.googleapis.com/compute/v1/projects/my-proj/global/forwardingRules/web",
		Labels:              map[string]string{"env": "prod"},
	})
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/global/forwardingRules/web", observed.ExternalID)
	assert.Nil(t, observed.Region)
	assert.Equal(
		t,
		ComputeForwardingRuleConfiguration{
			IPAddress:           "34.1.2.3",
			IPProtocol:          "TCP",
			PortRange:           "443-443",
			LoadBalancingScheme: "EXTERNAL_MANAGED",
			BackendService:      "web-backend",
		},
		observed.Configuration,
	)
	assert.Equal(t, []AssetTag{{Key: "env", Value: "prod"}}, observed.Tags)
}

func TestMapComputeForwardingRule_KeepsATargetProxyName(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeForwardingRule(&compute.ForwardingRule{
		Name:     "web",
		Target:   "https://www.googleapis.com/compute/v1/projects/my-proj/global/targetHttpsProxies/web-proxy",
		Region:   "https://www.googleapis.com/compute/v1/projects/my-proj/regions/europe-west1",
		SelfLink: "https://www.googleapis.com/compute/v1/projects/my-proj/regions/europe-west1/forwardingRules/web",
	})
	require.NoError(t, err)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "europe-west1", *observed.Region)

	configuration := observed.Configuration.(ComputeForwardingRuleConfiguration)
	assert.Empty(t, configuration.BackendService)
	assert.Equal(t, "web-proxy", configuration.Target)
}

func TestMapComputeBackendService_IsGlobal(t *testing.T) {
	t.Parallel()

	observed, err := mapComputeBackendService(&compute.BackendService{
		Name:                "web-backend",
		Protocol:            "HTTPS",
		LoadBalancingScheme: "EXTERNAL_MANAGED",
		SelfLink:            "https://www.googleapis.com/compute/v1/projects/my-proj/global/backendServices/web-backend",
	})
	require.NoError(t, err)
	assert.Equal(t, "projects/my-proj/global/backendServices/web-backend", observed.ExternalID)
	assert.Nil(t, observed.Region)
	assert.Equal(
		t,
		ComputeBackendServiceConfiguration{
			Protocol:            "HTTPS",
			LoadBalancingScheme: "EXTERNAL_MANAGED",
		},
		observed.Configuration,
	)
}

func TestMapComputeForwardingRule_RejectsAMissingSelfLink(t *testing.T) {
	t.Parallel()

	_, err := mapComputeForwardingRule(&compute.ForwardingRule{Name: "web"})
	require.Error(t, err)
	assert.ErrorContains(t, err, "missing self link")
}

func TestListComputeForwardingRules_RejectsMissingSession(t *testing.T) {
	t.Parallel()

	listers := []struct {
		name string
		list func(context.Context, *gcp.Session) ([]AssetObservation, error)
	}{
		{name: "forwarding rules", list: ListComputeForwardingRules},
		{name: "backend services", list: ListComputeBackendServices},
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
