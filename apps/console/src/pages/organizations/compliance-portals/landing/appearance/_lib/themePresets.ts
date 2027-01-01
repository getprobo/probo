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

export type NeutralPalette = "SAND" | "SLATE" | "GRAY" | "ZINC";
export type ButtonStyle = "DEFAULT" | "ACCENT";
export type HeaderStyle = "DEFAULT" | "BORDERED" | "ELEVATED";
export type CornerRadius = "DEFAULT" | "NONE" | "SMALL" | "LARGE";

export interface ThemeDraft {
  neutralPalette: NeutralPalette;
  accentColor: string | null;
  darkAccentColor: string | null;
  lightBackgroundColor: string | null;
  lightSurfaceColor: string | null;
  lightTextColor: string | null;
  darkBackgroundColor: string | null;
  darkSurfaceColor: string | null;
  darkTextColor: string | null;
  primaryButtonStyle: ButtonStyle;
  headerStyle: HeaderStyle;
  activeNavAccent: boolean;
  accentFocusRing: boolean;
  radius: CornerRadius;
}

export interface ThemePreset {
  id: string;
  swatchLight: string;
  swatchDark: string;
  swatchAccent: string;
  theme: ThemeDraft;
}

export const DEFAULT_THEME_DRAFT: ThemeDraft = {
  neutralPalette: "SAND",
  accentColor: null,
  darkAccentColor: null,
  lightBackgroundColor: null,
  lightSurfaceColor: null,
  lightTextColor: null,
  darkBackgroundColor: null,
  darkSurfaceColor: null,
  darkTextColor: null,
  primaryButtonStyle: "DEFAULT",
  headerStyle: "DEFAULT",
  activeNavAccent: false,
  accentFocusRing: false,
  radius: "DEFAULT",
};

export const THEME_PRESETS: ThemePreset[] = [
  {
    id: "proboDefault",
    swatchLight: "#f9f9f8",
    swatchDark: "#191918",
    swatchAccent: "#978365",
    theme: { ...DEFAULT_THEME_DRAFT },
  },
  {
    id: "slateBlue",
    swatchLight: "#f6f8fc",
    swatchDark: "#091323",
    swatchAccent: "#2563eb",
    theme: {
      ...DEFAULT_THEME_DRAFT,
      neutralPalette: "SLATE",
      accentColor: "#2563eb",
      darkAccentColor: "#609ffa",
      primaryButtonStyle: "ACCENT",
      headerStyle: "BORDERED",
      activeNavAccent: true,
      accentFocusRing: true,
    },
  },
  {
    id: "midnightIndigo",
    swatchLight: "#f8f9fa",
    swatchDark: "#0c0c0f",
    swatchAccent: "#4f46e5",
    theme: {
      ...DEFAULT_THEME_DRAFT,
      neutralPalette: "ZINC",
      accentColor: "#4f46e5",
      darkAccentColor: "#818cf8",
      primaryButtonStyle: "ACCENT",
      headerStyle: "ELEVATED",
      activeNavAccent: true,
      accentFocusRing: true,
    },
  },
  {
    id: "emeraldTrust",
    swatchLight: "#f6f8fc",
    swatchDark: "#091323",
    swatchAccent: "#047857",
    theme: {
      ...DEFAULT_THEME_DRAFT,
      neutralPalette: "SLATE",
      accentColor: "#047857",
      darkAccentColor: "#34d399",
      primaryButtonStyle: "ACCENT",
      headerStyle: "BORDERED",
      activeNavAccent: true,
      accentFocusRing: true,
    },
  },
  {
    id: "monochrome",
    swatchLight: "#f9f9f9",
    swatchDark: "#191919",
    swatchAccent: "#18181b",
    theme: {
      ...DEFAULT_THEME_DRAFT,
      neutralPalette: "GRAY",
      accentColor: "#18181b",
      darkAccentColor: "#e4e4e7",
      primaryButtonStyle: "DEFAULT",
      headerStyle: "BORDERED",
      activeNavAccent: false,
      accentFocusRing: true,
      radius: "SMALL",
    },
  },
];

export interface NeutralPaletteDefaults {
  lightBackground: string;
  lightSurface: string;
  lightText: string;
  darkBackground: string;
  darkSurface: string;
  darkText: string;
}

const NEUTRAL_PALETTE_DEFAULTS: Record<NeutralPalette, NeutralPaletteDefaults> = {
  SAND: {
    lightBackground: "#f9f9f8",
    lightSurface: "#fdfdfc",
    lightText: "#21201c",
    darkBackground: "#191918",
    darkSurface: "#111110",
    darkText: "#eeeeec",
  },
  SLATE: {
    lightBackground: "#f6f8fc",
    lightSurface: "#ffffff",
    lightText: "#101a2b",
    darkBackground: "#091323",
    darkSurface: "#101c30",
    darkText: "#f1f6ff",
  },
  GRAY: {
    lightBackground: "#f9f9f9",
    lightSurface: "#fcfcfc",
    lightText: "#202020",
    darkBackground: "#191919",
    darkSurface: "#111111",
    darkText: "#eeeeee",
  },
  ZINC: {
    lightBackground: "#f8f9fa",
    lightSurface: "#ffffff",
    lightText: "#18181b",
    darkBackground: "#0c0c0f",
    darkSurface: "#141417",
    darkText: "#f4f4f6",
  },
};

export function getNeutralPaletteDefaults(palette: NeutralPalette): NeutralPaletteDefaults {
  return NEUTRAL_PALETTE_DEFAULTS[palette];
}

interface RGB {
  r: number;
  g: number;
  b: number;
}

interface NeutralPaletteScale {
  steps: readonly string[];
  alphaBase: RGB;
}

const LIGHT_NEUTRAL_SCALES: Record<NeutralPalette, NeutralPaletteScale> = {
  SAND: {
    steps: [
      "#fdfdfc", "#f9f9f8", "#f1f0ef", "#e9e8e6", "#e2e1de", "#dad9d6",
      "#cfceca", "#bcbbb5", "#8d8d86", "#82827c", "#63635e", "#21201c",
    ],
    alphaBase: { r: 33, g: 32, b: 28 },
  },
  SLATE: {
    steps: [
      "#ffffff", "#f6f8fc", "#eef3fa", "#e3ebf6", "#d7e3f3", "#ccd9eb",
      "#b6c7df", "#8fa6c4", "#647b9c", "#516987", "#465d79", "#101a2b",
    ],
    alphaBase: { r: 15, g: 43, b: 84 },
  },
  GRAY: {
    steps: [
      "#fcfcfc", "#f9f9f9", "#f0f0f0", "#e8e8e8", "#e0e0e0", "#d9d9d9",
      "#cecece", "#bbbbbb", "#8d8d8d", "#838383", "#646464", "#202020",
    ],
    alphaBase: { r: 0, g: 0, b: 0 },
  },
  ZINC: {
    steps: [
      "#ffffff", "#f8f9fa", "#f1f3f5", "#e9ecef", "#dee2e6", "#ced4da",
      "#adb5bd", "#868e96", "#6c757d", "#5c646c", "#495057", "#18181b",
    ],
    alphaBase: { r: 24, g: 24, b: 27 },
  },
};

const DARK_NEUTRAL_SCALES: Record<NeutralPalette, NeutralPaletteScale> = {
  SAND: {
    steps: [
      "#111110", "#191918", "#222221", "#2a2a28", "#31312e", "#3b3a37",
      "#494844", "#62605b", "#6f6d66", "#7c7b74", "#b5b3ad", "#eeeeec",
    ],
    alphaBase: { r: 238, g: 238, b: 236 },
  },
  SLATE: {
    steps: [
      "#101c30", "#091323", "#172740", "#1e3351", "#243e61", "#2d486a",
      "#39577d", "#547299", "#7595bb", "#8caad0", "#b3c6e0", "#f1f6ff",
    ],
    alphaBase: { r: 166, g: 202, b: 255 },
  },
  GRAY: {
    steps: [
      "#111111", "#191919", "#222222", "#2a2a2a", "#313131", "#3a3a3a",
      "#484848", "#606060", "#6e6e6e", "#7b7b7b", "#b4b4b4", "#eeeeee",
    ],
    alphaBase: { r: 255, g: 255, b: 255 },
  },
  ZINC: {
    steps: [
      "#141417", "#0c0c0f", "#1e1e23", "#27272d", "#303038", "#3d3d47",
      "#4e4e5a", "#696977", "#858594", "#9898a6", "#c4c4cf", "#f4f4f6",
    ],
    alphaBase: { r: 244, g: 244, b: 246 },
  },
};

const DEFAULT_LIGHT_GOLD = [
  "#fdfdfc", "#faf9f2", "#f2f0e7", "#eae6db", "#e1dccf", "#d8d0bf",
  "#cbbda4", "#b8a383", "#978365", "#8c7a5e", "#71624b", "#3b352b",
] as const;

const DEFAULT_DARK_GOLD = [
  "#121211", "#1b1a17", "#24231f", "#2d2b26", "#38352e", "#444036",
  "#574f40", "#696256", "#978365", "#a39073", "#cbb99f", "#e8e2d9",
] as const;

const LIGHT_MIX_WEIGHTS = [0, 0.03, 0.06, 0.11, 0.16, 0.21, 0.30, 0.45, 0.62, 0.70, 0.78, 1];
const DARK_MIX_WEIGHTS = [0.05, 0, 0.09, 0.14, 0.19, 0.24, 0.32, 0.44, 0.56, 0.65, 0.79, 1];
const LIGHT_ACCENT_WEIGHTS = [0.04, 0.08, 0.16, 0.24, 0.33, 0.45, 0.60, 0.78];
const DARK_ACCENT_WEIGHTS = [0.06, 0.11, 0.18, 0.25, 0.33, 0.43, 0.56, 0.74];

export function isValidHexColor(value: string): boolean {
  return /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(value.trim());
}

function parseHex(raw: string): RGB | null {
  const s = raw.trim();
  if (!s.startsWith("#")) return null;
  let hex = s.slice(1);
  if (hex.length === 3) {
    hex = `${hex[0]}${hex[0]}${hex[1]}${hex[1]}${hex[2]}${hex[2]}`;
  }
  if (hex.length !== 6) return null;
  const r = Number.parseInt(hex.slice(0, 2), 16);
  const g = Number.parseInt(hex.slice(2, 4), 16);
  const b = Number.parseInt(hex.slice(4, 6), 16);
  if (Number.isNaN(r) || Number.isNaN(g) || Number.isNaN(b)) return null;
  return { r, g, b };
}

function formatHex(c: RGB): string {
  const hex = (n: number) => Math.max(0, Math.min(255, Math.round(n))).toString(16).padStart(2, "0");
  return `#${hex(c.r)}${hex(c.g)}${hex(c.b)}`;
}

function mixRGB(a: RGB, b: RGB, t: number): RGB {
  return {
    r: Math.round(a.r * (1 - t) + b.r * t),
    g: Math.round(a.g * (1 - t) + b.g * t),
    b: Math.round(a.b * (1 - t) + b.b * t),
  };
}

function rgbToHSL(c: RGB): [number, number, number] {
  const r = c.r / 255;
  const g = c.g / 255;
  const b = c.b / 255;
  const max = Math.max(r, g, b);
  const min = Math.min(r, g, b);
  const l = (max + min) / 2;
  if (max === min) return [0, 0, l];
  const d = max - min;
  const s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
  let h: number;
  if (max === r) h = (g - b) / d + (g < b ? 6 : 0);
  else if (max === g) h = (b - r) / d + 2;
  else h = (r - g) / d + 4;
  return [h / 6, s, l];
}

function hslToRGB(h: number, s: number, l: number): RGB {
  if (s === 0) {
    const v = Math.round(l * 255);
    return { r: v, g: v, b: v };
  }
  const q = l < 0.5 ? l * (1 + s) : l + s - l * s;
  const p = 2 * l - q;
  const hue = (tRaw: number) => {
    let t = tRaw;
    if (t < 0) t += 1;
    if (t > 1) t -= 1;
    let v = p;
    if (t < 1 / 6) v = p + (q - p) * 6 * t;
    else if (t < 1 / 2) v = q;
    else if (t < 2 / 3) v = p + (q - p) * (2 / 3 - t) * 6;
    return Math.round(v * 255);
  };
  return { r: hue(h + 1 / 3), g: hue(h), b: hue(h - 1 / 3) };
}

export function deriveDarkAccentHex(lightHex: string): string {
  const c = parseHex(lightHex);
  if (!c) return "#609ffa";
  const [h, sRaw, lRaw] = rgbToHSL(c);
  let l = lRaw;
  if (l < 0.62) l = 0.62 + (0.62 - l) * 0.22;
  if (l > 0.74) l = 0.74;
  const s = Math.min(sRaw, 0.92);
  return formatHex(hslToRGB(h, s, l));
}

function relativeLuminance(c: RGB): number {
  const lin = (ch: number) => {
    const v = ch / 255;
    return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * lin(c.r) + 0.7152 * lin(c.g) + 0.0722 * lin(c.b);
}

function contrastRatio(a: RGB, b: RGB): number {
  const l1 = relativeLuminance(a);
  const l2 = relativeLuminance(b);
  return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
}

// Mirrors contrastInk in pkg/complianceportal/visitor/theme_css.go: when
// neither brand ink reaches WCAG AA (4.5:1), fall back to pure black.
function contrastInk(c: RGB): string {
  const darkInk: RGB = { r: 0x09, g: 0x0d, b: 0x16 };
  const lightInk: RGB = { r: 0xff, g: 0xff, b: 0xff };
  const darkRatio = contrastRatio(c, darkInk);
  const lightRatio = contrastRatio(c, lightInk);
  if (lightRatio > darkRatio) return "#ffffff";
  return darkRatio < 4.5 ? "#000000" : "#090d16";
}

function resolveNeutral(
  base: NeutralPaletteScale,
  surface: string | null,
  bg: string | null,
  text: string | null,
  weights: number[],
): string[] {
  if (!surface && !bg && !text) {
    return [...base.steps];
  }
  const sRGB = (surface && isValidHexColor(surface) ? parseHex(surface) : null) || parseHex(base.steps[0])!;
  const bRGB = (bg && isValidHexColor(bg) ? parseHex(bg) : null) || parseHex(base.steps[1])!;
  const tRGB = (text && isValidHexColor(text) ? parseHex(text) : null) || parseHex(base.steps[11])!;

  const steps = Array.from({ length: 12 }, (_, i) => {
    if (i === 0) return formatHex(sRGB);
    if (i === 1) return formatHex(bRGB);
    if (i === 11) return formatHex(tRGB);
    return formatHex(mixRGB(bRGB, tRGB, weights[i]));
  });
  return steps;
}

function buildLightAccent(accentHex: string, surfaceHex: string): string[] {
  const accent = parseHex(accentHex);
  const surface = parseHex(surfaceHex);
  if (!accent || !surface) return [...DEFAULT_LIGHT_GOLD];

  const steps = LIGHT_ACCENT_WEIGHTS.map(w => formatHex(mixRGB(surface, accent, w)));
  steps.push(
    formatHex(accent),
    formatHex(mixRGB(accent, { r: 0, g: 0, b: 0 }, 0.14)),
    formatHex(mixRGB(accent, { r: 0, g: 0, b: 0 }, 0.18)),
    formatHex(mixRGB(accent, { r: 0, g: 0, b: 0 }, 0.54)),
  );
  return steps;
}

function buildDarkAccent(accentHex: string, darkBgHex: string): string[] {
  const accent = parseHex(accentHex);
  const darkBg = parseHex(darkBgHex);
  if (!accent || !darkBg) return [...DEFAULT_DARK_GOLD];

  const steps = DARK_ACCENT_WEIGHTS.map(w => formatHex(mixRGB(darkBg, accent, w)));
  steps.push(
    formatHex(accent),
    formatHex(mixRGB(accent, { r: 255, g: 255, b: 255 }, 0.16)),
    formatHex(mixRGB(accent, { r: 255, g: 255, b: 255 }, 0.32)),
    formatHex(mixRGB(accent, { r: 255, g: 255, b: 255 }, 0.76)),
  );
  return steps;
}

export interface PreviewPalette {
  surface: string;
  background: string;
  subtle: string;
  border: string;
  mutedText: string;
  text: string;
  accentSoftBg: string;
  accentBorder: string;
  accent: string;
  accentHover: string;
  accentText: string;
  buttonBg: string;
  buttonText: string;
  headerShadow: string;
  cardRadius: string;
  buttonRadius: string;
}

export function resolvePreviewPalette(theme: ThemeDraft, mode: "light" | "dark"): PreviewPalette {
  const neutralBase = mode === "light"
    ? LIGHT_NEUTRAL_SCALES[theme.neutralPalette]
    : DARK_NEUTRAL_SCALES[theme.neutralPalette];

  const sand = mode === "light"
    ? resolveNeutral(
        neutralBase,
        theme.lightSurfaceColor,
        theme.lightBackgroundColor,
        theme.lightTextColor,
        LIGHT_MIX_WEIGHTS,
      )
    : resolveNeutral(
        neutralBase,
        theme.darkSurfaceColor,
        theme.darkBackgroundColor,
        theme.darkTextColor,
        DARK_MIX_WEIGHTS,
      );

  let gold: string[];
  let hasCustomAccent: boolean;
  if (mode === "light") {
    hasCustomAccent = !!theme.accentColor && isValidHexColor(theme.accentColor);
    gold = hasCustomAccent
      ? buildLightAccent(theme.accentColor!, sand[0])
      : [...DEFAULT_LIGHT_GOLD];
  } else {
    const darkHex = theme.darkAccentColor && isValidHexColor(theme.darkAccentColor)
      ? theme.darkAccentColor
      : theme.accentColor && isValidHexColor(theme.accentColor)
        ? deriveDarkAccentHex(theme.accentColor)
        : null;
    hasCustomAccent = darkHex !== null;
    gold = darkHex ? buildDarkAccent(darkHex, sand[1]) : [...DEFAULT_DARK_GOLD];
  }

  // Mirrors the published stylesheet: an ACCENT button without a custom
  // accent for this mode keeps the default white ink.
  const isAccentButton = theme.primaryButtonStyle === "ACCENT";
  const buttonBg = isAccentButton ? gold[8] : sand[11];
  const buttonText = isAccentButton && !hasCustomAccent
    ? "#ffffff"
    : contrastInk(parseHex(buttonBg)!);

  let headerShadow = "none";
  if (theme.headerStyle === "BORDERED") {
    headerShadow = `0 1px 0 ${sand[3]}`;
  } else if (theme.headerStyle === "ELEVATED") {
    // Mirrors var(--sand-a4) in the published stylesheet: the alpha base is
    // the resolved text color once any neutral override is set.
    const hasNeutralOverride = mode === "light"
      ? !!(theme.lightSurfaceColor || theme.lightBackgroundColor || theme.lightTextColor)
      : !!(theme.darkSurfaceColor || theme.darkBackgroundColor || theme.darkTextColor);
    const alpha = hasNeutralOverride ? parseHex(sand[11])! : neutralBase.alphaBase;
    headerShadow = `0 2px 12px rgb(${alpha.r} ${alpha.g} ${alpha.b} / 11%)`;
  }

  let cardRadius = "12px";
  let buttonRadius = "4px";
  if (theme.radius === "NONE") {
    cardRadius = "0px";
    buttonRadius = "0px";
  } else if (theme.radius === "SMALL") {
    cardRadius = "8px";
    buttonRadius = "3px";
  } else if (theme.radius === "LARGE") {
    cardRadius = "16px";
    buttonRadius = "6px";
  }

  return {
    surface: sand[0],
    background: sand[1],
    subtle: sand[2],
    border: sand[4],
    mutedText: sand[10],
    text: sand[11],
    accentSoftBg: gold[2],
    accentBorder: gold[5],
    accent: gold[8],
    accentHover: gold[9],
    accentText: gold[10],
    buttonBg,
    buttonText,
    headerShadow,
    cardRadius,
    buttonRadius,
  };
}

export function themesEqual(a: ThemeDraft, b: ThemeDraft): boolean {
  return (
    a.neutralPalette === b.neutralPalette
    && (a.accentColor ?? null) === (b.accentColor ?? null)
    && (a.darkAccentColor ?? null) === (b.darkAccentColor ?? null)
    && (a.lightBackgroundColor ?? null) === (b.lightBackgroundColor ?? null)
    && (a.lightSurfaceColor ?? null) === (b.lightSurfaceColor ?? null)
    && (a.lightTextColor ?? null) === (b.lightTextColor ?? null)
    && (a.darkBackgroundColor ?? null) === (b.darkBackgroundColor ?? null)
    && (a.darkSurfaceColor ?? null) === (b.darkSurfaceColor ?? null)
    && (a.darkTextColor ?? null) === (b.darkTextColor ?? null)
    && a.primaryButtonStyle === b.primaryButtonStyle
    && a.headerStyle === b.headerStyle
    && a.activeNavAccent === b.activeNavAccent
    && a.accentFocusRing === b.accentFocusRing
    && a.radius === b.radius
  );
}
