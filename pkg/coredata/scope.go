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

package coredata

import (
	"fmt"

	"github.com/jackc/pgx/v5"
	"go.probo.inc/probo/pkg/gid"
)

type (
	Scoper interface {
		SQLArguments() pgx.StrictNamedArgs
		SQLFragment() string
		GetTenantID() gid.TenantID
		PrincipalID() gid.GID
		// IsAudited reports whether the scope comes from an authorization
		// that wrote an audit log entry.
		IsAudited() bool
		// AuditLogEntryID returns the entry a write belongs to: the one that
		// authorized the first of these resources to have one, or the
		// default one when the write reaches other resources only, such as a
		// new child.
		AuditLogEntryID(resourceIDs ...gid.GID) gid.GID
		// ForResource returns the scope to use for the part of a bulk write
		// that belongs to the resource, so that its children are recorded
		// under the entry that authorized it.
		ForResource(resourceID gid.GID) Scoper
	}

	NoScope struct{}

	Scope struct {
		tenantID    gid.TenantID
		principalID gid.GID

		auditLogEntryID  gid.GID
		auditLogEntryIDs map[gid.GID]gid.GID
	}
)

var (
	_ Scoper = (*NoScope)(nil)
	_ Scoper = (*Scope)(nil)
)

func NewNoScope() *NoScope {
	return &NoScope{}
}

func (*NoScope) SQLArguments() pgx.StrictNamedArgs {
	return pgx.StrictNamedArgs{}
}

func (*NoScope) SQLFragment() string {
	return "TRUE"
}

func (*NoScope) GetTenantID() gid.TenantID {
	panic(fmt.Errorf("cannot get tenant id from no scope"))
}

func (*NoScope) PrincipalID() gid.GID {
	return gid.Nil
}

func (*NoScope) IsAudited() bool {
	return false
}

func (*NoScope) AuditLogEntryID(...gid.GID) gid.GID {
	return gid.Nil
}

func (s *NoScope) ForResource(gid.GID) Scoper {
	return s
}

func NewScope(tenantID gid.TenantID, principalID gid.GID) *Scope {
	return &Scope{
		tenantID:    tenantID,
		principalID: principalID,
	}
}

func NewScopeFromObjectID(objectID gid.GID) *Scope {
	return NewScope(objectID.TenantID(), gid.Nil)
}

func (s *Scope) SQLArguments() pgx.StrictNamedArgs {
	return pgx.StrictNamedArgs{
		"tenant_id": s.tenantID,
	}
}

func (*Scope) SQLFragment() string {
	return "tenant_id = @tenant_id"
}

func (s *Scope) GetTenantID() gid.TenantID {
	return s.tenantID
}

func (s *Scope) PrincipalID() gid.GID {
	return s.principalID
}

// WithAuditLogEntries returns a copy of the scope whose writes are recorded
// under the entries that allowed them.
func (s *Scope) WithAuditLogEntries(entries AuditLogEntries) *Scope {
	audited := &Scope{
		tenantID:         s.tenantID,
		principalID:      s.principalID,
		auditLogEntryIDs: make(map[gid.GID]gid.GID, len(entries)),
	}

	for _, entry := range entries {
		if entry == nil || entry.Outcome != AuditLogOutcomeAllowed {
			continue
		}

		if audited.auditLogEntryID == gid.Nil {
			audited.auditLogEntryID = entry.ID
		}

		if _, ok := audited.auditLogEntryIDs[entry.ResourceID]; !ok {
			audited.auditLogEntryIDs[entry.ResourceID] = entry.ID
		}
	}

	return audited
}

func (s *Scope) IsAudited() bool {
	return s.auditLogEntryID != gid.Nil
}

func (s *Scope) AuditLogEntryID(resourceIDs ...gid.GID) gid.GID {
	for _, resourceID := range resourceIDs {
		if id, ok := s.auditLogEntryIDs[resourceID]; ok {
			return id
		}
	}

	return s.auditLogEntryID
}

func (s *Scope) ForResource(resourceID gid.GID) Scoper {
	narrowed := *s
	narrowed.auditLogEntryID = s.AuditLogEntryID(resourceID)

	return &narrowed
}

// MergeScopes combines the scopes of resources that were authorized one by
// one, so that a single bulk write is recorded under each resource's own
// entry. The tenant, the principal, and the default entry come from the first
// scope. A nil scope is skipped.
func MergeScopes(scopes ...*Scope) *Scope {
	var merged *Scope

	for _, scope := range scopes {
		if scope == nil {
			continue
		}

		if merged == nil {
			merged = &Scope{
				tenantID:         scope.tenantID,
				principalID:      scope.principalID,
				auditLogEntryIDs: make(map[gid.GID]gid.GID, len(scopes)),
			}
		}

		if merged.auditLogEntryID == gid.Nil {
			merged.auditLogEntryID = scope.auditLogEntryID
		}

		for resourceID, entryID := range scope.auditLogEntryIDs {
			if _, ok := merged.auditLogEntryIDs[resourceID]; !ok {
				merged.auditLogEntryIDs[resourceID] = entryID
			}
		}
	}

	return merged
}
