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
	"github.com/go-chi/chi/v5"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/geoloc"
	"go.probo.inc/probo/pkg/sign"
)

type Handler struct {
	logger    *log.Logger
	signSvc   *sign.Service
	geolocSvc *geoloc.Service
}

func NewMux(
	logger *log.Logger,
	signSvc *sign.Service,
	geolocSvc *geoloc.Service,
) *chi.Mux {
	h := &Handler{
		logger:    logger,
		signSvc:   signSvc,
		geolocSvc: geolocSvc,
	}

	r := chi.NewMux()

	// CORS preflight is unauthenticated.
	r.Options("/agreements/{agreementID}/content", h.handlePreflight)
	r.Options("/agreements/{agreementID}/subjects/{externalUserID}/status", h.handlePreflight)
	r.Options("/subjects/{externalUserID}/status", h.handlePreflight)
	r.Options("/agreements/{agreementID}/acceptances", h.handlePreflight)
	r.Options("/acceptances/batch", h.handlePreflight)
	r.Options("/acceptances/{acceptanceID}/revoke", h.handlePreflight)

	r.Group(func(r chi.Router) {
		r.Use(h.apiKeyAuthMiddleware)

		r.Get("/agreements/{agreementID}/content", h.handleGetDocumentContent)
		r.Get("/agreements/{agreementID}/subjects/{externalUserID}/status", h.handleGetSubjectStatus)
		r.Post("/subjects/{externalUserID}/status", h.handleBatchSubjectStatus)
		r.Post("/agreements/{agreementID}/acceptances", h.handleRecordAcceptance)
		r.Post("/acceptances/batch", h.handleBatchRecordAcceptances)
		r.Post("/acceptances/{acceptanceID}/revoke", h.handleRevokeAcceptance)
	})

	return r
}
