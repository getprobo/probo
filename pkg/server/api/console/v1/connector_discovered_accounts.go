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

package console_v1

import (
	"context"

	"go.probo.inc/probo/pkg/connector"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/server/api/console/v1/types"
)

func labelDiscoveredAccounts(
	ctx context.Context,
	connectors *connector.Service,
	scope coredata.Scoper,
	connectorID gid.GID,
	accounts []provider.DiscoveredAccount,
) ([]*types.DiscoveredConnectorAccount, error) {
	if len(accounts) == 0 {
		return []*types.DiscoveredConnectorAccount{}, nil
	}

	stored, err := connectors.ExternalAccountIDs(ctx, scope, connectorID)
	if err != nil {
		return nil, err
	}

	return types.NewDiscoveredConnectorAccounts(accounts, stored), nil
}

// organizationCredentialUsable reports whether the stored health verdict
// means the credential accepted a connection. Listing accounts does not
// probe again.
func organizationCredentialUsable(status coredata.ConnectorHealthStatus) bool {
	switch status {
	case coredata.ConnectorHealthStatusConnected, coredata.ConnectorHealthStatusReconnectRequired:
		return true
	default:
		return false
	}
}

// organizationCredentialRefused reports whether the stored health verdict
// says the credential did not work. Discovery does not call the provider
// again.
func organizationCredentialRefused(status coredata.ConnectorHealthStatus) bool {
	switch status {
	case coredata.ConnectorHealthStatusDisconnected, coredata.ConnectorHealthStatusNotAuthorized:
		return true
	default:
		return false
	}
}
