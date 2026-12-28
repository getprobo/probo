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
	"errors"
	"fmt"
	"net/http"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/server/api/authz"
	"go.probo.inc/probo/pkg/server/api/calendarfeed"
	"go.probo.inc/probo/pkg/statelesstoken"
)

func handleAuditProgramCalendarFeed(
	logger *log.Logger,
	proboSvc *probo.Service,
	iamSvc *iam.Service,
	calendarFeedSecret string,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		token := r.URL.Query().Get("token")
		if token == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		feed, err := calendarfeed.ValidateToken(calendarFeedSecret, token)
		if err != nil {
			if errors.Is(err, calendarfeed.ErrWithoutIdentity) {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			if _, ok := errors.AsType[*statelesstoken.ErrInvalidToken](err); ok {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			if _, ok := errors.AsType[*statelesstoken.ErrExpiredToken](err); ok {
				http.Error(w, "expired token", http.StatusUnauthorized)
				return
			}

			logger.ErrorCtx(ctx, "cannot validate audit program calendar feed token", log.Error(err))
			http.Error(w, "internal server error", http.StatusInternalServerError)

			return
		}

		scope, err := iamSvc.Authorizer.Authorize(
			ctx,
			iam.AuthorizeParams{
				Principal: feed.IdentityID,
				Resource:  feed.AuditProgramID,
				Action:    probo.ActionAuditProgramGet,
				Request:   authz.RequestMetadataFromHTTP(r),
			},
		)
		if err != nil {
			if _, ok := errors.AsType[*iam.ErrInsufficientPermissions](err); ok {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			if errors.Is(err, coredata.ErrResourceNotFound) {
				http.Error(w, "audit program not found", http.StatusNotFound)
				return
			}

			logger.ErrorCtx(ctx, "cannot authorize audit program calendar feed", log.Error(err))
			http.Error(w, "internal server error", http.StatusInternalServerError)

			return
		}

		ics, filename, err := proboSvc.AuditPrograms.ExportCalendarICS(ctx, scope, feed.AuditProgramID)
		if err != nil {
			if errors.Is(err, coredata.ErrResourceNotFound) {
				http.Error(w, "audit program not found", http.StatusNotFound)
				return
			}

			logger.ErrorCtx(ctx, "cannot serve audit program calendar feed", log.Error(err))
			http.Error(w, "internal server error", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filename))
		w.Header().Set("Cache-Control", "private, max-age=300")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(ics)
	}
}
