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

package provider_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
)

func TestRegistration_AssetSyncCapability(t *testing.T) {
	t.Parallel()

	registry := provider.NewBuiltinRegistry()

	aws, ok := registry.Get(coredata.ConnectorProviderAWS)
	require.True(t, ok)
	assert.True(t, aws.SupportsAssetSync())

	azureReg, ok := registry.Get(coredata.ConnectorProviderAzure)
	require.True(t, ok)
	assert.True(t, azureReg.SupportsAssetSync())

	gcp, ok := registry.Get(coredata.ConnectorProviderGCP)
	require.True(t, ok)
	assert.True(t, gcp.SupportsAssetSync())

	github, ok := registry.Get(coredata.ConnectorProviderGitHub)
	require.True(t, ok)
	assert.True(t, github.SupportsAssetSync())

	assert.Equal(
		t,
		[]coredata.ConnectorProvider{
			coredata.ConnectorProviderAWS,
			coredata.ConnectorProviderAzure,
			coredata.ConnectorProviderGCP,
			coredata.ConnectorProviderGitHub,
		},
		registry.AssetSyncProviders(),
	)
}
