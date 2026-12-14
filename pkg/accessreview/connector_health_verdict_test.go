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

package accessreview

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
)

func TestConnectorHealthVerdict(t *testing.T) {
	t.Parallel()

	t.Run("connected", func(t *testing.T) {
		t.Parallel()

		status, code, err := connectorHealthVerdict(nil, false)

		require.NoError(t, err)
		assert.Equal(t, coredata.ConnectorHealthStatusConnected, status)
		assert.Nil(t, code)
	})

	t.Run("reconnect required", func(t *testing.T) {
		t.Parallel()

		status, code, err := connectorHealthVerdict(nil, true)

		require.NoError(t, err)
		assert.Equal(t, coredata.ConnectorHealthStatusReconnectRequired, status)
		assert.Nil(t, code)
	})

	t.Run("credential rejected", func(t *testing.T) {
		t.Parallel()

		probeErr := NewProbeError(
			coredata.ConnectorProviderBrex,
			&provider.CredentialRejectedError{StatusCode: http.StatusUnauthorized},
		)

		status, code, err := connectorHealthVerdict(probeErr, false)

		require.NoError(t, err)
		assert.Equal(t, coredata.ConnectorHealthStatusDisconnected, status)
		require.NotNil(t, code)
		assert.Equal(t, "credential_rejected_401", *code)
	})

	t.Run("operation refused", func(t *testing.T) {
		t.Parallel()

		probeErr := NewProbeError(
			coredata.ConnectorProviderBrex,
			&provider.CredentialRejectedError{
				StatusCode:       http.StatusForbidden,
				OperationRefused: true,
			},
		)

		status, code, err := connectorHealthVerdict(probeErr, false)

		require.NoError(t, err)
		assert.Equal(t, coredata.ConnectorHealthStatusNotAuthorized, status)
		require.NotNil(t, code)
		assert.Equal(t, "credential_rejected_403", *code)
	})

	t.Run("nil probe error is not a verdict", func(t *testing.T) {
		t.Parallel()

		var typed *ProbeError

		var probeErr error = typed

		status, code, err := connectorHealthVerdict(probeErr, false)

		require.Error(t, err)
		assert.Equal(t, coredata.ConnectorHealthStatus(""), status)
		assert.Nil(t, code)
	})

	t.Run("operational failure is not a verdict", func(t *testing.T) {
		t.Parallel()

		status, code, err := connectorHealthVerdict(errors.New("cannot dial"), false)

		require.Error(t, err)
		assert.Equal(t, coredata.ConnectorHealthStatus(""), status)
		assert.Nil(t, code)
	})
}
