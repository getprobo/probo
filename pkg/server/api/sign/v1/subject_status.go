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
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"go.gearno.de/kit/httpserver"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/sign"
)

type subjectStatusResponse struct {
	SubjectID           string     `json:"subject_id"`
	ExternalUserID      string     `json:"external_user_id"`
	Status              string     `json:"status"`
	AcceptedVersionID   *string    `json:"accepted_version_id,omitempty"`
	AcceptedAt          *time.Time `json:"accepted_at,omitempty"`
	CurrentVersionID    *string    `json:"current_version_id,omitempty"`
	CurrentVersionMajor int        `json:"current_version_major"`
	CurrentVersionMinor int        `json:"current_version_minor"`
}

type batchStatusRequest struct {
	AgreementIDs []string `json:"agreement_ids"`
	AccountID    *string  `json:"account_id,omitempty"`
}

func (h *Handler) handleGetSubjectStatus(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("x-request-id")
	externalUserID := chi.URLParam(r, "externalUserID")
	auth := APIAuthFromContext(r.Context())

	setCORSHeaders(w, r, auth.Agreement)

	result, err := h.signSvc.GetSubjectStatusByExternalUser(r.Context(), auth.Agreement, externalUserID)
	if err != nil {
		if errors.Is(err, sign.ErrSubjectNotFound) {
			renderError(w, http.StatusNotFound, codeSubjectNotFound, "Subject not found.", reqID)
			return
		}

		h.logger.ErrorCtx(r.Context(), "cannot get subject status", log.Error(err))
		renderError(w, http.StatusInternalServerError, "internal_error", "Internal server error.", reqID)

		return
	}

	httpserver.RenderJSON(w, http.StatusOK, subjectStatusFromResult(result))
}

func (h *Handler) handleBatchSubjectStatus(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("x-request-id")
	externalUserID := chi.URLParam(r, "externalUserID")
	key := APIKeyFromContext(r.Context())

	var body batchStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		renderError(w, http.StatusBadRequest, "invalid_request", "Invalid request body.", reqID)
		return
	}

	if len(body.AgreementIDs) == 0 {
		renderError(w, http.StatusBadRequest, "invalid_request", "agreement_ids is required.", reqID)
		return
	}

	agreementIDs := make([]gid.GID, 0, len(body.AgreementIDs))
	for _, agreementIDStr := range body.AgreementIDs {
		agreementID, err := gid.ParseGID(agreementIDStr)
		if err != nil {
			renderError(w, http.StatusBadRequest, "invalid_request", "Invalid agreement ID.", reqID)
			return
		}

		agreementIDs = append(agreementIDs, agreementID)
	}

	results, err := h.signSvc.BatchGetSubjectStatuses(r.Context(), key, externalUserID, agreementIDs)
	if err != nil {
		status, code, message, known := acceptanceErrorFields(err)
		if !known {
			status, code, message = authErrorFields(err)
			if code == "internal_error" {
				h.logger.ErrorCtx(r.Context(), "cannot get batch subject status", log.Error(err))
			}
		}

		renderError(w, status, code, message, reqID)

		return
	}

	statuses := make(map[string]*subjectStatusResponse, len(results))
	for agreementID, result := range results {
		statuses[agreementID] = subjectStatusFromResult(result)
	}

	httpserver.RenderJSON(w, http.StatusOK, statuses)
}

func subjectStatusFromResult(result *sign.SubjectStatusResult) *subjectStatusResponse {
	resp := &subjectStatusResponse{
		SubjectID:      result.SubjectID,
		ExternalUserID: result.ExternalUserID,
		Status:         string(result.Status),
		AcceptedAt:     result.AcceptedAt,
	}

	if result.AcceptedVersionID != nil {
		s := result.AcceptedVersionID.String()
		resp.AcceptedVersionID = &s
	}

	if result.CurrentVersionID != nil {
		s := result.CurrentVersionID.String()
		resp.CurrentVersionID = &s
		resp.CurrentVersionMajor = result.CurrentVersionMajor
		resp.CurrentVersionMinor = result.CurrentVersionMinor
	}

	return resp
}
