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

package complianceportal

import (
	"encoding/json"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"go.probo.inc/probo/pkg/coredata"
)

// TrustCenterJSONPath is the well-known location of trust-center.json.
const TrustCenterJSONPath = "/.well-known/trust-center.json"

const trustCenterJSONVersion = "0.1"

type (
	// TrustCenterJSONHandler serves a trust-center.json document (draft
	// specification version 0.1) for the compliance portal resolved from the
	// request host. It answers 404 unless the feature is enabled in the
	// server configuration.
	TrustCenterJSONHandler struct {
		enabled bool
	}

	trustCenterJSONOrganization struct {
		Name string `json:"name"`
		URL  string `json:"url,omitempty"`
	}

	trustCenterJSONSecurityContact struct {
		Email string `json:"email,omitempty"`
	}

	trustCenterJSONDocument struct {
		TrustCenterVersion string                          `json:"trust_center_version"`
		Organization       trustCenterJSONOrganization     `json:"organization"`
		LastUpdated        string                          `json:"last_updated"`
		Canonical          string                          `json:"canonical,omitempty"`
		TrustCenter        string                          `json:"trust_center,omitempty"`
		SecurityContact    *trustCenterJSONSecurityContact `json:"security_contact,omitempty"`
	}
)

func NewTrustCenterJSONHandler(enabled bool) *TrustCenterJSONHandler {
	return &TrustCenterJSONHandler{enabled: enabled}
}

func (h *TrustCenterJSONHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !h.enabled {
		http.NotFound(w, r)
		return
	}

	portal := CompliancePortalFromContext(r.Context())
	if portal == nil {
		http.NotFound(w, r)
		return
	}

	baseURL := ""
	if v := CompliancePortalBaseURLFromContext(r.Context()); v != nil {
		baseURL = *v
	}

	doc, ok := buildTrustCenterJSON(portal, baseURL)
	if !ok {
		http.NotFound(w, r)
		return
	}

	body, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	_, _ = w.Write(append(body, '\n'))
}

// buildTrustCenterJSON builds the document from data the portal already
// publishes: its entity name, website, contact email and last update time.
func buildTrustCenterJSON(portal *coredata.CompliancePortal, baseURL string) (trustCenterJSONDocument, bool) {
	name := strings.TrimSpace(portal.EntityName)
	if name == "" {
		return trustCenterJSONDocument{}, false
	}

	lastUpdated := portal.UpdatedAt
	if lastUpdated.IsZero() {
		lastUpdated = time.Now()
	}

	doc := trustCenterJSONDocument{
		TrustCenterVersion: trustCenterJSONVersion,
		Organization:       trustCenterJSONOrganization{Name: name},
		LastUpdated:        lastUpdated.UTC().Format("2006-01-02"),
	}

	if portal.WebsiteURL != nil {
		if website := httpsURL(*portal.WebsiteURL); website != "" {
			doc.Organization.URL = website
		}
	}

	if origin := strings.TrimRight(httpsURL(baseURL), "/"); origin != "" {
		doc.TrustCenter = origin + "/"
		doc.Canonical = origin + TrustCenterJSONPath
	}

	if portal.Email != nil {
		if email := strings.TrimSpace(*portal.Email); email != "" {
			if addr, err := mail.ParseAddress(email); err == nil {
				doc.SecurityContact = &trustCenterJSONSecurityContact{Email: addr.Address}
			}
		}
	}

	return doc, true
}

func httpsURL(raw string) string {
	raw = strings.TrimSpace(raw)

	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return ""
	}

	if !strings.HasPrefix(raw, "https://") {
		return u.String()
	}

	return raw
}
