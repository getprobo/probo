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

package visitor

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"go.probo.inc/probo/pkg/coredata"
)

type (
	rgb struct {
		r, g, b uint8
	}

	neutralScale struct {
		steps     [12]string
		alphaBase rgb
	}
)

var (
	alphaPercentages = [12]int{2, 4, 7, 11, 15, 20, 28, 42, 60, 70, 80, 96}

	// Curated 12-step neutral scales matching Radix UI semantics (step 1 surface,
	// step 2 app background, steps 3-5 UI fills, 6-8 borders, 9-10 solid, 11-12 text).
	lightNeutralPalettes = map[coredata.CompliancePortalNeutralPalette]neutralScale{
		coredata.CompliancePortalNeutralPaletteSand: {
			steps: [12]string{
				"#fdfdfc", "#f9f9f8", "#f1f0ef", "#e9e8e6", "#e2e1de", "#dad9d6",
				"#cfceca", "#bcbbb5", "#8d8d86", "#82827c", "#63635e", "#21201c",
			},
			alphaBase: rgb{33, 32, 28},
		},
		coredata.CompliancePortalNeutralPaletteSlate: {
			steps: [12]string{
				"#ffffff", "#f6f8fc", "#eef3fa", "#e3ebf6", "#d7e3f3", "#ccd9eb",
				"#b6c7df", "#8fa6c4", "#647b9c", "#516987", "#465d79", "#101a2b",
			},
			alphaBase: rgb{15, 43, 84},
		},
		coredata.CompliancePortalNeutralPaletteGray: {
			steps: [12]string{
				"#fcfcfc", "#f9f9f9", "#f0f0f0", "#e8e8e8", "#e0e0e0", "#d9d9d9",
				"#cecece", "#bbbbbb", "#8d8d8d", "#838383", "#646464", "#202020",
			},
			alphaBase: rgb{0, 0, 0},
		},
		coredata.CompliancePortalNeutralPaletteZinc: {
			steps: [12]string{
				"#ffffff", "#f8f9fa", "#f1f3f5", "#e9ecef", "#dee2e6", "#ced4da",
				"#adb5bd", "#868e96", "#6c757d", "#5c646c", "#495057", "#18181b",
			},
			alphaBase: rgb{24, 24, 27},
		},
	}

	darkNeutralPalettes = map[coredata.CompliancePortalNeutralPalette]neutralScale{
		coredata.CompliancePortalNeutralPaletteSand: {
			steps: [12]string{
				"#111110", "#191918", "#222221", "#2a2a28", "#31312e", "#3b3a37",
				"#494844", "#62605b", "#6f6d66", "#7c7b74", "#b5b3ad", "#eeeeec",
			},
			alphaBase: rgb{238, 238, 236},
		},
		coredata.CompliancePortalNeutralPaletteSlate: {
			steps: [12]string{
				"#101c30", "#091323", "#172740", "#1e3351", "#243e61", "#2d486a",
				"#39577d", "#547299", "#7595bb", "#8caad0", "#b3c6e0", "#f1f6ff",
			},
			alphaBase: rgb{166, 202, 255},
		},
		coredata.CompliancePortalNeutralPaletteGray: {
			steps: [12]string{
				"#111111", "#191919", "#222222", "#2a2a2a", "#313131", "#3a3a3a",
				"#484848", "#606060", "#6e6e6e", "#7b7b7b", "#b4b4b4", "#eeeeee",
			},
			alphaBase: rgb{255, 255, 255},
		},
		coredata.CompliancePortalNeutralPaletteZinc: {
			steps: [12]string{
				"#141417", "#0c0c0f", "#1e1e23", "#27272d", "#303038", "#3d3d47",
				"#4e4e5a", "#696977", "#858594", "#9898a6", "#c4c4cf", "#f4f4f6",
			},
			alphaBase: rgb{244, 244, 246},
		},
	}

	lightNeutralMixWeights = [12]float64{
		0.00, 0.03, 0.06, 0.11, 0.16, 0.21, 0.30, 0.45, 0.62, 0.70, 0.78, 1.00,
	}

	darkNeutralMixWeights = [12]float64{
		0.05, 0.00, 0.09, 0.14, 0.19, 0.24, 0.32, 0.44, 0.56, 0.65, 0.79, 1.00,
	}

	lightAccentTintWeights = [8]float64{
		0.04, 0.08, 0.16, 0.24, 0.33, 0.45, 0.60, 0.78,
	}

	darkAccentTintWeights = [8]float64{
		0.06, 0.11, 0.18, 0.25, 0.33, 0.43, 0.56, 0.74,
	}
)

// RenderThemeCSS compiles a portal's structured theme settings and optional
// custom CSS into a stylesheet served after the portal's base CSS. It returns
// an empty string when no visual customizations are configured.
func RenderThemeCSS(theme coredata.CompliancePortalTheme, customCSS *string) string {
	trimmedCustom := ""
	if customCSS != nil {
		trimmedCustom = strings.TrimSpace(*customCSS)
	}

	if theme.IsDefault() && trimmedCustom == "" {
		return ""
	}

	var b strings.Builder

	palette := theme.NeutralPalette
	if palette == "" {
		palette = coredata.CompliancePortalNeutralPaletteSand
	}

	hasLightNeutral := palette != coredata.CompliancePortalNeutralPaletteSand ||
		theme.LightBackgroundColor != nil ||
		theme.LightSurfaceColor != nil ||
		theme.LightTextColor != nil

	hasDarkNeutral := palette != coredata.CompliancePortalNeutralPaletteSand ||
		theme.DarkBackgroundColor != nil ||
		theme.DarkSurfaceColor != nil ||
		theme.DarkTextColor != nil

	lightScale := resolveNeutralScale(
		lightNeutralPalettes[palette],
		theme.LightSurfaceColor,
		theme.LightBackgroundColor,
		theme.LightTextColor,
		lightNeutralMixWeights,
	)
	darkScale := resolveNeutralScale(
		darkNeutralPalettes[palette],
		theme.DarkSurfaceColor,
		theme.DarkBackgroundColor,
		theme.DarkTextColor,
		darkNeutralMixWeights,
	)

	var (
		lightAccent    [12]string
		darkAccent     [12]string
		hasLightAccent bool
		hasDarkAccent  bool
	)

	if theme.AccentColor != nil {
		if accentRGB, ok := parseHexColor(*theme.AccentColor); ok {
			surfaceRGB, _ := parseHexColor(lightScale.steps[0])
			lightAccent = buildLightAccentScale(accentRGB, surfaceRGB)
			hasLightAccent = true

			darkSurfaceRGB, _ := parseHexColor(darkScale.steps[1])
			darkBase := deriveDarkAccent(accentRGB)
			if theme.DarkAccentColor != nil {
				if overrideRGB, ok := parseHexColor(*theme.DarkAccentColor); ok {
					darkBase = overrideRGB
				}
			}
			darkAccent = buildDarkAccentScale(darkBase, darkSurfaceRGB)
			hasDarkAccent = true
		}
	} else if theme.DarkAccentColor != nil {
		if overrideRGB, ok := parseHexColor(*theme.DarkAccentColor); ok {
			darkSurfaceRGB, _ := parseHexColor(darkScale.steps[1])
			darkAccent = buildDarkAccentScale(overrideRGB, darkSurfaceRGB)
			hasDarkAccent = true
		}
	}

	hasRadius := theme.Radius != "" && theme.Radius != coredata.CompliancePortalRadiusDefault

	if hasLightNeutral || hasLightAccent || hasRadius {
		b.WriteString(":root, .light, .light-theme {\n")

		if hasLightNeutral {
			writeNeutralVars(&b, lightScale)
		}

		if hasLightAccent {
			writeAccentVars(&b, lightAccent)
		}

		if hasRadius {
			writeRadiusVars(&b, theme.Radius)
		}

		b.WriteString("}\n")
	}

	if hasDarkNeutral || hasDarkAccent {
		b.WriteString(":root.dark, .dark, .dark-theme {\n")

		if hasDarkNeutral {
			writeNeutralVars(&b, darkScale)
		}

		if hasDarkAccent {
			writeAccentVars(&b, darkAccent)
		}

		b.WriteString("}\n")
	}

	switch theme.HeaderStyle {
	case coredata.CompliancePortalHeaderStyleBordered:
		b.WriteString("header { box-shadow: 0 1px 0 var(--sand-4); }\n")
	case coredata.CompliancePortalHeaderStyleElevated:
		b.WriteString("header { box-shadow: 0 2px 12px var(--sand-a4); }\n")
	}

	if theme.PrimaryButtonStyle == coredata.CompliancePortalButtonStyleAccent {
		lightButtonText := "#ffffff"
		if hasLightAccent {
			if accentRGB, ok := parseHexColor(lightAccent[8]); ok {
				lightButtonText = contrastInk(accentRGB)
			}
		}

		fmt.Fprintf(
			&b,
			"[data-portal-primary-cta] { background: var(--gold-9); color: %s; }\n",
			lightButtonText,
		)
		b.WriteString("[data-portal-primary-cta]:hover { background: var(--gold-10); }\n")

		if hasDarkAccent {
			if darkRGB, ok := parseHexColor(darkAccent[8]); ok {
				darkButtonText := contrastInk(darkRGB)
				if darkButtonText != lightButtonText {
					fmt.Fprintf(
						&b,
						":root.dark [data-portal-primary-cta], .dark [data-portal-primary-cta] { color: %s; }\n",
						darkButtonText,
					)
				}
			}
		}
	}

	if theme.ActiveNavAccent {
		b.WriteString("[data-portal-nav-link][aria-current=\"page\"] { color: var(--gold-11); background: var(--gold-3); }\n")
	}

	if theme.AccentFocusRing {
		b.WriteString(":focus-visible { outline-color: var(--gold-9); --tw-ring-color: var(--gold-9); }\n")
	}

	if trimmedCustom != "" {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(*customCSS)
		if !strings.HasSuffix(*customCSS, "\n") {
			b.WriteByte('\n')
		}
	}

	return b.String()
}

func resolveNeutralScale(
	base neutralScale,
	surfaceOverride *string,
	bgOverride *string,
	textOverride *string,
	weights [12]float64,
) neutralScale {
	if surfaceOverride == nil && bgOverride == nil && textOverride == nil {
		return base
	}

	surfaceRGB, _ := parseHexColor(base.steps[0])
	bgRGB, _ := parseHexColor(base.steps[1])
	textRGB, _ := parseHexColor(base.steps[11])

	if surfaceOverride != nil {
		if parsed, ok := parseHexColor(*surfaceOverride); ok {
			surfaceRGB = parsed
		}
	}

	if bgOverride != nil {
		if parsed, ok := parseHexColor(*bgOverride); ok {
			bgRGB = parsed
		}
	}

	if textOverride != nil {
		if parsed, ok := parseHexColor(*textOverride); ok {
			textRGB = parsed
		}
	}

	out := neutralScale{
		alphaBase: textRGB,
	}
	out.steps[0] = formatHexColor(surfaceRGB)
	out.steps[1] = formatHexColor(bgRGB)
	out.steps[11] = formatHexColor(textRGB)

	for i := 2; i <= 10; i++ {
		out.steps[i] = formatHexColor(mixRGB(bgRGB, textRGB, weights[i]))
	}

	return out
}

func buildLightAccentScale(accent rgb, surface rgb) [12]string {
	var steps [12]string

	for i := range 8 {
		steps[i] = formatHexColor(mixRGB(surface, accent, lightAccentTintWeights[i]))
	}

	steps[8] = formatHexColor(accent)
	steps[9] = formatHexColor(mixRGB(accent, rgb{0, 0, 0}, 0.14))
	steps[10] = formatHexColor(mixRGB(accent, rgb{0, 0, 0}, 0.18))
	steps[11] = formatHexColor(mixRGB(accent, rgb{0, 0, 0}, 0.54))

	return steps
}

func buildDarkAccentScale(accent rgb, darkBg rgb) [12]string {
	var steps [12]string

	for i := range 8 {
		steps[i] = formatHexColor(mixRGB(darkBg, accent, darkAccentTintWeights[i]))
	}

	steps[8] = formatHexColor(accent)
	steps[9] = formatHexColor(mixRGB(accent, rgb{255, 255, 255}, 0.16))
	steps[10] = formatHexColor(mixRGB(accent, rgb{255, 255, 255}, 0.32))
	steps[11] = formatHexColor(mixRGB(accent, rgb{255, 255, 255}, 0.76))

	return steps
}

// deriveDarkAccent lifts a light-mode accent color so it stays legible against
// dark surfaces without blowing out saturation.
func deriveDarkAccent(c rgb) rgb {
	h, s, l := rgbToHSL(c)
	if l < 0.62 {
		l = 0.62 + (0.62-l)*0.22
	}
	if l > 0.74 {
		l = 0.74
	}
	if s > 0.92 {
		s = 0.92
	}

	return hslToRGB(h, s, l)
}

func writeNeutralVars(b *strings.Builder, scale neutralScale) {
	for i, hex := range scale.steps {
		fmt.Fprintf(b, "  --sand-%d: %s;\n", i+1, hex)
	}

	for i, pct := range alphaPercentages {
		fmt.Fprintf(
			b,
			"  --sand-a%d: rgb(%d %d %d / %d%%);\n",
			i+1,
			scale.alphaBase.r,
			scale.alphaBase.g,
			scale.alphaBase.b,
			pct,
		)
	}
}

func writeAccentVars(b *strings.Builder, steps [12]string) {
	for i, hex := range steps {
		fmt.Fprintf(b, "  --gold-%d: %s;\n", i+1, hex)
	}
}

func writeRadiusVars(b *strings.Builder, radius coredata.CompliancePortalRadius) {
	var values [6]string

	switch radius {
	case coredata.CompliancePortalRadiusNone:
		values = [6]string{"0px", "0px", "0px", "0px", "0px", "0px"}
	case coredata.CompliancePortalRadiusSmall:
		values = [6]string{"0.125rem", "0.1875rem", "0.25rem", "0.375rem", "0.5rem", "0.75rem"}
	case coredata.CompliancePortalRadiusLarge:
		values = [6]string{"0.25rem", "0.375rem", "0.5rem", "0.75rem", "1rem", "1.5rem"}
	default:
		return
	}

	for i, v := range values {
		fmt.Fprintf(b, "  --radius-%d: %s;\n", i+1, v)
	}
}

func parseHexColor(raw string) (rgb, bool) {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "#") {
		return rgb{}, false
	}

	hexPart := s[1:]
	if len(hexPart) == 3 {
		hexPart = string([]byte{
			hexPart[0], hexPart[0],
			hexPart[1], hexPart[1],
			hexPart[2], hexPart[2],
		})
	}

	if len(hexPart) != 6 {
		return rgb{}, false
	}

	r, err := strconv.ParseUint(hexPart[0:2], 16, 8)
	if err != nil {
		return rgb{}, false
	}

	g, err := strconv.ParseUint(hexPart[2:4], 16, 8)
	if err != nil {
		return rgb{}, false
	}

	bl, err := strconv.ParseUint(hexPart[4:6], 16, 8)
	if err != nil {
		return rgb{}, false
	}

	return rgb{r: uint8(r), g: uint8(g), b: uint8(bl)}, true
}

func formatHexColor(c rgb) string {
	return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b)
}

func mixRGB(a, b rgb, t float64) rgb {
	lerp := func(x, y uint8) uint8 {
		v := math.Round(float64(x)*(1-t) + float64(y)*t)
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}

		return uint8(v)
	}

	return rgb{
		r: lerp(a.r, b.r),
		g: lerp(a.g, b.g),
		b: lerp(a.b, b.b),
	}
}

func relativeLuminance(c rgb) float64 {
	linearize := func(channel uint8) float64 {
		v := float64(channel) / 255.0
		if v <= 0.03928 {
			return v / 12.92
		}

		return math.Pow((v+0.055)/1.055, 2.4)
	}

	return 0.2126*linearize(c.r) + 0.7152*linearize(c.g) + 0.0722*linearize(c.b)
}

func contrastRatio(a, b rgb) float64 {
	l1 := relativeLuminance(a)
	l2 := relativeLuminance(b)
	if l2 > l1 {
		l1, l2 = l2, l1
	}

	return (l1 + 0.05) / (l2 + 0.05)
}

// minTextContrast is the WCAG AA contrast ratio for normal-size text.
const minTextContrast = 4.5

// contrastInk picks the brand ink (near-black or white) with the higher
// contrast against bg. Mid-luminance backgrounds can leave both brand inks
// below WCAG AA, so it falls back to pure black, which always reaches 4.5:1
// wherever white does not.
func contrastInk(bg rgb) string {
	darkInk := rgb{r: 0x09, g: 0x0d, b: 0x16}
	lightInk := rgb{r: 0xff, g: 0xff, b: 0xff}

	darkRatio := contrastRatio(bg, darkInk)
	lightRatio := contrastRatio(bg, lightInk)

	if lightRatio > darkRatio {
		return "#ffffff"
	}
	if darkRatio < minTextContrast {
		return "#000000"
	}

	return "#090d16"
}

func rgbToHSL(c rgb) (float64, float64, float64) {
	r := float64(c.r) / 255.0
	g := float64(c.g) / 255.0
	b := float64(c.b) / 255.0

	maxVal := math.Max(r, math.Max(g, b))
	minVal := math.Min(r, math.Min(g, b))
	l := (maxVal + minVal) / 2.0

	if maxVal == minVal {
		return 0, 0, l
	}

	d := maxVal - minVal

	var s float64
	if l > 0.5 {
		s = d / (2.0 - maxVal - minVal)
	} else {
		s = d / (maxVal + minVal)
	}

	var h float64
	switch maxVal {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}

	h /= 6.0

	return h, s, l
}

func hslToRGB(h, s, l float64) rgb {
	if s == 0 {
		v := uint8(math.Round(l * 255))
		return rgb{r: v, g: v, b: v}
	}

	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}

	p := 2*l - q

	hueToChannel := func(t float64) uint8 {
		if t < 0 {
			t += 1
		}
		if t > 1 {
			t -= 1
		}

		var v float64
		switch {
		case t < 1.0/6.0:
			v = p + (q-p)*6*t
		case t < 0.5:
			v = q
		case t < 2.0/3.0:
			v = p + (q-p)*(2.0/3.0-t)*6
		default:
			v = p
		}

		return uint8(math.Round(v * 255))
	}

	return rgb{
		r: hueToChannel(h + 1.0/3.0),
		g: hueToChannel(h),
		b: hueToChannel(h - 1.0/3.0),
	}
}
