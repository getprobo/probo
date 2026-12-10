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

package collaboration_v1

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/document"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/iam/oauth2"
)

func TestCollaborationAccess(t *testing.T) {
	t.Parallel()

	archivedAt := time.Now()
	authored := &coredata.Document{WriteMode: coredata.DocumentWriteModeAuthored}
	generated := &coredata.Document{WriteMode: coredata.DocumentWriteModeGenerated}
	archived := &coredata.Document{
		WriteMode:  coredata.DocumentWriteModeAuthored,
		ArchivedAt: &archivedAt,
	}

	tests := []struct {
		name        string
		mode        string
		document    *coredata.Document
		canUpdate   bool
		canComment  bool
		wantUpdate  bool
		wantComment bool
	}{
		{
			name:       "viewing drops update permission",
			mode:       "viewing",
			document:   authored,
			canUpdate:  true,
			canComment: true,
		},
		{
			name:       "absent mode is viewing",
			mode:       "",
			document:   authored,
			canUpdate:  true,
			canComment: true,
		},
		{
			name:        "editing keeps permission",
			mode:        "editing",
			document:    authored,
			canUpdate:   true,
			canComment:  true,
			wantUpdate:  true,
			wantComment: true,
		},
		{
			name:        "suggesting keeps comment permission",
			mode:        "suggesting",
			document:    authored,
			canUpdate:   false,
			canComment:  true,
			wantComment: true,
		},
		{
			name:       "editing a generated document stays read-only",
			mode:       "editing",
			document:   generated,
			canUpdate:  true,
			canComment: true,
		},
		{
			name:       "suggesting an archived document stays read-only",
			mode:       "suggesting",
			document:   archived,
			canUpdate:  true,
			canComment: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotUpdate, gotComment := collaborationAccess(
				tt.mode,
				tt.document,
				tt.canUpdate,
				tt.canComment,
			)
			assert.Equal(t, tt.wantUpdate, gotUpdate)
			assert.Equal(t, tt.wantComment, gotComment)
		})
	}
}

func TestAccessReduced(t *testing.T) {
	t.Parallel()

	type access struct {
		name       string
		canUpdate  bool
		canComment bool
	}

	editor := access{name: "editor", canUpdate: true, canComment: true}
	commenter := access{name: "commenter", canComment: true}
	viewer := access{name: "viewer"}

	tests := []struct {
		current access
		next    access
		want    bool
	}{
		{current: editor, next: editor},
		{current: editor, next: commenter, want: true},
		{current: editor, next: viewer, want: true},
		{current: commenter, next: editor},
		{current: commenter, next: commenter},
		{current: commenter, next: viewer, want: true},
		{current: viewer, next: editor},
		{current: viewer, next: commenter},
		{current: viewer, next: viewer},
	}

	for _, tt := range tests {
		t.Run(
			tt.current.name+" to "+tt.next.name,
			func(t *testing.T) {
				t.Parallel()

				got := accessReduced(
					tt.current.canUpdate,
					tt.current.canComment,
					tt.next.canUpdate,
					tt.next.canComment,
				)
				assert.Equal(t, tt.want, got)
			},
		)
	}
}

func TestClassifyReauthorizeError(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	identityID := gid.New(tenantID, coredata.IdentityEntityType)
	documentID := gid.New(tenantID, coredata.DocumentEntityType)
	sessionID := gid.New(tenantID, coredata.SessionEntityType)
	membershipID := gid.New(tenantID, coredata.MembershipEntityType)

	tests := []struct {
		name    string
		err     error
		revoked bool
	}{
		{
			name:    "insufficient permissions",
			err:     iam.NewInsufficientPermissionsError(identityID, documentID, document.ActionDocumentGet),
			revoked: true,
		},
		{
			name:    "insufficient oauth2 scope",
			err:     iam.NewInsufficientOAuth2ScopeError(identityID),
			revoked: true,
		},
		{
			name:    "organization session required",
			err:     iam.NewAssumptionRequiredError(identityID, membershipID),
			revoked: true,
		},
		{
			name:    "session expired",
			err:     iam.NewSessionExpiredError(sessionID),
			revoked: true,
		},
		{
			name:    "session not found",
			err:     iam.NewSessionNotFoundError(sessionID),
			revoked: true,
		},
		{
			name:    "document or access token deleted",
			err:     coredata.ErrResourceNotFound,
			revoked: true,
		},
		{
			name:    "access token expired",
			err:     oauth2.ErrAccessTokenExpired,
			revoked: true,
		},
		{
			name:    "no credential",
			err:     ErrAccessRevoked,
			revoked: true,
		},
		{
			name: "database failure",
			err:  errors.New("connection refused"),
		},
		{
			name: "check timeout",
			err:  context.DeadlineExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				err := classifyReauthorizeError(fmt.Errorf("cannot authorize document read: %w", tt.err))

				assert.Equal(t, tt.revoked, errors.Is(err, ErrAccessRevoked))
				assert.ErrorIs(t, err, tt.err)
				assert.LessOrEqual(
					t,
					strings.Count(err.Error(), ErrAccessRevoked.Error()),
					1,
					"revocation wrapped once at most",
				)
			},
		)
	}
}

func TestReauthorizeDelay(t *testing.T) {
	t.Parallel()

	interval := 30 * time.Second

	t.Run(
		"first check falls in the second half of the interval",
		func(t *testing.T) {
			t.Parallel()

			for range 1000 {
				delay := reauthorizeDelay(interval, true)

				assert.GreaterOrEqual(t, delay, interval/2)
				assert.Less(t, delay, interval)
			}
		},
	)

	t.Run(
		"later checks stay within 20 percent of the interval",
		func(t *testing.T) {
			t.Parallel()

			for range 1000 {
				delay := reauthorizeDelay(interval, false)

				assert.GreaterOrEqual(t, delay, interval-interval/5)
				assert.Less(t, delay, interval+interval/5)
			}
		},
	)
}
