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

package coredata

import (
	"database/sql/driver"
	"encoding"
	"encoding/json"
	"fmt"
	"strings"
)

type (
	CompliancePortalNeutralPalette string
	CompliancePortalButtonStyle    string
	CompliancePortalHeaderStyle    string
	CompliancePortalRadius         string

	CompliancePortalTheme struct {
		NeutralPalette       CompliancePortalNeutralPalette `json:"neutral_palette"`
		AccentColor          *string                        `json:"accent_color,omitempty"`
		DarkAccentColor      *string                        `json:"dark_accent_color,omitempty"`
		LightBackgroundColor *string                        `json:"light_background_color,omitempty"`
		LightSurfaceColor    *string                        `json:"light_surface_color,omitempty"`
		LightTextColor       *string                        `json:"light_text_color,omitempty"`
		DarkBackgroundColor  *string                        `json:"dark_background_color,omitempty"`
		DarkSurfaceColor     *string                        `json:"dark_surface_color,omitempty"`
		DarkTextColor        *string                        `json:"dark_text_color,omitempty"`
		PrimaryButtonStyle   CompliancePortalButtonStyle    `json:"primary_button_style"`
		HeaderStyle          CompliancePortalHeaderStyle    `json:"header_style"`
		ActiveNavAccent      bool                           `json:"active_nav_accent"`
		AccentFocusRing      bool                           `json:"accent_focus_ring"`
		Radius               CompliancePortalRadius         `json:"radius"`
	}

	CompliancePortalThemePatch struct {
		NeutralPalette       *CompliancePortalNeutralPalette
		AccentColor          **string
		DarkAccentColor      **string
		LightBackgroundColor **string
		LightSurfaceColor    **string
		LightTextColor       **string
		DarkBackgroundColor  **string
		DarkSurfaceColor     **string
		DarkTextColor        **string
		PrimaryButtonStyle   *CompliancePortalButtonStyle
		HeaderStyle          *CompliancePortalHeaderStyle
		ActiveNavAccent      *bool
		AccentFocusRing      *bool
		Radius               *CompliancePortalRadius
	}
)

const (
	CompliancePortalNeutralPaletteSand  CompliancePortalNeutralPalette = "SAND"
	CompliancePortalNeutralPaletteSlate CompliancePortalNeutralPalette = "SLATE"
	CompliancePortalNeutralPaletteGray  CompliancePortalNeutralPalette = "GRAY"
	CompliancePortalNeutralPaletteZinc  CompliancePortalNeutralPalette = "ZINC"

	CompliancePortalButtonStyleDefault CompliancePortalButtonStyle = "DEFAULT"
	CompliancePortalButtonStyleAccent  CompliancePortalButtonStyle = "ACCENT"

	CompliancePortalHeaderStyleDefault  CompliancePortalHeaderStyle = "DEFAULT"
	CompliancePortalHeaderStyleBordered CompliancePortalHeaderStyle = "BORDERED"
	CompliancePortalHeaderStyleElevated CompliancePortalHeaderStyle = "ELEVATED"

	CompliancePortalRadiusDefault CompliancePortalRadius = "DEFAULT"
	CompliancePortalRadiusNone    CompliancePortalRadius = "NONE"
	CompliancePortalRadiusSmall   CompliancePortalRadius = "SMALL"
	CompliancePortalRadiusLarge   CompliancePortalRadius = "LARGE"
)

var (
	_ fmt.Stringer             = CompliancePortalNeutralPalette("")
	_ encoding.TextMarshaler   = CompliancePortalNeutralPalette("")
	_ encoding.TextUnmarshaler = (*CompliancePortalNeutralPalette)(nil)

	_ fmt.Stringer             = CompliancePortalButtonStyle("")
	_ encoding.TextMarshaler   = CompliancePortalButtonStyle("")
	_ encoding.TextUnmarshaler = (*CompliancePortalButtonStyle)(nil)

	_ fmt.Stringer             = CompliancePortalHeaderStyle("")
	_ encoding.TextMarshaler   = CompliancePortalHeaderStyle("")
	_ encoding.TextUnmarshaler = (*CompliancePortalHeaderStyle)(nil)

	_ fmt.Stringer             = CompliancePortalRadius("")
	_ encoding.TextMarshaler   = CompliancePortalRadius("")
	_ encoding.TextUnmarshaler = (*CompliancePortalRadius)(nil)
)

func CompliancePortalNeutralPalettes() []CompliancePortalNeutralPalette {
	return []CompliancePortalNeutralPalette{
		CompliancePortalNeutralPaletteSand,
		CompliancePortalNeutralPaletteSlate,
		CompliancePortalNeutralPaletteGray,
		CompliancePortalNeutralPaletteZinc,
	}
}

func (v CompliancePortalNeutralPalette) IsValid() bool {
	switch v {
	case CompliancePortalNeutralPaletteSand,
		CompliancePortalNeutralPaletteSlate,
		CompliancePortalNeutralPaletteGray,
		CompliancePortalNeutralPaletteZinc:
		return true
	}

	return false
}

func (v CompliancePortalNeutralPalette) String() string { return string(v) }

func (v CompliancePortalNeutralPalette) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *CompliancePortalNeutralPalette) UnmarshalText(text []byte) error {
	val := CompliancePortalNeutralPalette(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid CompliancePortalNeutralPalette value: %q", string(text))
	}

	*v = val
	return nil
}

func CompliancePortalButtonStyles() []CompliancePortalButtonStyle {
	return []CompliancePortalButtonStyle{
		CompliancePortalButtonStyleDefault,
		CompliancePortalButtonStyleAccent,
	}
}

func (v CompliancePortalButtonStyle) IsValid() bool {
	switch v {
	case CompliancePortalButtonStyleDefault,
		CompliancePortalButtonStyleAccent:
		return true
	}

	return false
}

func (v CompliancePortalButtonStyle) String() string { return string(v) }

func (v CompliancePortalButtonStyle) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *CompliancePortalButtonStyle) UnmarshalText(text []byte) error {
	val := CompliancePortalButtonStyle(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid CompliancePortalButtonStyle value: %q", string(text))
	}

	*v = val
	return nil
}

func CompliancePortalHeaderStyles() []CompliancePortalHeaderStyle {
	return []CompliancePortalHeaderStyle{
		CompliancePortalHeaderStyleDefault,
		CompliancePortalHeaderStyleBordered,
		CompliancePortalHeaderStyleElevated,
	}
}

func (v CompliancePortalHeaderStyle) IsValid() bool {
	switch v {
	case CompliancePortalHeaderStyleDefault,
		CompliancePortalHeaderStyleBordered,
		CompliancePortalHeaderStyleElevated:
		return true
	}

	return false
}

func (v CompliancePortalHeaderStyle) String() string { return string(v) }

func (v CompliancePortalHeaderStyle) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *CompliancePortalHeaderStyle) UnmarshalText(text []byte) error {
	val := CompliancePortalHeaderStyle(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid CompliancePortalHeaderStyle value: %q", string(text))
	}

	*v = val
	return nil
}

func CompliancePortalRadii() []CompliancePortalRadius {
	return []CompliancePortalRadius{
		CompliancePortalRadiusDefault,
		CompliancePortalRadiusNone,
		CompliancePortalRadiusSmall,
		CompliancePortalRadiusLarge,
	}
}

func (v CompliancePortalRadius) IsValid() bool {
	switch v {
	case CompliancePortalRadiusDefault,
		CompliancePortalRadiusNone,
		CompliancePortalRadiusSmall,
		CompliancePortalRadiusLarge:
		return true
	}

	return false
}

func (v CompliancePortalRadius) String() string { return string(v) }

func (v CompliancePortalRadius) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *CompliancePortalRadius) UnmarshalText(text []byte) error {
	val := CompliancePortalRadius(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid CompliancePortalRadius value: %q", string(text))
	}

	*v = val
	return nil
}

func DefaultCompliancePortalTheme() CompliancePortalTheme {
	return CompliancePortalTheme{
		NeutralPalette:     CompliancePortalNeutralPaletteSand,
		PrimaryButtonStyle: CompliancePortalButtonStyleDefault,
		HeaderStyle:        CompliancePortalHeaderStyleDefault,
		ActiveNavAccent:    false,
		AccentFocusRing:    false,
		Radius:             CompliancePortalRadiusDefault,
	}
}

func (t CompliancePortalTheme) IsDefault() bool {
	return (t.NeutralPalette == "" || t.NeutralPalette == CompliancePortalNeutralPaletteSand) &&
		t.AccentColor == nil &&
		t.DarkAccentColor == nil &&
		t.LightBackgroundColor == nil &&
		t.LightSurfaceColor == nil &&
		t.LightTextColor == nil &&
		t.DarkBackgroundColor == nil &&
		t.DarkSurfaceColor == nil &&
		t.DarkTextColor == nil &&
		(t.PrimaryButtonStyle == "" || t.PrimaryButtonStyle == CompliancePortalButtonStyleDefault) &&
		(t.HeaderStyle == "" || t.HeaderStyle == CompliancePortalHeaderStyleDefault) &&
		!t.ActiveNavAccent &&
		!t.AccentFocusRing &&
		(t.Radius == "" || t.Radius == CompliancePortalRadiusDefault)
}

func (t CompliancePortalTheme) Normalized() CompliancePortalTheme {
	if t.NeutralPalette == "" {
		t.NeutralPalette = CompliancePortalNeutralPaletteSand
	}
	if t.PrimaryButtonStyle == "" {
		t.PrimaryButtonStyle = CompliancePortalButtonStyleDefault
	}
	if t.HeaderStyle == "" {
		t.HeaderStyle = CompliancePortalHeaderStyleDefault
	}
	if t.Radius == "" {
		t.Radius = CompliancePortalRadiusDefault
	}

	return t
}

func (t CompliancePortalTheme) Value() (driver.Value, error) {
	data, err := json.Marshal(t.Normalized())
	if err != nil {
		return nil, fmt.Errorf("cannot marshal compliance portal theme: %w", err)
	}

	return data, nil
}

func (t *CompliancePortalTheme) Scan(value any) error {
	*t = DefaultCompliancePortalTheme()

	if value == nil {
		return nil
	}

	var data []byte

	switch v := value.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		return fmt.Errorf("cannot scan compliance portal theme: unsupported type %T", value)
	}

	if len(data) == 0 {
		return nil
	}

	type rawTheme struct {
		NeutralPalette       *string `json:"neutral_palette"`
		AccentColor          *string `json:"accent_color"`
		DarkAccentColor      *string `json:"dark_accent_color"`
		LightBackgroundColor *string `json:"light_background_color"`
		LightSurfaceColor    *string `json:"light_surface_color"`
		LightTextColor       *string `json:"light_text_color"`
		DarkBackgroundColor  *string `json:"dark_background_color"`
		DarkSurfaceColor     *string `json:"dark_surface_color"`
		DarkTextColor        *string `json:"dark_text_color"`
		PrimaryButtonStyle   *string `json:"primary_button_style"`
		HeaderStyle          *string `json:"header_style"`
		ActiveNavAccent      *bool   `json:"active_nav_accent"`
		AccentFocusRing      *bool   `json:"accent_focus_ring"`
		Radius               *string `json:"radius"`
	}

	var raw rawTheme
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("cannot unmarshal compliance portal theme: %w", err)
	}

	if raw.NeutralPalette != nil && *raw.NeutralPalette != "" {
		if err := t.NeutralPalette.UnmarshalText([]byte(*raw.NeutralPalette)); err != nil {
			return fmt.Errorf("cannot unmarshal compliance portal theme: %w", err)
		}
	}
	if raw.PrimaryButtonStyle != nil && *raw.PrimaryButtonStyle != "" {
		if err := t.PrimaryButtonStyle.UnmarshalText([]byte(*raw.PrimaryButtonStyle)); err != nil {
			return fmt.Errorf("cannot unmarshal compliance portal theme: %w", err)
		}
	}
	if raw.HeaderStyle != nil && *raw.HeaderStyle != "" {
		if err := t.HeaderStyle.UnmarshalText([]byte(*raw.HeaderStyle)); err != nil {
			return fmt.Errorf("cannot unmarshal compliance portal theme: %w", err)
		}
	}
	if raw.Radius != nil && *raw.Radius != "" {
		if err := t.Radius.UnmarshalText([]byte(*raw.Radius)); err != nil {
			return fmt.Errorf("cannot unmarshal compliance portal theme: %w", err)
		}
	}

	t.AccentColor = raw.AccentColor
	t.DarkAccentColor = raw.DarkAccentColor
	t.LightBackgroundColor = raw.LightBackgroundColor
	t.LightSurfaceColor = raw.LightSurfaceColor
	t.LightTextColor = raw.LightTextColor
	t.DarkBackgroundColor = raw.DarkBackgroundColor
	t.DarkSurfaceColor = raw.DarkSurfaceColor
	t.DarkTextColor = raw.DarkTextColor

	if raw.ActiveNavAccent != nil {
		t.ActiveNavAccent = *raw.ActiveNavAccent
	}
	if raw.AccentFocusRing != nil {
		t.AccentFocusRing = *raw.AccentFocusRing
	}

	return nil
}

func normalizeHexColorPtr(src **string) *string {
	if *src == nil {
		return nil
	}

	trimmed := strings.TrimSpace(**src)
	if trimmed == "" {
		return nil
	}

	lower := strings.ToLower(trimmed)
	if len(lower) == 4 && lower[0] == '#' {
		lower = "#" + string([]byte{lower[1], lower[1], lower[2], lower[2], lower[3], lower[3]})
	}

	return &lower
}

func (p CompliancePortalThemePatch) Apply(t CompliancePortalTheme) CompliancePortalTheme {
	if p.NeutralPalette != nil {
		t.NeutralPalette = *p.NeutralPalette
	}

	if p.AccentColor != nil {
		t.AccentColor = normalizeHexColorPtr(p.AccentColor)
	}

	if p.DarkAccentColor != nil {
		t.DarkAccentColor = normalizeHexColorPtr(p.DarkAccentColor)
	}

	if p.LightBackgroundColor != nil {
		t.LightBackgroundColor = normalizeHexColorPtr(p.LightBackgroundColor)
	}

	if p.LightSurfaceColor != nil {
		t.LightSurfaceColor = normalizeHexColorPtr(p.LightSurfaceColor)
	}

	if p.LightTextColor != nil {
		t.LightTextColor = normalizeHexColorPtr(p.LightTextColor)
	}

	if p.DarkBackgroundColor != nil {
		t.DarkBackgroundColor = normalizeHexColorPtr(p.DarkBackgroundColor)
	}

	if p.DarkSurfaceColor != nil {
		t.DarkSurfaceColor = normalizeHexColorPtr(p.DarkSurfaceColor)
	}

	if p.DarkTextColor != nil {
		t.DarkTextColor = normalizeHexColorPtr(p.DarkTextColor)
	}

	if p.PrimaryButtonStyle != nil {
		t.PrimaryButtonStyle = *p.PrimaryButtonStyle
	}

	if p.HeaderStyle != nil {
		t.HeaderStyle = *p.HeaderStyle
	}

	if p.ActiveNavAccent != nil {
		t.ActiveNavAccent = *p.ActiveNavAccent
	}

	if p.AccentFocusRing != nil {
		t.AccentFocusRing = *p.AccentFocusRing
	}

	if p.Radius != nil {
		t.Radius = *p.Radius
	}

	return t
}
