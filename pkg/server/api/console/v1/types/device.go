// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
)

type (
	DeviceOrderBy              = OrderBy[coredata.DeviceOrderField]
	DevicePostureReportOrderBy = OrderBy[coredata.DevicePostureReportOrderField]

	DeviceConnection struct {
		TotalCount int
		Edges      []*DeviceEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
		Filters  *coredata.DeviceFilter
	}

	EmployeeDeviceConnection struct {
		Edges    []*EmployeeDeviceEdge
		PageInfo *PageInfo
	}

	EmployeeDeviceEdge struct {
		Cursor page.CursorKey
		Node   *Device
	}

	DevicePostureReportConnection struct {
		TotalCount int
		Edges      []*DevicePostureReportEdge
		PageInfo   PageInfo

		Resolver any
		ParentID gid.GID
	}
)

func NewDeviceConnection(
	p *page.Page[*coredata.Device, coredata.DeviceOrderField],
	parentType any,
	parentID gid.GID,
	filters *coredata.DeviceFilter,
) *DeviceConnection {
	edges := make([]*DeviceEdge, len(p.Data))
	for i := range edges {
		edges[i] = NewDeviceEdge(p.Data[i], page.KeyFor(p.Cursor, p.Data[i]))
	}

	return &DeviceConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),
		Resolver: parentType,
		ParentID: parentID,
		Filters:  filters,
	}
}

func NewEmployeeDeviceConnection(
	p *page.Page[*coredata.Device, coredata.DeviceOrderField],
) *EmployeeDeviceConnection {
	edges := make([]*EmployeeDeviceEdge, len(p.Data))
	for i := range edges {
		edges[i] = NewEmployeeDeviceEdge(p.Data[i], page.KeyFor(p.Cursor, p.Data[i]))
	}

	return &EmployeeDeviceConnection{
		Edges:    edges,
		PageInfo: NewPageInfo(p),
	}
}

func NewDeviceEdge(d *coredata.Device, cursor page.CursorKey) *DeviceEdge {
	return &DeviceEdge{
		Cursor: cursor,
		Node:   NewDevice(d),
	}
}

func NewEmployeeDeviceEdge(
	d *coredata.Device,
	cursor page.CursorKey,
) *EmployeeDeviceEdge {
	return &EmployeeDeviceEdge{
		Cursor: cursor,
		Node:   NewDevice(d),
	}
}

func NewDevice(d *coredata.Device) *Device {
	device := &Device{
		ID:           d.ID,
		State:        d.State,
		Hostname:     d.Hostname,
		SerialNumber: d.SerialNumber,
		HardwareUUID: d.HardwareUUID,
		Platform:     d.Platform,
		OsVersion:    d.OSVersion,
		AgentVersion: d.AgentVersion,
		EnrolledAt:   d.EnrolledAt,
		LastSeenAt:   d.LastSeenAt,
		RevokedAt:    d.RevokedAt,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}
	if d.OwnerID != nil {
		device.Owner = &Profile{ID: *d.OwnerID}
	}

	return device
}

func NewDevicePosture(p *coredata.DevicePosture) *DevicePosture {
	value := coredata.ParseDevicePostureValue(p.CheckKey, p.Evidence)

	return &DevicePosture{
		ID:           p.ID,
		DeviceID:     p.DeviceID,
		CheckKey:     p.CheckKey,
		Status:       p.Status,
		Value:        &value,
		Version:      p.Version,
		AgentVersion: p.AgentVersion,
		ObservedAt:   p.ObservedAt,
	}
}

func NewDevicePostures(ps coredata.DevicePostures) []*DevicePosture {
	out := make([]*DevicePosture, len(ps))
	for i, p := range ps {
		out[i] = NewDevicePosture(p)
	}

	return out
}

func NewDevicePostureReport(
	s *coredata.DevicePostureReport,
) *DevicePostureReport {
	return &DevicePostureReport{
		ID:        s.ID,
		CreatedAt: s.CreatedAt,
		Postures:  NewDevicePostures(s.Postures),
	}
}

func NewDevicePostureReportEdge(
	s *coredata.DevicePostureReport,
	cursor page.CursorKey,
) *DevicePostureReportEdge {
	return &DevicePostureReportEdge{
		Cursor: cursor,
		Node:   NewDevicePostureReport(s),
	}
}

func NewDevicePostureReportConnection(
	p *page.Page[*coredata.DevicePostureReport, coredata.DevicePostureReportOrderField],
	parentType any,
	parentID gid.GID,
) *DevicePostureReportConnection {
	edges := make([]*DevicePostureReportEdge, len(p.Data))
	for i := range edges {
		edges[i] = NewDevicePostureReportEdge(p.Data[i], page.KeyFor(p.Cursor, p.Data[i]))
	}

	return &DevicePostureReportConnection{
		Edges:    edges,
		PageInfo: *NewPageInfo(p),
		Resolver: parentType,
		ParentID: parentID,
	}
}
