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

func TestCompliancePortalTheme_ValueAndScan(t *testing.T) {
	t.Parallel()

	t.Run(
		"zero value round-trips to defaults",
		func(t *testing.T) {
			t.Parallel()

			var zero coredata.CompliancePortalTheme
			val, err := zero.Value()
			require.NoError(t, err)

			var scanned coredata.CompliancePortalTheme
			require.NoError(t, scanned.Scan(val))
			assert.Equal(t, coredata.DefaultCompliancePortalTheme(), scanned)
		},
	)

	t.Run(
		"empty JSON object scans to defaults",
		func(t *testing.T) {
			t.Parallel()

			var scanned coredata.CompliancePortalTheme
			require.NoError(t, scanned.Scan([]byte(`{}`)))
			assert.Equal(t, coredata.DefaultCompliancePortalTheme(), scanned)
		},
	)

	t.Run(
		"partial JSON and empty enum strings fall back to defaults",
		func(t *testing.T) {
			t.Parallel()

			var scanned coredata.CompliancePortalTheme
			require.NoError(
				t,
				scanned.Scan(`{"neutral_palette":"","accent_color":"#2563eb","active_nav_accent":true}`),
			)

			assert.Equal(t, coredata.CompliancePortalNeutralPaletteSand, scanned.NeutralPalette)
			assert.Equal(t, coredata.CompliancePortalButtonStyleDefault, scanned.PrimaryButtonStyle)
			assert.Equal(t, coredata.CompliancePortalHeaderStyleDefault, scanned.HeaderStyle)
			assert.Equal(t, coredata.CompliancePortalRadiusDefault, scanned.Radius)
			require.NotNil(t, scanned.AccentColor)
			assert.Equal(t, "#2563eb", *scanned.AccentColor)
			assert.True(t, scanned.ActiveNavAccent)
		},
	)

	t.Run(
		"full theme round-trips accurately",
		func(t *testing.T) {
			t.Parallel()

			input := coredata.CompliancePortalTheme{
				NeutralPalette:       coredata.CompliancePortalNeutralPaletteSlate,
				AccentColor:          new("#2563eb"),
				DarkAccentColor:      new("#609ffa"),
				LightBackgroundColor: new("#f6f8fc"),
				LightSurfaceColor:    new("#ffffff"),
				LightTextColor:       new("#101a2b"),
				DarkBackgroundColor:  new("#091323"),
				DarkSurfaceColor:     new("#101c30"),
				DarkTextColor:        new("#f1f6ff"),
				PrimaryButtonStyle:   coredata.CompliancePortalButtonStyleAccent,
				HeaderStyle:          coredata.CompliancePortalHeaderStyleElevated,
				ActiveNavAccent:      true,
				AccentFocusRing:      true,
				Radius:               coredata.CompliancePortalRadiusLarge,
			}

			val, err := input.Value()
			require.NoError(t, err)

			var scanned coredata.CompliancePortalTheme
			require.NoError(t, scanned.Scan(val))
			assert.Equal(t, input, scanned)
		},
	)

	t.Run(
		"rejects invalid enum value on scan",
		func(t *testing.T) {
			t.Parallel()

			var scanned coredata.CompliancePortalTheme
			err := scanned.Scan(`{"neutral_palette":"NEON"}`)
			require.Error(t, err)
		},
	)
}

func TestCompliancePortalThemePatch_Apply(t *testing.T) {
	t.Parallel()

	initial := coredata.CompliancePortalTheme{
		NeutralPalette:       coredata.CompliancePortalNeutralPaletteSlate,
		AccentColor:          new("#2563eb"),
		LightBackgroundColor: new("#f6f8fc"),
		DarkBackgroundColor:  new("#091323"),
		PrimaryButtonStyle:   coredata.CompliancePortalButtonStyleAccent,
		HeaderStyle:          coredata.CompliancePortalHeaderStyleBordered,
		ActiveNavAccent:      true,
		AccentFocusRing:      true,
		Radius:               coredata.CompliancePortalRadiusSmall,
	}

	var clearPtr *string
	updatedHex := new("#047857")
	patch := coredata.CompliancePortalThemePatch{
		AccentColor:         &updatedHex,
		DarkBackgroundColor: &clearPtr,
	}

	got := patch.Apply(initial)
	assert.Equal(t, coredata.CompliancePortalNeutralPaletteSlate, got.NeutralPalette)
	require.NotNil(t, got.AccentColor)
	assert.Equal(t, "#047857", *got.AccentColor)
	require.NotNil(t, got.LightBackgroundColor)
	assert.Equal(t, "#f6f8fc", *got.LightBackgroundColor)
	assert.Nil(t, got.DarkBackgroundColor)
	assert.Equal(t, coredata.CompliancePortalButtonStyleAccent, got.PrimaryButtonStyle)
	assert.True(t, got.ActiveNavAccent)
}

func TestCompliancePortalThemePatch_ApplyNormalizesHexColors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  *string
	}{
		{name: "expands shorthand", input: "#ABC", want: new("#aabbcc")},
		{name: "lowercases", input: "#2563EB", want: new("#2563eb")},
		{name: "trims whitespace", input: "  #047857\t", want: new("#047857")},
		{name: "expands trimmed shorthand", input: " #FfF ", want: new("#ffffff")},
		{name: "whitespace only clears", input: "   ", want: nil},
		{name: "empty clears", input: "", want: nil},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				initial := coredata.DefaultCompliancePortalTheme()
				initial.AccentColor = new("#111111")

				value := new(tt.input)
				patch := coredata.CompliancePortalThemePatch{AccentColor: &value}

				got := patch.Apply(initial)
				if tt.want == nil {
					assert.Nil(t, got.AccentColor)
					return
				}

				require.NotNil(t, got.AccentColor)
				assert.Equal(t, *tt.want, *got.AccentColor)
			},
		)
	}
}
