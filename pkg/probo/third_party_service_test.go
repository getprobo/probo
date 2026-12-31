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

package probo

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/validator"
)

var thirdPartyURLFields = []string{
	"website_url",
	"privacy_policy_url",
	"service_level_agreement_url",
	"data_processing_agreement_url",
	"business_associate_agreement_url",
	"subprocessors_list_url",
	"security_page_url",
	"trust_page_url",
	"terms_of_service_url",
	"status_page_url",
}

var invalidThirdPartyURLs = map[string]string{
	"javascript scheme":            "javascript:alert(1)",
	"mixed case javascript scheme": "JaVaScRiPt:alert(1)",
	"javascript scheme with host":  "javascript://example.com/%0aalert(1)",
	"data scheme":                  "data:text/plain,hello",
	"vbscript scheme":              "vbscript:msgbox(1)",
	"missing scheme":               "example.com",
	"port without host":            "https://:443",
	"missing host":                 "https://",
}

func requireInvalidThirdPartyURLs(t *testing.T, err error) {
	t.Helper()

	require.Error(t, err)

	validationErrors, ok := errors.AsType[validator.ValidationErrors](err)
	require.True(t, ok)
	assert.ElementsMatch(t, thirdPartyURLFields, validationErrors.Fields())

	for _, validationError := range validationErrors {
		assert.Equal(t, validator.ErrorCodeInvalidURL, validationError.Code)
	}
}

func TestCreateThirdPartyRequest_Validate_URLs(t *testing.T) {
	t.Parallel()

	newRequest := func(url *string) *CreateThirdPartyRequest {
		return &CreateThirdPartyRequest{
			OrganizationID:                gid.New(gid.NewTenantID(), coredata.OrganizationEntityType),
			Name:                          "Acme",
			WebsiteURL:                    url,
			PrivacyPolicyURL:              url,
			ServiceLevelAgreementURL:      url,
			DataProcessingAgreementURL:    url,
			BusinessAssociateAgreementURL: url,
			SubprocessorsListURL:          url,
			SecurityPageURL:               url,
			TrustPageURL:                  url,
			TermsOfServiceURL:             url,
			StatusPageURL:                 url,
		}
	}

	t.Run("accepts http and https", func(t *testing.T) {
		t.Parallel()

		assert.NoError(t, newRequest(new("http://example.com")).Validate())
		assert.NoError(t, newRequest(new("https://example.com/a?b=c#d")).Validate())
	})

	t.Run("accepts omitted urls", func(t *testing.T) {
		t.Parallel()

		assert.NoError(t, newRequest(nil).Validate())
	})

	for name, url := range invalidThirdPartyURLs {
		t.Run("rejects "+name, func(t *testing.T) {
			t.Parallel()

			requireInvalidThirdPartyURLs(t, newRequest(&url).Validate())
		})
	}
}

func TestUpdateThirdPartyRequest_Validate_URLs(t *testing.T) {
	t.Parallel()

	newRequest := func(url **string) *UpdateThirdPartyRequest {
		return &UpdateThirdPartyRequest{
			ID:                            gid.New(gid.NewTenantID(), coredata.ThirdPartyEntityType),
			WebsiteURL:                    url,
			PrivacyPolicyURL:              url,
			ServiceLevelAgreementURL:      url,
			DataProcessingAgreementURL:    url,
			BusinessAssociateAgreementURL: url,
			SubprocessorsListURL:          url,
			SecurityPageURL:               url,
			TrustPageURL:                  url,
			TermsOfServiceURL:             url,
			StatusPageURL:                 url,
		}
	}

	t.Run("accepts https", func(t *testing.T) {
		t.Parallel()

		assert.NoError(t, newRequest(new(new("https://example.com"))).Validate())
	})

	t.Run("accepts omitted and cleared urls", func(t *testing.T) {
		t.Parallel()

		var cleared *string

		assert.NoError(t, newRequest(nil).Validate())
		assert.NoError(t, newRequest(&cleared).Validate())
	})

	for name, url := range invalidThirdPartyURLs {
		t.Run("rejects "+name, func(t *testing.T) {
			t.Parallel()

			requireInvalidThirdPartyURLs(t, newRequest(new(&url)).Validate())
		})
	}
}

func TestHTTPURLOrNil(t *testing.T) {
	t.Parallel()

	t.Run("keeps http and https URLs", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, new("https://example.com/a"), httpURLOrNil(new("https://example.com/a")))
		assert.Equal(t, new("http://example.com"), httpURLOrNil(new("http://example.com")))
	})

	t.Run("drops missing values", func(t *testing.T) {
		t.Parallel()

		assert.Nil(t, httpURLOrNil(nil))
		assert.Nil(t, httpURLOrNil(new("")))
	})

	t.Run("drops URLs that are not safe text", func(t *testing.T) {
		t.Parallel()

		assert.Nil(t, httpURLOrNil(new("https://example.com/"+strings.Repeat("a", 2048))))
		assert.Nil(t, httpURLOrNil(new("https://example.com/<b>a</b>")))
	})

	for name, url := range invalidThirdPartyURLs {
		t.Run("drops "+name, func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, httpURLOrNil(&url))
		})
	}
}
