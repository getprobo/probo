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
	"encoding/json"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/page"
)

func NewAuditLogEntry(e *coredata.AuditLogEntry) *AuditLogEntry {
	return &AuditLogEntry{
		ID:             e.ID,
		OrganizationID: e.OrganizationID,
		ActorID:        e.ActorID,
		ActorType:      AuditLogEntryActorType(e.ActorType),
		ActorEmail:     e.ActorEmail,
		ActorName:      e.ActorName,
		Action:         e.Action,
		ResourceType:   e.ResourceType,
		ResourceID:     e.ResourceID,
		Outcome:        AuditLogEntryOutcome(e.Outcome),
		DenialReason:   e.DenialReason,
		Metadata:       jsonObject(e.Metadata),
		OriginIP:       e.OriginIP,
		UserAgent:      e.UserAgent,
		RequestID:      e.RequestID,
		CreatedAt:      e.CreatedAt,
		RecordedAt:     e.RecordedAt,
	}
}

func jsonObject(raw json.RawMessage) *map[string]any {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil || m == nil {
		return nil
	}

	return &m
}

func NewAuditLogChanges(changes coredata.AuditLogChanges) []*AuditLogChange {
	items := make([]*AuditLogChange, 0, len(changes))
	for _, c := range changes {
		items = append(
			items,
			&AuditLogChange{
				ChangeType:   c.ChangeType,
				ResourceType: c.ResourceType,
				ResourceID:   c.ResourceID,
				Before:       jsonObject(c.Before),
				After:        jsonObject(c.After),
				CreatedAt:    c.CreatedAt,
			},
		)
	}

	return items
}

func NewListAuditLogEntriesOutput(p *page.Page[*coredata.AuditLogEntry, coredata.AuditLogEntryOrderField]) ListAuditLogEntriesOutput {
	entries := make([]*AuditLogEntry, 0, len(p.Data))
	for _, e := range p.Data {
		entries = append(entries, NewAuditLogEntry(e))
	}

	var nextCursor *page.CursorKey

	if len(p.Data) > 0 {
		cursorKey := p.Data[len(p.Data)-1].CursorKey(p.Cursor.OrderBy.Field)
		nextCursor = &cursorKey
	}

	return ListAuditLogEntriesOutput{
		NextCursor:      nextCursor,
		AuditLogEntries: entries,
	}
}
