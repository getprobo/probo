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
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"go.gearno.de/kit/httpserver"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/sign"
)

type recordAcceptanceRequest struct {
	ExternalUserID    string  `json:"external_user_id"`
	Email             string  `json:"email"`
	FullName          *string `json:"full_name,omitempty"`
	AccountID         *string `json:"account_id,omitempty"`
	DocumentVersionID string  `json:"document_version_id"`
	ConsentText       string  `json:"consent_text"`
	IPAddress         string  `json:"ip_address"`
	UserAgent         string  `json:"user_agent"`
	IdempotencyKey    *string `json:"idempotency_key,omitempty"`
	SdkVersion        *string `json:"sdk_version,omitempty"`
}

type recordAcceptanceResponse struct {
	AcceptanceID      string    `json:"acceptance_id"`
	SubjectID         string    `json:"subject_id"`
	DocumentVersionID string    `json:"document_version_id"`
	AcceptedAt        time.Time `json:"accepted_at"`
	Status            string    `json:"status"`
}

type batchAcceptanceItem struct {
	AgreementID       string `json:"agreement_id"`
	DocumentVersionID string `json:"document_version_id"`
	ConsentText       string `json:"consent_text"`
}

type batchRecordRequest struct {
	ExternalUserID string                `json:"external_user_id"`
	Email          string                `json:"email"`
	FullName       *string               `json:"full_name,omitempty"`
	AccountID      *string               `json:"account_id,omitempty"`
	IPAddress      string                `json:"ip_address"`
	UserAgent      string                `json:"user_agent"`
	IdempotencyKey *string               `json:"idempotency_key,omitempty"`
	SdkVersion     *string               `json:"sdk_version,omitempty"`
	Acceptances    []batchAcceptanceItem `json:"acceptances"`
}

type revokeRequest struct {
	Reason *string `json:"reason,omitempty"`
}

func (h *Handler) handleRecordAcceptance(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("x-request-id")
	agreementIDStr := chi.URLParam(r, "agreementID")
	auth := APIAuthFromContext(r.Context())

	var body recordAcceptanceRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		renderError(w, http.StatusBadRequest, "invalid_request", "Invalid request body.", reqID)
		return
	}

	if !auth.IsSecret {
		h.logAndRecordRejection(r, agreementIDStr, http.StatusForbidden, codeInvalidKey, reqID)
		renderError(w, http.StatusForbidden, codeInvalidKey, "Secret key required for recording acceptances.", reqID)

		return
	}

	docVersionID, err := gid.ParseGID(body.DocumentVersionID)
	if err != nil {
		renderError(w, http.StatusBadRequest, "invalid_request", "Invalid document_version_id.", reqID)
		return
	}

	scope := coredata.NewScopeFromObjectID(auth.OrganizationID)

	result, err := h.signSvc.RecordAcceptance(r.Context(), scope, sign.RecordAcceptanceRequest{
		OrganizationID:    auth.OrganizationID,
		AgreementID:       auth.Agreement.ID,
		ExternalUserID:    body.ExternalUserID,
		Email:             body.Email,
		FullName:          body.FullName,
		AccountID:         body.AccountID,
		DocumentVersionID: docVersionID,
		ConsentText:       body.ConsentText,
		IPAddress:         body.IPAddress,
		UserAgent:         body.UserAgent,
		SdkVersion:        body.SdkVersion,
		CountryCode:       h.resolveCountryCode(r),
		IdempotencyKey:    body.IdempotencyKey,
	})
	if err != nil {
		h.handleAcceptanceError(w, r, err, agreementIDStr, reqID)
		return
	}

	statusHTTP := http.StatusCreated
	if !result.IsNew {
		statusHTTP = http.StatusOK
	}

	httpserver.RenderJSON(w, statusHTTP, recordAcceptanceResponse{
		AcceptanceID:      result.Acceptance.ID.String(),
		SubjectID:         result.Acceptance.SubjectID.String(),
		DocumentVersionID: result.Acceptance.DocumentVersionID.String(),
		AcceptedAt:        result.Acceptance.AcceptedAt,
		Status:            "pending_seal",
	})
}

func (h *Handler) handleBatchRecordAcceptances(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("x-request-id")
	key := APIKeyFromContext(r.Context())

	var body batchRecordRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		renderError(w, http.StatusBadRequest, "invalid_request", "Invalid request body.", reqID)
		return
	}

	if len(body.Acceptances) == 0 {
		renderError(w, http.StatusBadRequest, "invalid_request", "acceptances list is required.", reqID)
		return
	}

	if !sign.IsSecretKey(key) {
		renderError(w, http.StatusForbidden, codeInvalidKey, "Secret key required for batch recording.", reqID)
		return
	}

	countryCode := h.resolveCountryCode(r)

	type batchResult struct {
		AcceptanceID string    `json:"acceptance_id"`
		AgreementID  string    `json:"agreement_id"`
		SubjectID    string    `json:"subject_id"`
		AcceptedAt   time.Time `json:"accepted_at"`
		Status       string    `json:"status"`
	}

	results := make([]batchResult, 0, len(body.Acceptances))

	for _, item := range body.Acceptances {
		agreementID, err := gid.ParseGID(item.AgreementID)
		if err != nil {
			renderError(w, http.StatusBadRequest, codeBatchValidationFailed,
				fmt.Sprintf("invalid agreement_id: %s", item.AgreementID), reqID)

			return
		}

		docVersionID, err := gid.ParseGID(item.DocumentVersionID)
		if err != nil {
			renderError(w, http.StatusBadRequest, codeBatchValidationFailed,
				fmt.Sprintf("invalid document_version_id: %s", item.DocumentVersionID), reqID)

			return
		}

		agreement, err := h.signSvc.AuthorizeAgreementSecret(r.Context(), key, agreementID)
		if err != nil {
			status, code, message, known := acceptanceErrorFields(err)
			if !known {
				status, code, message = authErrorFields(err)
				if code == "internal_error" {
					h.logger.ErrorCtx(r.Context(), "cannot authorize batch acceptance", log.Error(err))
				}
			}

			renderError(w, status, code, message, reqID)

			return
		}

		scope := coredata.NewScopeFromObjectID(agreement.OrganizationID)

		result, err := h.signSvc.RecordAcceptance(r.Context(), scope, sign.RecordAcceptanceRequest{
			OrganizationID:    agreement.OrganizationID,
			AgreementID:       agreement.ID,
			ExternalUserID:    body.ExternalUserID,
			Email:             body.Email,
			FullName:          body.FullName,
			AccountID:         body.AccountID,
			DocumentVersionID: docVersionID,
			ConsentText:       item.ConsentText,
			IPAddress:         body.IPAddress,
			UserAgent:         body.UserAgent,
			SdkVersion:        body.SdkVersion,
			CountryCode:       countryCode,
			IdempotencyKey:    body.IdempotencyKey,
		})
		if err != nil {
			status, code, message, known := acceptanceErrorFields(err)
			if !known {
				h.logger.ErrorCtx(r.Context(), "cannot record batch acceptance", log.Error(err))
			}

			renderError(w, status, code, message, reqID)

			return
		}

		results = append(results, batchResult{
			AcceptanceID: result.Acceptance.ID.String(),
			AgreementID:  item.AgreementID,
			SubjectID:    result.Acceptance.SubjectID.String(),
			AcceptedAt:   result.Acceptance.AcceptedAt,
			Status:       "pending_seal",
		})
	}

	httpserver.RenderJSON(w, http.StatusCreated, map[string]any{"acceptances": results})
}

func (h *Handler) handleRevokeAcceptance(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("x-request-id")
	acceptanceIDStr := chi.URLParam(r, "acceptanceID")
	key := APIKeyFromContext(r.Context())

	acceptanceID, err := gid.ParseGID(acceptanceIDStr)
	if err != nil {
		renderError(w, http.StatusNotFound, codeAcceptanceNotFound, "Acceptance not found.", reqID)
		return
	}

	if !sign.IsSecretKey(key) {
		renderError(w, http.StatusForbidden, codeInvalidKey, "Secret key required for revocation.", reqID)
		return
	}

	var body revokeRequest

	_ = json.NewDecoder(r.Body).Decode(&body)

	stored, err := h.signSvc.AuthorizeAcceptanceRevocation(r.Context(), key, acceptanceID)
	if err != nil {
		if errors.Is(err, sign.ErrAcceptanceNotFound) || errors.Is(err, sign.ErrAgreementNotFound) {
			renderError(w, http.StatusNotFound, codeAcceptanceNotFound, "Acceptance not found.", reqID)
			return
		}

		status, code, message, known := acceptanceErrorFields(err)
		if !known {
			status, code, message = authErrorFields(err)
			if code == "internal_error" {
				h.logger.ErrorCtx(r.Context(), "cannot authorize acceptance revocation", log.Error(err))
			}
		}

		renderError(w, status, code, message, reqID)

		return
	}

	scope := coredata.NewScopeFromObjectID(stored.OrganizationID)

	acceptance, err := h.signSvc.RevokeAcceptance(r.Context(), scope, acceptanceID, body.Reason)
	if err != nil {
		if errors.Is(err, sign.ErrAcceptanceNotFound) {
			renderError(w, http.StatusNotFound, codeAcceptanceNotFound, "Acceptance not found.", reqID)
			return
		}

		if errors.Is(err, sign.ErrAlreadyRevoked) {
			renderError(w, http.StatusConflict, codeAlreadyRevoked, "Acceptance is already revoked.", reqID)
			return
		}

		h.logger.ErrorCtx(r.Context(), "cannot revoke acceptance", log.Error(err))
		renderError(w, http.StatusInternalServerError, "internal_error", "Internal server error.", reqID)

		return
	}

	httpserver.RenderJSON(w, http.StatusOK, map[string]any{
		"acceptance_id": acceptance.ID.String(),
		"revoked_at":    acceptance.RevokedAt,
	})
}

func (h *Handler) handleAcceptanceError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
	agreementIDStr string,
	reqID string,
) {
	status, code, message, known := acceptanceErrorFields(err)
	if !known {
		h.logger.ErrorCtx(r.Context(), "cannot record acceptance", log.Error(err))
		renderError(w, status, code, message, reqID)

		return
	}

	if code == codeAgreementNotFound || code == codeAgreementNotActive {
		h.logAndRecordRejection(r, agreementIDStr, status, code, reqID)
	}

	renderError(w, status, code, message, reqID)
}
