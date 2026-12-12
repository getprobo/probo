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

package connector

import (
	"context"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

func (s *Service) GetHealthEvent(
	ctx context.Context,
	scope coredata.Scoper,
	eventID gid.GID,
) (*coredata.ConnectorHealthEvent, error) {
	event := &coredata.ConnectorHealthEvent{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return event.LoadByID(ctx, conn, scope, eventID)
		},
	)
	if err != nil {
		return nil, err
	}

	return event, nil
}

// LatestHealthEvent is the newest stored verdict for a connector.
// ErrResourceNotFound means no probe has recorded one yet.
func (s *Service) LatestHealthEvent(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (*coredata.ConnectorHealthEvent, error) {
	event := &coredata.ConnectorHealthEvent{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return event.LoadLatestByConnectorID(ctx, conn, scope, connectorID)
		},
	)
	if err != nil {
		return nil, err
	}

	return event, nil
}

// LatestHealthEventsByConnectorIDs is the newest stored verdict for each
// connector. A connector with no event yet is absent from the map.
func (s *Service) LatestHealthEventsByConnectorIDs(
	ctx context.Context,
	scope coredata.Scoper,
	connectorIDs []gid.GID,
) (map[gid.GID]*coredata.ConnectorHealthEvent, error) {
	var events coredata.ConnectorHealthEvents

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return events.LoadLatestByConnectorIDs(ctx, conn, scope, connectorIDs)
		},
	)
	if err != nil {
		return nil, err
	}

	byConnector := make(map[gid.GID]*coredata.ConnectorHealthEvent, len(events))
	for _, event := range events {
		byConnector[event.ConnectorID] = event
	}

	return byConnector, nil
}

func (s *Service) ListHealthEvents(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
	cursor *page.Cursor[coredata.ConnectorHealthEventOrderField],
) (*page.Page[*coredata.ConnectorHealthEvent, coredata.ConnectorHealthEventOrderField], error) {
	var events coredata.ConnectorHealthEvents

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return events.LoadByConnectorID(ctx, conn, scope, connectorID, cursor)
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(events, cursor), nil
}

func (s *Service) CountHealthEvents(
	ctx context.Context,
	scope coredata.Scoper,
	connectorID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error

			events := coredata.ConnectorHealthEvents{}

			count, err = events.CountByConnectorID(ctx, conn, scope, connectorID)

			return err
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}
