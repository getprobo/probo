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
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.probo.inc/probo/pkg/bearertoken"
	"go.probo.inc/probo/pkg/sign"
)

type contextKey int

const (
	apiKeyContextKey contextKey = iota
	apiAuthContextKey
)

func contextWithAPIKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, apiKeyContextKey, key)
}

func contextWithAPIAuth(ctx context.Context, auth *sign.APIAuth) context.Context {
	return context.WithValue(ctx, apiAuthContextKey, auth)
}

// APIKeyFromContext returns the Bearer API key set by apiKeyAuthMiddleware.
func APIKeyFromContext(ctx context.Context) string {
	key, _ := ctx.Value(apiKeyContextKey).(string)

	return key
}

// APIAuthFromContext returns the agreement-scoped auth set by
// apiKeyAuthMiddleware when the route includes {agreementID}.
func APIAuthFromContext(ctx context.Context) *sign.APIAuth {
	auth, _ := ctx.Value(apiAuthContextKey).(*sign.APIAuth)

	return auth
}

func bearerAuthError(err error) error {
	if errors.Is(err, bearertoken.ErrInvalidCredentials) ||
		errors.Is(err, bearertoken.ErrMissingToken) {
		return sign.ErrMissingAuthorization
	}

	return sign.ErrInvalidKey
}

// apiKeyAuthMiddleware parses the Bearer token once for all Sign API routes.
// When {agreementID} is present it also resolves agreement-scoped APIAuth.
func (h *Handler) apiKeyAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("x-request-id")
		agreementID := chi.URLParam(r, "agreementID")

		key, err := bearertoken.Parse(r.Header.Get("Authorization"))
		if err != nil {
			status, code, message := authErrorFields(bearerAuthError(err))
			h.logAndRecordRejection(r, agreementID, status, code, reqID)
			renderError(w, status, code, message, reqID)

			return
		}

		ctx := contextWithAPIKey(r.Context(), key)

		if agreementID != "" {
			auth, err := h.signSvc.AuthenticateAPIKey(
				r.Context(),
				key,
				agreementID,
				r.Header.Get("Origin"),
			)
			if err != nil {
				status, code, message := authErrorFields(err)
				h.logAndRecordRejection(r, agreementID, status, code, reqID)
				renderError(w, status, code, message, reqID)

				return
			}

			ctx = contextWithAPIAuth(ctx, auth)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func authErrorFields(err error) (int, string, string) {
	switch {
	case errors.Is(err, sign.ErrMissingAuthorization):
		return http.StatusUnauthorized, codeMissingAuthorization, "Missing authorization."
	case errors.Is(err, sign.ErrInvalidKey):
		return http.StatusUnauthorized, codeInvalidKey, "Invalid authorization."
	case errors.Is(err, sign.ErrSecretKeyRequired):
		return http.StatusForbidden, codeInvalidKey, "Secret key required."
	case errors.Is(err, sign.ErrAgreementNotFound):
		return http.StatusNotFound, codeAgreementNotFound, "Agreement not found."
	case errors.Is(err, sign.ErrAgreementNotActive):
		return http.StatusForbidden, codeAgreementNotActive, "Agreement is not active."
	case errors.Is(err, sign.ErrOriginNotAllowed):
		return http.StatusForbidden, codeOriginNotAllowed, "Origin is not allowed."
	case errors.Is(err, sign.ErrAcceptanceNotFound):
		return http.StatusNotFound, codeAcceptanceNotFound, "Acceptance not found."
	default:
		return http.StatusInternalServerError, "internal_error", "Internal server error."
	}
}

func acceptanceErrorFields(err error) (int, string, string, bool) {
	switch {
	case errors.Is(err, sign.ErrAgreementNotFound):
		return http.StatusNotFound, codeAgreementNotFound, "Agreement not found.", true
	case errors.Is(err, sign.ErrAgreementNotActive):
		return http.StatusForbidden, codeAgreementNotActive, "Agreement is not active.", true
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
	case errors.Is(err, sign.ErrSecretKeyRequired):
		return http.StatusForbidden, codeInvalidKey, "Secret key required.", true
	case errors.Is(err, sign.ErrInvalidKey):
		return http.StatusUnauthorized, codeInvalidKey, "Invalid authorization.", true
	default:
		return http.StatusInternalServerError, "internal_error", "Internal server error.", false
	}
}
