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

package sign_v1

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/server/api/clientip"
)

func (h *Handler) logAndRecordRejection(
	r *http.Request,
	agreementIDStr string,
	statusCode int,
	errCode string,
	reqID string,
) {
	route := chi.RouteContext(r.Context()).RoutePattern()
	if route == "" {
		route = "unmatched"
	}

	h.logger.InfoCtx(
		r.Context(),
		"sign API request rejected",
		log.String("error_code", errCode),
		log.String("route", route),
		log.String("method", r.Method),
		log.Int("status_code", statusCode),
	)

	method := r.Method

	go func() {
		h.signSvc.RecordRejectedRequest(
			context.Background(),
			agreementIDStr,
			route,
			method,
			statusCode,
			errCode,
			reqID,
		)
	}()
}

func (h *Handler) resolveCountryCode(r *http.Request) *string {
	ip := clientip.Extract(r)

	location, err := h.geolocSvc.LookupLocation(r.Context(), ip)
	if err != nil || location.CountryCode == "" {
		return nil
	}

	cc := string(location.CountryCode)

	return &cc
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
