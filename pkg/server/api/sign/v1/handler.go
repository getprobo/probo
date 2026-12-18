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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"go.gearno.de/crypto/uuid"
	"go.gearno.de/kit/httpserver"
	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/geoloc"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/server/api/clientip"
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

	r.Get("/documents/{signingConfigID}/content", h.handleGetDocumentContent)
	r.Options("/documents/{signingConfigID}/content", h.handlePreflight)
	r.Get("/documents/{signingConfigID}/subjects/{externalUserID}/status", h.handleGetSubjectStatus)
	r.Options("/documents/{signingConfigID}/subjects/{externalUserID}/status", h.handlePreflight)
	r.Post("/subjects/{externalUserID}/status", h.handleBatchSubjectStatus)
	r.Options("/subjects/{externalUserID}/status", h.handlePreflight)
	r.Post("/documents/{signingConfigID}/acceptances", h.handleRecordAcceptance)
	r.Options("/documents/{signingConfigID}/acceptances", h.handlePreflight)
	r.Post("/acceptances/batch", h.handleBatchRecordAcceptances)
	r.Options("/acceptances/batch", h.handlePreflight)
	r.Post("/acceptances/{acceptanceID}/revoke", h.handleRevokeAcceptance)
	r.Options("/acceptances/{acceptanceID}/revoke", h.handlePreflight)

	return r
}

func resolveRequestID(r *http.Request) string {
	id := r.Header.Get("X-Request-ID")
	if id == "" {
		id = uuid.MustNewV4().String()
	}

	return id
}

// ─── Handlers ───────────────────────────────────────────────────────────────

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
	reqID := resolveRequestID(r)
	w.Header().Set("X-Request-ID", reqID)

	signingConfigID := chi.URLParam(r, "signingConfigID")

	auth, err := h.authenticate(r, signingConfigID)
	if err != nil {
		status, code, message := authErrorFields(err)
		h.logAndRecordRejection(r, signingConfigID, status, code, reqID)
		renderError(w, status, code, message, reqID)

		return
	}

	setCORSHeaders(w, r, auth.SigningConfig)

	content, err := h.signSvc.GetDocumentContent(r.Context(), auth.SigningConfig)
	if err != nil {
		if errors.Is(err, sign.ErrDocumentNotPresentable) {
			h.logAndRecordRejection(r, signingConfigID, http.StatusNotFound, codeDocumentNotPresentable, reqID)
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

func (h *Handler) handleGetSubjectStatus(w http.ResponseWriter, r *http.Request) {
	reqID := resolveRequestID(r)
	w.Header().Set("X-Request-ID", reqID)

	signingConfigID := chi.URLParam(r, "signingConfigID")
	externalUserID := chi.URLParam(r, "externalUserID")

	auth, err := h.authenticate(r, signingConfigID)
	if err != nil {
		status, code, message := authErrorFields(err)
		h.logAndRecordRejection(r, signingConfigID, status, code, reqID)
		renderError(w, status, code, message, reqID)

		return
	}

	setCORSHeaders(w, r, auth.SigningConfig)

	result, err := h.signSvc.GetSubjectStatusByExternalUser(r.Context(), auth.SigningConfig, externalUserID)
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

type batchStatusRequest struct {
	SigningConfigIDs []string `json:"signing_config_ids"`
	AccountID        *string  `json:"account_id,omitempty"`
}

func (h *Handler) handleBatchSubjectStatus(w http.ResponseWriter, r *http.Request) {
	reqID := resolveRequestID(r)
	w.Header().Set("X-Request-ID", reqID)

	externalUserID := chi.URLParam(r, "externalUserID")

	var body batchStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		renderError(w, http.StatusBadRequest, "invalid_request", "Invalid request body.", reqID)
		return
	}

	if len(body.SigningConfigIDs) == 0 {
		renderError(w, http.StatusBadRequest, "invalid_request", "signing_config_ids is required.", reqID)
		return
	}

	key, err := sign.ParseBearerToken(r.Header.Get("Authorization"))
	if err != nil {
		status, code, message := authErrorFields(err)
		renderError(w, status, code, message, reqID)

		return
	}

	configIDs := make([]gid.GID, 0, len(body.SigningConfigIDs))
	for _, cfgIDStr := range body.SigningConfigIDs {
		cfgID, err := gid.ParseGID(cfgIDStr)
		if err != nil {
			renderError(w, http.StatusBadRequest, "invalid_request", "Invalid signing config ID.", reqID)
			return
		}

		configIDs = append(configIDs, cfgID)
	}

	results, err := h.signSvc.BatchGetSubjectStatuses(r.Context(), key, externalUserID, configIDs)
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
	for cfgID, result := range results {
		statuses[cfgID] = subjectStatusFromResult(result)
	}

	httpserver.RenderJSON(w, http.StatusOK, statuses)
}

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
	Mode              string    `json:"mode"`
	Status            string    `json:"status"`
}

func (h *Handler) handleRecordAcceptance(w http.ResponseWriter, r *http.Request) {
	reqID := resolveRequestID(r)
	w.Header().Set("X-Request-ID", reqID)

	signingConfigIDStr := chi.URLParam(r, "signingConfigID")

	var body recordAcceptanceRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		renderError(w, http.StatusBadRequest, "invalid_request", "Invalid request body.", reqID)
		return
	}

	auth, err := h.authenticate(r, signingConfigIDStr)
	if err != nil {
		status, code, message := authErrorFields(err)
		h.logAndRecordRejection(r, signingConfigIDStr, status, code, reqID)
		renderError(w, status, code, message, reqID)

		return
	}

	if !auth.IsSecret {
		h.logAndRecordRejection(r, signingConfigIDStr, http.StatusForbidden, codeInvalidKey, reqID)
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
		SigningConfigID:   auth.SigningConfig.ID,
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
		Mode:              auth.Mode,
	})
	if err != nil {
		h.handleAcceptanceError(w, r, err, signingConfigIDStr, reqID)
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
		Mode:              result.Acceptance.Mode.String(),
		Status:            "pending_seal",
	})
}

type batchAcceptanceItem struct {
	SigningConfigID   string `json:"signing_config_id"`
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

func (h *Handler) handleBatchRecordAcceptances(w http.ResponseWriter, r *http.Request) {
	reqID := resolveRequestID(r)
	w.Header().Set("X-Request-ID", reqID)

	var body batchRecordRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		renderError(w, http.StatusBadRequest, "invalid_request", "Invalid request body.", reqID)
		return
	}

	if len(body.Acceptances) == 0 {
		renderError(w, http.StatusBadRequest, "invalid_request", "acceptances list is required.", reqID)
		return
	}

	key, err := sign.ParseBearerToken(r.Header.Get("Authorization"))
	if err != nil {
		status, code, message := authErrorFields(err)
		renderError(w, status, code, message, reqID)

		return
	}

	if !sign.IsSecretKey(key) {
		renderError(w, http.StatusForbidden, codeInvalidKey, "Secret key required for batch recording.", reqID)
		return
	}

	countryCode := h.resolveCountryCode(r)

	type batchResult struct {
		AcceptanceID    string    `json:"acceptance_id"`
		SigningConfigID string    `json:"signing_config_id"`
		SubjectID       string    `json:"subject_id"`
		AcceptedAt      time.Time `json:"accepted_at"`
		Mode            string    `json:"mode"`
		Status          string    `json:"status"`
	}

	results := make([]batchResult, 0, len(body.Acceptances))

	for _, item := range body.Acceptances {
		cfgID, err := gid.ParseGID(item.SigningConfigID)
		if err != nil {
			renderError(w, http.StatusBadRequest, codeBatchValidationFailed,
				fmt.Sprintf("invalid signing_config_id: %s", item.SigningConfigID), reqID)

			return
		}

		docVersionID, err := gid.ParseGID(item.DocumentVersionID)
		if err != nil {
			renderError(w, http.StatusBadRequest, codeBatchValidationFailed,
				fmt.Sprintf("invalid document_version_id: %s", item.DocumentVersionID), reqID)

			return
		}

		cfg, mode, err := h.signSvc.AuthorizeSigningConfigSecret(r.Context(), key, cfgID)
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

		scope := coredata.NewScopeFromObjectID(cfg.OrganizationID)

		result, err := h.signSvc.RecordAcceptance(r.Context(), scope, sign.RecordAcceptanceRequest{
			OrganizationID:    cfg.OrganizationID,
			SigningConfigID:   cfg.ID,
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
			Mode:              mode,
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
			AcceptanceID:    result.Acceptance.ID.String(),
			SigningConfigID: item.SigningConfigID,
			SubjectID:       result.Acceptance.SubjectID.String(),
			AcceptedAt:      result.Acceptance.AcceptedAt,
			Mode:            result.Acceptance.Mode.String(),
			Status:          "pending_seal",
		})
	}

	httpserver.RenderJSON(w, http.StatusCreated, map[string]any{"acceptances": results})
}

type revokeRequest struct {
	Reason *string `json:"reason,omitempty"`
}

func (h *Handler) handleRevokeAcceptance(w http.ResponseWriter, r *http.Request) {
	reqID := resolveRequestID(r)
	w.Header().Set("X-Request-ID", reqID)

	acceptanceIDStr := chi.URLParam(r, "acceptanceID")

	acceptanceID, err := gid.ParseGID(acceptanceIDStr)
	if err != nil {
		renderError(w, http.StatusNotFound, codeAcceptanceNotFound, "Acceptance not found.", reqID)
		return
	}

	key, err := sign.ParseBearerToken(r.Header.Get("Authorization"))
	if err != nil {
		status, code, message := authErrorFields(err)
		renderError(w, status, code, message, reqID)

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
		if errors.Is(err, sign.ErrAcceptanceNotFound) || errors.Is(err, sign.ErrConfigNotFound) {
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

// ─── Helpers ────────────────────────────────────────────────────────────────

func (h *Handler) authenticate(r *http.Request, signingConfigID string) (*sign.DataPlaneAuth, error) {
	key, err := sign.ParseBearerToken(r.Header.Get("Authorization"))
	if err != nil {
		return nil, err
	}

	return h.signSvc.AuthenticateDataPlane(r.Context(), key, signingConfigID, r.Header.Get("Origin"))
}

func authErrorFields(err error) (int, string, string) {
	switch {
	case errors.Is(err, sign.ErrMissingAuthorization):
		return http.StatusUnauthorized, codeMissingAuthorization, "Missing authorization."
	case errors.Is(err, sign.ErrInvalidKey):
		return http.StatusUnauthorized, codeInvalidKey, "Invalid authorization."
	case errors.Is(err, sign.ErrSecretKeyRequired):
		return http.StatusForbidden, codeInvalidKey, "Secret key required."
	case errors.Is(err, sign.ErrConfigNotFound):
		return http.StatusNotFound, codeConfigNotFound, "Signing config not found."
	case errors.Is(err, sign.ErrConfigNotActive):
		return http.StatusForbidden, codeConfigNotActive, "Signing config is not active."
	case errors.Is(err, sign.ErrOriginNotAllowed):
		return http.StatusForbidden, codeOriginNotAllowed, "Origin is not allowed."
	case errors.Is(err, sign.ErrTestKeyOnLiveConfig):
		return http.StatusForbidden, codeTestKeyOnLiveConfig, "Test key used against live config."
	case errors.Is(err, sign.ErrAcceptanceNotFound):
		return http.StatusNotFound, codeAcceptanceNotFound, "Acceptance not found."
	default:
		return http.StatusInternalServerError, "internal_error", "Internal server error."
	}
}

func acceptanceErrorFields(err error) (int, string, string, bool) {
	switch {
	case errors.Is(err, sign.ErrConfigNotFound):
		return http.StatusNotFound, codeConfigNotFound, "Signing config not found.", true
	case errors.Is(err, sign.ErrConfigNotActive):
		return http.StatusForbidden, codeConfigNotActive, "Signing config is not active.", true
	case errors.Is(err, sign.ErrVersionNotPresentable):
		return http.StatusBadRequest, codeVersionNotPresentable, "Document version has no published PDF yet.", true
	case errors.Is(err, sign.ErrVersionMismatch):
		return http.StatusBadRequest, codeVersionMismatch, "Document version is not current.", true
	case errors.Is(err, sign.ErrConsentTextMismatch):
		return http.StatusBadRequest, codeConsentTextMismatch, "Consent text does not match.", true
	case errors.Is(err, sign.ErrInvalidEmail):
		return http.StatusBadRequest, codeInvalidEmail, "Invalid email address.", true
	case errors.Is(err, sign.ErrInvalidIPAddress):
		return http.StatusBadRequest, codeInvalidIPAddress, "Invalid IP address.", true
	case errors.Is(err, sign.ErrTestKeyOnLiveConfig):
		return http.StatusForbidden, codeTestKeyOnLiveConfig, "Test key used against live config.", true
	case errors.Is(err, sign.ErrSecretKeyRequired):
		return http.StatusForbidden, codeInvalidKey, "Secret key required.", true
	case errors.Is(err, sign.ErrInvalidKey):
		return http.StatusUnauthorized, codeInvalidKey, "Invalid authorization.", true
	default:
		return http.StatusInternalServerError, "internal_error", "Internal server error.", false
	}
}

func (h *Handler) handleAcceptanceError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
	signingConfigIDStr string,
	reqID string,
) {
	status, code, message, known := acceptanceErrorFields(err)
	if !known {
		h.logger.ErrorCtx(r.Context(), "cannot record acceptance", log.Error(err))
		renderError(w, status, code, message, reqID)

		return
	}

	if code == codeConfigNotFound || code == codeConfigNotActive || code == codeTestKeyOnLiveConfig {
		h.logAndRecordRejection(r, signingConfigIDStr, status, code, reqID)
	}

	renderError(w, status, code, message, reqID)
}

func (h *Handler) logAndRecordRejection(
	r *http.Request,
	signingConfigIDStr string,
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
		"data plane request rejected",
		log.String("error_code", errCode),
		log.String("route", route),
		log.String("method", r.Method),
		log.Int("status_code", statusCode),
	)

	method := r.Method

	go func() {
		h.signSvc.RecordDataPlaneRejection(
			context.Background(),
			signingConfigIDStr,
			route,
			method,
			statusCode,
			errCode,
			reqID,
		)
	}()
}

func (h *Handler) handlePreflight(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" {
		w.WriteHeader(http.StatusNoContent)

		return
	}

	allowed := true

	if idStr := chi.URLParam(r, "signingConfigID"); idStr != "" {
		allowed = false

		if id, err := gid.ParseGID(idStr); err == nil {
			allowed = h.signSvc.IsOriginAllowedForSigningConfig(r.Context(), id, origin)
		}
	}

	if allowed {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
		w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
		w.Header().Set("Vary", "Origin")
	}

	w.WriteHeader(http.StatusNoContent)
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

func setCORSHeaders(w http.ResponseWriter, r *http.Request, cfg *coredata.DocumentSigningConfig) {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return
	}

	if sign.OriginAllowed(origin, cfg.AllowedOrigins) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
		w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
		w.Header().Set("Vary", "Origin")
	}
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

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
