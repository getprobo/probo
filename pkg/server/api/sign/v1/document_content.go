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
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.gearno.de/kit/httpserver"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/sign"
)

type documentContentResponse struct {
	DocumentVersionID string `json:"document_version_id"`
	Major             int    `json:"major"`
	Minor             int    `json:"minor"`
	ContentHTML       string `json:"content_html"`
	ContentSha256     string `json:"content_sha256"`
	PdfURL            string `json:"pdf_url"`
	ConsentText       string `json:"consent_text"`
	Kind              string `json:"kind"`
}

func (h *Handler) handleGetDocumentContent(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("x-request-id")
	agreementID := chi.URLParam(r, "agreementID")
	auth := APIAuthFromContext(r.Context())

	setCORSHeaders(w, r, auth.Agreement)

	content, err := h.signSvc.GetDocumentContent(r.Context(), auth.Agreement)
	if err != nil {
		if errors.Is(err, sign.ErrDocumentNotPresentable) {
			h.logAndRecordRejection(r, agreementID, http.StatusNotFound, codeDocumentNotPresentable, reqID)
			renderError(w, http.StatusNotFound, codeDocumentNotPresentable,
				"The document has no published PDF yet.", reqID)

			return
		}

		h.logger.ErrorCtx(r.Context(), "cannot get document content", log.Error(err))
		renderError(w, http.StatusInternalServerError, "internal_error", "Internal server error.", reqID)

		return
	}

	dv := content.Version

	httpserver.RenderJSON(w, http.StatusOK, documentContentResponse{
		DocumentVersionID: dv.ID.String(),
		Major:             dv.Major,
		Minor:             dv.Minor,
		ContentHTML:       dv.Content,
		ContentSha256:     ptrStr(dv.ContentSha256),
		PdfURL:            content.PdfURL,
		ConsentText:       content.ConsentText,
		Kind:              content.Kind,
	})
}
