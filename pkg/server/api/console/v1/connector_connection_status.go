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
	"errors"

	"github.com/vikstrous/dataloadgen"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/server/api/console/v1/dataloader"
	"go.probo.inc/probo/pkg/server/api/console/v1/types"
	"go.probo.inc/probo/pkg/server/gqlx"
)

// connectorConnectionStatus is the newest stored health verdict. A connector
// with no event yet has no status: the background probe has not recorded one,
// and this read does not call the provider.
func (r *Resolver) connectorConnectionStatus(
	ctx context.Context,
	connectorID gid.GID,
) (*types.ConnectorConnectionStatus, error) {
	event, err := dataloader.FromContext(ctx).ConnectorLatestHealthEvent.Load(ctx, connectorID)
	if err != nil {
		if errors.Is(err, dataloadgen.ErrNotFound) {
			return nil, nil
		}

		r.logger.ErrorCtx(
			ctx,
			"cannot load connector health",
			log.String("connector_id", connectorID.String()),
			log.Error(err),
		)

		return nil, gqlx.Internal(ctx)
	}

	status, ok := storedConnectorConnectionStatus(event.Status)
	if !ok {
		r.logger.ErrorCtx(
			ctx,
			"cannot map connector health status",
			log.String("connector_id", connectorID.String()),
			log.String("status", event.Status.String()),
		)

		return nil, gqlx.Internal(ctx)
	}

	return &status, nil
}

func storedConnectorConnectionStatus(
	status coredata.ConnectorHealthStatus,
) (types.ConnectorConnectionStatus, bool) {
	switch status {
	case coredata.ConnectorHealthStatusConnected:
		return types.ConnectorConnectionStatusConnected, true
	case coredata.ConnectorHealthStatusDisconnected:
		return types.ConnectorConnectionStatusDisconnected, true
	case coredata.ConnectorHealthStatusNotAuthorized:
		return types.ConnectorConnectionStatusNotAuthorized, true
	case coredata.ConnectorHealthStatusReconnectRequired:
		return types.ConnectorConnectionStatusReconnectRequired, true
	default:
		return "", false
	}
}
