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

package calendar_v1

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/server/jsonx"
)

func NewMux(logger *log.Logger, auditPrograms *probo.AuditProgramService) *chi.Mux {
	r := chi.NewMux()
	r.Get("/audit-programs/{auditProgramID}/calendar.ics", handleAuditProgramCalendarFeed(logger, auditPrograms))

	return r
}

func handleAuditProgramCalendarFeed(
	logger *log.Logger,
	auditPrograms *probo.AuditProgramService,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		auditProgramID, err := gid.ParseGID(chi.URLParam(r, "auditProgramID"))
		if err != nil || auditProgramID.EntityType() != coredata.AuditProgramEntityType {
			jsonx.RenderNotFound(w, coredata.ErrResourceNotFound)
			return
		}

		ics, filename, err := auditPrograms.ExportCalendarForSubscription(ctx, auditProgramID, r.URL.Query().Get("token"))
		if err != nil {
			if errors.Is(err, probo.ErrInvalidCalendarFeedToken) || errors.Is(err, coredata.ErrResourceNotFound) {
				jsonx.RenderNotFound(w, coredata.ErrResourceNotFound)
				return
			}

			logger.ErrorCtx(ctx, "cannot serve audit program calendar feed", log.Error(err))
			jsonx.RenderInternalServerError(w)

			return
		}

		w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filename))
		w.Header().Set("Cache-Control", "private, max-age=300")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(ics)
	}
}
