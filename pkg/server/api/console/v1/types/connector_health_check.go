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

package types

import (
	"go.probo.inc/probo/pkg/accessreview"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

type (
	ConnectorHealthCheckOrderBy OrderBy[coredata.ConnectorHealthCheckOrderField]

	ConnectorHealthCheckConnection struct {
		TotalCount int
		Edges      []*ConnectorHealthCheckEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
	}
)

func NewConnectorHealth(h *accessreview.ConnectorHealth) *ConnectorHealth {
	health := &ConnectorHealth{
		LastHealthyAt:       h.LastHealthyAt,
		LastFailedAt:        h.LastFailedAt,
		ConsecutiveFailures: h.ConsecutiveFailures,
		NextCheckAt:         h.NextCheckAt,
	}

	if h.LatestCheck != nil {
		health.LatestCheck = NewConnectorHealthCheck(h.LatestCheck)
	}

	return health
}

func NewConnectorHealthCheck(c *coredata.ConnectorHealthCheck) *ConnectorHealthCheck {
	return &ConnectorHealthCheck{
		ID:            c.ID,
		Connector:     &Connector{ID: c.ConnectorID},
		Status:        c.Status,
		FailureReason: c.FailureReason,
		StartedAt:     c.StartedAt,
		CompletedAt:   c.CompletedAt,
		CreatedAt:     c.CreatedAt,
		UpdatedAt:     c.UpdatedAt,
	}
}

func NewConnectorHealthCheckConnection(
	p *page.Page[*coredata.ConnectorHealthCheck, coredata.ConnectorHealthCheckOrderField],
	parentType any,
	parentID gid.GID,
) *ConnectorHealthCheckConnection {
	edges := make([]*ConnectorHealthCheckEdge, len(p.Data))
	for i, check := range p.Data {
		edges[i] = NewConnectorHealthCheckEdge(check, p.Cursor.OrderBy.Field)
	}

	return &ConnectorHealthCheckConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: parentType,
		ParentID: parentID,
	}
}

func NewConnectorHealthCheckEdge(
	c *coredata.ConnectorHealthCheck,
	orderBy coredata.ConnectorHealthCheckOrderField,
) *ConnectorHealthCheckEdge {
	return &ConnectorHealthCheckEdge{
		Cursor: c.CursorKey(orderBy),
		Node:   NewConnectorHealthCheck(c),
	}
}
