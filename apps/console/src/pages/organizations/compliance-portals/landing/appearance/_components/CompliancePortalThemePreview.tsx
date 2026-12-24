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

import {
  FileTextIcon,
  LockSimpleIcon,
  MoonIcon,
  ShieldCheckIcon,
  SunIcon,
} from "@phosphor-icons/react";
import { Button, Card } from "@probo/ui";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { resolvePreviewPalette, type ThemeDraft } from "../_lib/themePresets";

interface CompliancePortalThemePreviewProps {
  entityName: string;
  description: string | null;
  logoUrl: string | null;
  darkLogoUrl: string | null;
  theme: ThemeDraft;
}

export function CompliancePortalThemePreview({
  entityName,
  description,
  logoUrl,
  darkLogoUrl,
  theme,
}: CompliancePortalThemePreviewProps) {
  const { t } = useTranslation("organizations/compliance-portals");
  const [mode, setMode] = useState<"light" | "dark">("light");

  const palette = resolvePreviewPalette(theme, mode);
  const activeLogoUrl = mode === "dark" ? (darkLogoUrl ?? logoUrl) : logoUrl;

  return (
    <Card className="overflow-hidden">
      <div className="flex items-center justify-between border-b border-border-solid px-4 py-3">
        <div>
          <h3 className="text-sm font-medium">{t("appearancePage.preview.title")}</h3>
          <p className="text-xs text-txt-tertiary">{t("appearancePage.preview.description")}</p>
        </div>
        <div className="flex items-center gap-1 rounded-md border border-border-solid p-0.5">
          <Button
            type="button"
            variant={mode === "light" ? "secondary" : "quaternary"}
            aria-pressed={mode === "light"}
            onClick={() => setMode("light")}
            className="h-7 gap-1.5 px-2.5 text-xs"
          >
            <SunIcon className="size-3.5" />
            {t("appearancePage.preview.light")}
          </Button>
          <Button
            type="button"
            variant={mode === "dark" ? "secondary" : "quaternary"}
            aria-pressed={mode === "dark"}
            onClick={() => setMode("dark")}
            className="h-7 gap-1.5 px-2.5 text-xs"
          >
            <MoonIcon className="size-3.5" />
            {t("appearancePage.preview.dark")}
          </Button>
        </div>
      </div>

      <div
        className="transition-colors duration-150"
        style={{
          backgroundColor: palette.background,
          color: palette.text,
        }}
      >
        {/* Top bar */}
        <div
          className="flex items-center justify-between gap-4 px-5 py-3"
          style={{
            backgroundColor: palette.surface,
            boxShadow: palette.headerShadow,
            borderBottom: palette.headerShadow === "none" ? `1px solid ${palette.border}` : undefined,
          }}
        >
          <div className="flex items-center gap-2.5 min-w-0">
            {activeLogoUrl
              ? (
                  <img
                    src={activeLogoUrl}
                    alt={entityName}
                    className="size-7 shrink-0 rounded object-contain"
                  />
                )
              : (
                  <div
                    className="flex size-7 shrink-0 items-center justify-center text-xs font-semibold"
                    style={{
                      backgroundColor: palette.subtle,
                      color: palette.text,
                      borderRadius: palette.buttonRadius,
                    }}
                  >
                    {entityName.charAt(0).toUpperCase() || "A"}
                  </div>
                )}
            <div className="min-w-0 leading-tight">
              <div className="truncate text-xs font-semibold">{entityName}</div>
              <div className="truncate text-[11px]" style={{ color: palette.mutedText }}>
                {t("appearancePage.preview.tagline")}
              </div>
            </div>
          </div>

          <div className="flex items-center gap-1.5 text-xs">
            <span
              className="px-2.5 py-1 font-medium"
              style={{
                borderRadius: palette.buttonRadius,
                backgroundColor: theme.activeNavAccent ? palette.accentSoftBg : palette.subtle,
                color: theme.activeNavAccent ? palette.accentText : palette.text,
              }}
            >
              {t("appearancePage.preview.navDocuments")}
            </span>
            <span
              className="hidden sm:inline-block px-2.5 py-1"
              style={{ color: palette.mutedText }}
            >
              {t("appearancePage.preview.navSubprocessors")}
            </span>
            <span
              className="hidden sm:inline-block px-2.5 py-1"
              style={{ color: palette.mutedText }}
            >
              {t("appearancePage.preview.navUpdates")}
            </span>
            <button
              type="button"
              className="ml-1 inline-flex h-8 items-center gap-2 px-3 font-medium cursor-default"
              style={{
                backgroundColor: palette.buttonBg,
                color: palette.buttonText,
                borderRadius: palette.buttonRadius,
                outlineColor: theme.accentFocusRing ? palette.accent : undefined,
              }}
            >
              <LockSimpleIcon className="size-4" />
              {t("appearancePage.preview.getAccess")}
            </button>
          </div>
        </div>

        {/* Hero + cards */}
        <div className="space-y-4 p-5">
          <div className="space-y-1">
            <div className="text-base font-semibold">
              {t("appearancePage.preview.heroTitle", { entityName })}
            </div>
            <div className="text-xs max-w-xl" style={{ color: palette.mutedText }}>
              {description || t("appearancePage.preview.heroFallbackDescription")}
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div
              className="flex items-center gap-3 p-3.5"
              style={{
                backgroundColor: palette.surface,
                border: `1px solid ${palette.border}`,
                borderRadius: palette.cardRadius,
              }}
            >
              <div
                className="flex size-9 shrink-0 items-center justify-center"
                style={{
                  backgroundColor: palette.accentSoftBg,
                  color: palette.accent,
                  borderRadius: palette.buttonRadius,
                }}
              >
                <ShieldCheckIcon className="size-5" weight="duotone" />
              </div>
              <div className="min-w-0">
                <div className="text-xs font-semibold">SOC 2 Type II</div>
                <div className="text-[11px]" style={{ color: palette.mutedText }}>
                  {t("appearancePage.preview.compliantStatus")}
                </div>
              </div>
            </div>

            <div
              className="flex items-center justify-between gap-3 p-3.5"
              style={{
                backgroundColor: palette.surface,
                border: `1px solid ${palette.border}`,
                borderRadius: palette.cardRadius,
              }}
            >
              <div className="flex items-center gap-3 min-w-0">
                <div
                  className="flex size-9 shrink-0 items-center justify-center"
                  style={{
                    backgroundColor: palette.subtle,
                    color: palette.accent,
                    borderRadius: palette.buttonRadius,
                  }}
                >
                  <FileTextIcon className="size-5" weight="duotone" />
                </div>
                <div className="min-w-0">
                  <div className="truncate text-xs font-semibold">
                    {t("appearancePage.preview.sampleDocument")}
                  </div>
                  <div className="text-[11px]" style={{ color: palette.mutedText }}>
                    {t("appearancePage.preview.sampleDocumentMeta")}
                  </div>
                </div>
              </div>
              <span
                className="shrink-0 px-2 py-0.5 text-[11px] font-medium"
                style={{
                  backgroundColor: palette.accentSoftBg,
                  color: palette.accentText,
                  border: `1px solid ${palette.accentBorder}`,
                  borderRadius: palette.buttonRadius,
                }}
              >
                {t("appearancePage.preview.publicBadge")}
              </span>
            </div>
          </div>
        </div>
      </div>
    </Card>
  );
}
