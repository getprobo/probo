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

package mcp_v1

import (
	"context"
	"errors"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/server/api/mcp/v1/types"
)

// connectorConnectionStatus is the newest stored health verdict. Nil means
// no probe has recorded one yet. This read does not call the provider.
func (r *Resolver) connectorConnectionStatus(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (*types.ConnectorConnectionStatus, error) {
	event, err := r.proboSvc.Connectors.LatestHealthEvent(ctx, scope, connectorID)
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, nil
		}

		return nil, err
	}

	status, ok := storedConnectorConnectionStatus(event.Status)
	if !ok {
		return nil, errors.New("cannot map connector health status")
	}

	return &status, nil
}

func storedConnectorConnectionStatus(
	status coredata.ConnectorHealthStatus,
) (types.ConnectorConnectionStatus, bool) {
	switch status {
	case coredata.ConnectorHealthStatusConnected:
		return types.ConnectorConnectionStatusCONNECTED, true
	case coredata.ConnectorHealthStatusDisconnected:
		return types.ConnectorConnectionStatusDISCONNECTED, true
	case coredata.ConnectorHealthStatusNotAuthorized:
		return types.ConnectorConnectionStatusNOTAUTHORIZED, true
	case coredata.ConnectorHealthStatusReconnectRequired:
		return types.ConnectorConnectionStatusRECONNECTREQUIRED, true
	default:
		return "", false
	}
}
