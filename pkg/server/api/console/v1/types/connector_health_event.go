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
	"time"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

type (
	ConnectorHealthEvent struct {
		ID          gid.GID                         `json:"id"`
		ObservedAt  *time.Time                      `json:"observedAt,omitempty"`
		Status      *coredata.ConnectorHealthStatus `json:"status,omitempty"`
		FailureCode *string                         `json:"failureCode,omitempty"`
	}

	ConnectorHealthEventOrderBy OrderBy[coredata.ConnectorHealthEventOrderField]

	ConnectorHealthEventConnection struct {
		TotalCount int
		Edges      []*ConnectorHealthEventEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
	}

	ConnectorHealthEventEdge struct {
		Cursor page.CursorKey        `json:"cursor"`
		Node   *ConnectorHealthEvent `json:"node"`
	}
)

func (ConnectorHealthEvent) IsNode()          {}
func (e ConnectorHealthEvent) GetID() gid.GID { return e.ID }

func NewConnectorHealthEventConnection(
	p *page.Page[*coredata.ConnectorHealthEvent, coredata.ConnectorHealthEventOrderField],
	parentType any,
	parentID gid.GID,
) *ConnectorHealthEventConnection {
	edges := make([]*ConnectorHealthEventEdge, len(p.Data))

	for i := range edges {
		edges[i] = NewConnectorHealthEventEdge(p.Data[i], p.Cursor.OrderBy.Field)
	}

	return &ConnectorHealthEventConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),

		Resolver: parentType,
		ParentID: parentID,
	}
}

func NewConnectorHealthEventEdge(
	event *coredata.ConnectorHealthEvent,
	orderBy coredata.ConnectorHealthEventOrderField,
) *ConnectorHealthEventEdge {
	return &ConnectorHealthEventEdge{
		Cursor: event.CursorKey(orderBy),
		Node:   NewConnectorHealthEvent(event),
	}
}

func NewConnectorHealthEvent(event *coredata.ConnectorHealthEvent) *ConnectorHealthEvent {
	if event == nil {
		return nil
	}

	observedAt := event.ObservedAt
	status := event.Status

	return &ConnectorHealthEvent{
		ID:          event.ID,
		ObservedAt:  &observedAt,
		Status:      &status,
		FailureCode: event.FailureCode,
	}
}
