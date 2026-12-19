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

package coredata_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
)

func TestCookieBannerCapabilities_Scan(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                  string
		value                 any
		wantResourceReporting bool
		wantTCF               bool
		wantCorsless          bool
	}{
		{"null column", nil, true, false, false},
		{"empty bytes", []byte{}, true, false, false},
		{"object without the key", []byte(`{}`), true, false, false},
		{"unrelated key only", []byte(`{"future_capability": true}`), true, false, false},
		{"explicit true", []byte(`{"resource_reporting": true}`), true, false, false},
		{"explicit false", []byte(`{"resource_reporting": false}`), false, false, false},
		{"string payload", `{"resource_reporting": false}`, false, false, false},
		{"explicit tcf true", []byte(`{"tcf": true}`), true, true, false},
		{"explicit tcf false", []byte(`{"tcf": false}`), true, false, false},
		{"explicit corsless true", []byte(`{"corsless": true}`), true, false, true},
		{"explicit corsless false", []byte(`{"corsless": false}`), true, false, false},
		{"both set", []byte(`{"resource_reporting": false, "tcf": true}`), false, true, false},
		{"all set", []byte(`{"resource_reporting": false, "tcf": true, "corsless": true}`), false, true, true},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				var capabilities coredata.CookieBannerCapabilities
				require.NoError(t, capabilities.Scan(tt.value))
				assert.Equal(t, tt.wantResourceReporting, capabilities.ResourceReporting)
				assert.Equal(t, tt.wantTCF, capabilities.TCF)
				assert.Equal(t, tt.wantCorsless, capabilities.Corsless)
			},
		)
	}
}

func TestCookieBannerCapabilities_ScanUnsupportedType(t *testing.T) {
	t.Parallel()

	var capabilities coredata.CookieBannerCapabilities
	require.Error(t, capabilities.Scan(42))
}

func TestCookieBannerCapabilitiesPatch_Apply(t *testing.T) {
	t.Parallel()

	t.Run(
		"nil member keeps the current value",
		func(t *testing.T) {
			t.Parallel()

			current := coredata.CookieBannerCapabilities{ResourceReporting: true}
			patch := coredata.CookieBannerCapabilitiesPatch{}

			assert.Equal(t, current, patch.Apply(current))
		},
	)

	t.Run(
		"set member overrides the current value",
		func(t *testing.T) {
			t.Parallel()

			current := coredata.CookieBannerCapabilities{ResourceReporting: true}
			patch := coredata.CookieBannerCapabilitiesPatch{ResourceReporting: new(false)}

			assert.False(t, patch.Apply(current).ResourceReporting)
		},
	)

	t.Run(
		"resource reporting patch preserves tcf and corsless",
		func(t *testing.T) {
			t.Parallel()

			current := coredata.CookieBannerCapabilities{ResourceReporting: true, TCF: true, Corsless: true}
			patch := coredata.CookieBannerCapabilitiesPatch{ResourceReporting: new(false)}
			got := patch.Apply(current)

			assert.False(t, got.ResourceReporting)
			assert.True(t, got.TCF)
			assert.True(t, got.Corsless)
		},
	)
}

func TestCompliancePortalCapabilities_Scan(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name               string
		value              any
		wantRightsRequests bool
		wantControls       bool
	}{
		{"null column", nil, true, false},
		{"object without keys", []byte(`{}`), true, false},
		{"explicit false rights_requests", []byte(`{"rights_requests": false}`), false, false},
		{"explicit true controls", []byte(`{"controls": true}`), true, true},
		{"both explicit", []byte(`{"rights_requests": false, "controls": true}`), false, true},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				var capabilities coredata.CompliancePortalCapabilities
				require.NoError(t, capabilities.Scan(tt.value))
				assert.Equal(t, tt.wantRightsRequests, capabilities.RightsRequests)
				assert.Equal(t, tt.wantControls, capabilities.Controls)
			},
		)
	}
}

func TestCompliancePortalCapabilitiesPatch_Apply(t *testing.T) {
	t.Parallel()

	current := coredata.CompliancePortalCapabilities{RightsRequests: true, Controls: false}

	assert.Equal(
		t,
		current,
		coredata.CompliancePortalCapabilitiesPatch{}.Apply(current),
	)
	assert.Equal(
		t,
		coredata.CompliancePortalCapabilities{RightsRequests: false, Controls: false},
		coredata.CompliancePortalCapabilitiesPatch{RightsRequests: new(false)}.Apply(current),
	)
	assert.Equal(
		t,
		coredata.CompliancePortalCapabilities{RightsRequests: true, Controls: true},
		coredata.CompliancePortalCapabilitiesPatch{Controls: new(true)}.Apply(current),
	)
	assert.Equal(
		t,
		coredata.CompliancePortalCapabilities{RightsRequests: true, Controls: false},
		coredata.CompliancePortalCapabilitiesPatch{Controls: new(false)}.Apply(
			coredata.CompliancePortalCapabilities{RightsRequests: true, Controls: true},
		),
	)
}
