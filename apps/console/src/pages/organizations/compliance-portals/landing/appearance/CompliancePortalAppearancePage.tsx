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

import { ArrowCounterClockwiseIcon, CheckIcon } from "@phosphor-icons/react";
import { Button, Card, Label, Textarea, Toggle } from "@probo/ui";
import { type FormEvent, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { type PreloadedQuery, usePreloadedQuery } from "react-relay";
import { graphql } from "relay-runtime";

import type {
  CompliancePortalAppearancePageMutation,
  CompliancePortalThemeInput,
  UpdateCompliancePortalInput,
} from "#/__generated__/core/CompliancePortalAppearancePageMutation.graphql";
import type { CompliancePortalAppearancePageQuery } from "#/__generated__/core/CompliancePortalAppearancePageQuery.graphql";
import { useMutation } from "#/lib/relay/useMutation";

import { CompliancePortalColorField } from "./_components/CompliancePortalColorField";
import { CompliancePortalThemePreview } from "./_components/CompliancePortalThemePreview";
import {
  type ButtonStyle,
  type CornerRadius,
  DEFAULT_THEME_DRAFT,
  deriveDarkAccentHex,
  getNeutralPaletteDefaults,
  type HeaderStyle,
  isValidHexColor,
  THEME_PRESETS,
  type ThemeDraft,
  themesEqual,
} from "./_lib/themePresets";

export const compliancePortalAppearancePageQuery = graphql`
  query CompliancePortalAppearancePageQuery($compliancePortalId: ID!) {
    compliancePortal: node(id: $compliancePortalId) {
      __typename
      ... on CompliancePortal {
        id
        entityName
        description
        logo {
          downloadUrl
        }
        darkLogo {
          downloadUrl
        }
        theme {
          neutralPalette
          accentColor
          darkAccentColor
          lightBackgroundColor
          lightSurfaceColor
          lightTextColor
          darkBackgroundColor
          darkSurfaceColor
          darkTextColor
          primaryButtonStyle
          headerStyle
          activeNavAccent
          accentFocusRing
          radius
        }
        customCss
        canUpdate: permission(action: "compliance-portal:portal:update")
      }
    }
  }
`;

const updateAppearanceMutation = graphql`
  mutation CompliancePortalAppearancePageMutation($input: UpdateCompliancePortalInput!) {
    updateCompliancePortal(input: $input) {
      compliancePortal {
        id
        theme {
          neutralPalette
          accentColor
          darkAccentColor
          lightBackgroundColor
          lightSurfaceColor
          lightTextColor
          darkBackgroundColor
          darkSurfaceColor
          darkTextColor
          primaryButtonStyle
          headerStyle
          activeNavAccent
          accentFocusRing
          radius
        }
        customCss
      }
    }
  }
`;

const maxCustomCSSBytes = 65536;
const utf8Encoder = new TextEncoder();

const BUTTON_STYLES: readonly ButtonStyle[] = ["DEFAULT", "ACCENT"];
const HEADER_STYLES: readonly HeaderStyle[] = ["DEFAULT", "BORDERED", "ELEVATED"];
const CORNER_RADII: readonly CornerRadius[] = ["DEFAULT", "NONE", "SMALL", "LARGE"];

interface CompliancePortalAppearancePageProps {
  queryRef: PreloadedQuery<CompliancePortalAppearancePageQuery>;
}

function hasInvalidColors(theme: ThemeDraft): boolean {
  const fields = [
    theme.accentColor,
    theme.darkAccentColor,
    theme.lightBackgroundColor,
    theme.lightSurfaceColor,
    theme.lightTextColor,
    theme.darkBackgroundColor,
    theme.darkSurfaceColor,
    theme.darkTextColor,
  ];
  return fields.some(value => value !== null && value.trim().length > 0 && !isValidHexColor(value));
}

function normalizeColor(value: string | null): string | null {
  if (value === null) return null;
  const trimmed = value.trim();
  return trimmed.length > 0 ? trimmed.toLowerCase() : null;
}

export function CompliancePortalAppearancePage({ queryRef }: CompliancePortalAppearancePageProps) {
  const { t, i18n } = useTranslation("organizations/compliance-portals");
  const customCSSId = useId();

  const { compliancePortal } = usePreloadedQuery<CompliancePortalAppearancePageQuery>(
    compliancePortalAppearancePageQuery,
    queryRef,
  );
  if (compliancePortal.__typename !== "CompliancePortal") {
    throw new Error("invalid type for node");
  }

  const savedTheme: ThemeDraft = {
    neutralPalette: compliancePortal.theme.neutralPalette,
    accentColor: compliancePortal.theme.accentColor ?? null,
    darkAccentColor: compliancePortal.theme.darkAccentColor ?? null,
    lightBackgroundColor: compliancePortal.theme.lightBackgroundColor ?? null,
    lightSurfaceColor: compliancePortal.theme.lightSurfaceColor ?? null,
    lightTextColor: compliancePortal.theme.lightTextColor ?? null,
    darkBackgroundColor: compliancePortal.theme.darkBackgroundColor ?? null,
    darkSurfaceColor: compliancePortal.theme.darkSurfaceColor ?? null,
    darkTextColor: compliancePortal.theme.darkTextColor ?? null,
    primaryButtonStyle: compliancePortal.theme.primaryButtonStyle,
    headerStyle: compliancePortal.theme.headerStyle,
    activeNavAccent: compliancePortal.theme.activeNavAccent,
    accentFocusRing: compliancePortal.theme.accentFocusRing,
    radius: compliancePortal.theme.radius,
  };
  const savedCustomCSS = compliancePortal.customCss ?? "";

  const [themeDraft, setThemeDraft] = useState<ThemeDraft | null>(null);
  const [customCSSDraft, setCustomCSSDraft] = useState<string | null>(null);
  const [showSurfaceOverrides, setShowSurfaceOverrides] = useState<boolean>(
    () =>
      savedTheme.lightBackgroundColor !== null
      || savedTheme.lightSurfaceColor !== null
      || savedTheme.lightTextColor !== null
      || savedTheme.darkBackgroundColor !== null
      || savedTheme.darkSurfaceColor !== null
      || savedTheme.darkTextColor !== null,
  );

  const currentTheme = themeDraft ?? savedTheme;
  const currentCustomCSS = customCSSDraft ?? savedCustomCSS;

  const isDirty
    = (themeDraft !== null && !themesEqual(themeDraft, savedTheme))
      || (customCSSDraft !== null && customCSSDraft !== savedCustomCSS);
  const isDefaultState = themesEqual(currentTheme, DEFAULT_THEME_DRAFT) && currentCustomCSS.trim().length === 0;
  const invalidColors = hasInvalidColors(currentTheme);
  const customCSSByteLength = utf8Encoder.encode(currentCustomCSS).length;
  const customCSSTooLong = customCSSByteLength > maxCustomCSSBytes;
  const matchedPreset = THEME_PRESETS.find(preset => themesEqual(currentTheme, preset.theme));

  const [updateAppearance, isUpdating] = useMutation<CompliancePortalAppearancePageMutation>(
    updateAppearanceMutation,
    {
      successMessage: t("appearancePage.messages.updated"),
      errorToast: t("appearancePage.errors.update"),
    },
  );

  const canUpdate = compliancePortal.canUpdate;
  const numberFormat = new Intl.NumberFormat(i18n.language);

  const updateTheme = (patch: Partial<ThemeDraft>) => {
    setThemeDraft(prev => ({
      ...(prev ?? savedTheme),
      ...patch,
    }));
  };

  const handleSave = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!canUpdate || !isDirty || isUpdating || invalidColors || customCSSTooLong) {
      return;
    }

    const themePatch: CompliancePortalThemeInput = {};
    if (currentTheme.neutralPalette !== savedTheme.neutralPalette) {
      themePatch.neutralPalette = currentTheme.neutralPalette;
    }
    if (normalizeColor(currentTheme.accentColor) !== normalizeColor(savedTheme.accentColor)) {
      themePatch.accentColor = normalizeColor(currentTheme.accentColor);
    }
    if (normalizeColor(currentTheme.darkAccentColor) !== normalizeColor(savedTheme.darkAccentColor)) {
      themePatch.darkAccentColor = normalizeColor(currentTheme.darkAccentColor);
    }
    if (normalizeColor(currentTheme.lightBackgroundColor) !== normalizeColor(savedTheme.lightBackgroundColor)) {
      themePatch.lightBackgroundColor = normalizeColor(currentTheme.lightBackgroundColor);
    }
    if (normalizeColor(currentTheme.lightSurfaceColor) !== normalizeColor(savedTheme.lightSurfaceColor)) {
      themePatch.lightSurfaceColor = normalizeColor(currentTheme.lightSurfaceColor);
    }
    if (normalizeColor(currentTheme.lightTextColor) !== normalizeColor(savedTheme.lightTextColor)) {
      themePatch.lightTextColor = normalizeColor(currentTheme.lightTextColor);
    }
    if (normalizeColor(currentTheme.darkBackgroundColor) !== normalizeColor(savedTheme.darkBackgroundColor)) {
      themePatch.darkBackgroundColor = normalizeColor(currentTheme.darkBackgroundColor);
    }
    if (normalizeColor(currentTheme.darkSurfaceColor) !== normalizeColor(savedTheme.darkSurfaceColor)) {
      themePatch.darkSurfaceColor = normalizeColor(currentTheme.darkSurfaceColor);
    }
    if (normalizeColor(currentTheme.darkTextColor) !== normalizeColor(savedTheme.darkTextColor)) {
      themePatch.darkTextColor = normalizeColor(currentTheme.darkTextColor);
    }
    if (currentTheme.primaryButtonStyle !== savedTheme.primaryButtonStyle) {
      themePatch.primaryButtonStyle = currentTheme.primaryButtonStyle;
    }
    if (currentTheme.headerStyle !== savedTheme.headerStyle) {
      themePatch.headerStyle = currentTheme.headerStyle;
    }
    if (currentTheme.activeNavAccent !== savedTheme.activeNavAccent) {
      themePatch.activeNavAccent = currentTheme.activeNavAccent;
    }
    if (currentTheme.accentFocusRing !== savedTheme.accentFocusRing) {
      themePatch.accentFocusRing = currentTheme.accentFocusRing;
    }
    if (currentTheme.radius !== savedTheme.radius) {
      themePatch.radius = currentTheme.radius;
    }

    const nextCustomCSS = currentCustomCSS.trim().length > 0 ? currentCustomCSS : null;
    const prevCustomCSS = savedCustomCSS.trim().length > 0 ? savedCustomCSS : null;

    const input: UpdateCompliancePortalInput = {
      compliancePortalId: compliancePortal.id,
    };
    if (Object.keys(themePatch).length > 0) {
      input.theme = themePatch;
    }
    if (nextCustomCSS !== prevCustomCSS) {
      input.customCss = nextCustomCSS;
    }
    if (input.theme === undefined && input.customCss === undefined) {
      // The draft only differs from the saved theme by normalization
      // (case, whitespace), so there is nothing to persist.
      setThemeDraft(null);
      setCustomCSSDraft(null);
      return;
    }

    void updateAppearance({
      variables: { input },
      onCompleted: () => {
        setThemeDraft(null);
        setCustomCSSDraft(null);
      },
    });
  };

  const handleResetToDefault = () => {
    if (!canUpdate || isUpdating) return;
    setThemeDraft({ ...DEFAULT_THEME_DRAFT });
    setCustomCSSDraft("");
  };

  const handleDiscard = () => {
    setThemeDraft(null);
    setCustomCSSDraft(null);
  };

  const darkAccentFallback = currentTheme.accentColor && isValidHexColor(currentTheme.accentColor)
    ? deriveDarkAccentHex(currentTheme.accentColor)
    : "#978365";
  const neutralDefaults = getNeutralPaletteDefaults(currentTheme.neutralPalette);

  const handleAccentColorChange = (next: string | null) => {
    const matchedPreset = THEME_PRESETS.find(
      preset =>
        normalizeColor(preset.theme.accentColor) === normalizeColor(currentTheme.accentColor)
        && normalizeColor(preset.theme.darkAccentColor) === normalizeColor(currentTheme.darkAccentColor),
    );
    updateTheme({
      accentColor: next,
      ...(matchedPreset ? { darkAccentColor: null } : {}),
    });
  };

  return (
    <form onSubmit={handleSave} className="space-y-8">
      {/* Live interactive preview */}
      <CompliancePortalThemePreview
        entityName={compliancePortal.entityName}
        description={compliancePortal.description ?? null}
        logoUrl={compliancePortal.logo?.downloadUrl ?? null}
        darkLogoUrl={compliancePortal.darkLogo?.downloadUrl ?? null}
        theme={currentTheme}
      />

      {/* Action bar */}
      {canUpdate && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border-solid bg-surface-secondary px-4 py-3">
          <p className="text-sm text-txt-secondary">
            {isDirty
              ? t("appearancePage.unsavedChanges")
              : t("appearancePage.savedHint")}
          </p>
          <div className="flex items-center gap-2">
            {!isDefaultState && (
              <Button
                type="button"
                variant="secondary"
                onClick={handleResetToDefault}
                disabled={isUpdating}
                className="gap-1.5"
              >
                <ArrowCounterClockwiseIcon className="size-4" />
                {t("appearancePage.actions.resetDefault")}
              </Button>
            )}
            {isDirty && (
              <Button
                type="button"
                variant="secondary"
                onClick={handleDiscard}
                disabled={isUpdating}
              >
                {t("appearancePage.actions.discard")}
              </Button>
            )}
            <Button
              type="submit"
              disabled={!isDirty || isUpdating || invalidColors || customCSSTooLong}
            >
              {isUpdating
                ? t("appearancePage.actions.saving")
                : t("appearancePage.actions.save")}
            </Button>
          </div>
        </div>
      )}

      {/* Theme & Color Overrides */}
      <section className="space-y-4">
        <div className="flex items-start justify-between gap-4">
          <div>
            <h2 className="text-base font-medium">{t("appearancePage.theme.title")}</h2>
            <p className="text-sm text-txt-tertiary">{t("appearancePage.theme.description")}</p>
          </div>
          {!matchedPreset && (
            <span className="shrink-0 rounded-md border border-border-solid bg-surface-secondary px-2 py-0.5 text-xs font-medium text-txt-secondary">
              {t("appearancePage.theme.customized")}
            </span>
          )}
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
          {THEME_PRESETS.map((preset) => {
            const isSelected = themesEqual(currentTheme, preset.theme);
            return (
              <button
                key={preset.id}
                type="button"
                aria-pressed={isSelected}
                disabled={!canUpdate || isUpdating}
                onClick={() => setThemeDraft({ ...preset.theme })}
                className={`flex flex-col gap-3 rounded-lg border p-3 text-left transition-colors disabled:cursor-not-allowed disabled:opacity-60 ${
                  isSelected
                    ? "border-border-active bg-surface-secondary ring-1 ring-border-active"
                    : "border-border-solid bg-level-1 hover:bg-surface-secondary"
                }`}
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-1.5">
                    <span
                      className="size-5 rounded-full border border-black/15"
                      style={{ backgroundColor: preset.swatchLight }}
                    />
                    <span
                      className="size-5 rounded-full border border-black/15"
                      style={{ backgroundColor: preset.swatchDark }}
                    />
                    <span
                      className="size-5 rounded-full border border-black/15"
                      style={{ backgroundColor: preset.swatchAccent }}
                    />
                  </div>
                  {isSelected && <CheckIcon className="size-4 text-txt-primary" weight="bold" />}
                </div>
                <div className="text-xs font-medium text-txt-primary">
                  {t(`appearancePage.presets.items.${preset.id}`)}
                </div>
              </button>
            );
          })}
        </div>

        <Card padded className="space-y-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <CompliancePortalColorField
              label={t("appearancePage.colors.accentColor.label")}
              description={t("appearancePage.colors.accentColor.description")}
              value={currentTheme.accentColor}
              fallbackHex="#978365"
              disabled={!canUpdate || isUpdating}
              onChange={handleAccentColorChange}
              resetLabel={t("appearancePage.colors.auto")}
              invalidMessage={t("appearancePage.colors.invalidHex", { example: "#978365" })}
            />

            <CompliancePortalColorField
              label={t("appearancePage.colors.darkAccentColor.label")}
              description={t("appearancePage.colors.darkAccentColor.description")}
              value={currentTheme.darkAccentColor}
              fallbackHex={darkAccentFallback}
              disabled={!canUpdate || isUpdating}
              onChange={next => updateTheme({ darkAccentColor: next })}
              resetLabel={t("appearancePage.colors.auto")}
              invalidMessage={t("appearancePage.colors.invalidHex", { example: darkAccentFallback })}
            />
          </div>

          <div className="border-t border-border-solid pt-4 space-y-4">
            <div className="flex items-center justify-between gap-4">
              <div>
                <div className="text-sm font-medium">{t("appearancePage.surfaces.customOverridesTitle")}</div>
                <p className="text-xs text-txt-tertiary">{t("appearancePage.surfaces.customOverridesDescription")}</p>
              </div>
              <Button
                type="button"
                variant="secondary"
                onClick={() => setShowSurfaceOverrides(prev => !prev)}
              >
                {showSurfaceOverrides
                  ? t("appearancePage.surfaces.hideOverrides")
                  : t("appearancePage.surfaces.showOverrides")}
              </Button>
            </div>

            {showSurfaceOverrides && (
              <div className="space-y-5 pt-2">
                <div className="space-y-3">
                  <div className="text-xs font-semibold uppercase tracking-wide text-txt-tertiary">
                    {t("appearancePage.preview.light")}
                  </div>
                  <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                    <CompliancePortalColorField
                      label={t("appearancePage.surfaces.background")}
                      value={currentTheme.lightBackgroundColor}
                      fallbackHex={neutralDefaults.lightBackground}
                      disabled={!canUpdate || isUpdating}
                      onChange={next => updateTheme({ lightBackgroundColor: next })}
                      resetLabel={t("appearancePage.colors.auto")}
                      invalidMessage={t("appearancePage.colors.invalidHex", { example: neutralDefaults.lightBackground })}
                    />
                    <CompliancePortalColorField
                      label={t("appearancePage.surfaces.surface")}
                      value={currentTheme.lightSurfaceColor}
                      fallbackHex={neutralDefaults.lightSurface}
                      disabled={!canUpdate || isUpdating}
                      onChange={next => updateTheme({ lightSurfaceColor: next })}
                      resetLabel={t("appearancePage.colors.auto")}
                      invalidMessage={t("appearancePage.colors.invalidHex", { example: neutralDefaults.lightSurface })}
                    />
                    <CompliancePortalColorField
                      label={t("appearancePage.surfaces.text")}
                      value={currentTheme.lightTextColor}
                      fallbackHex={neutralDefaults.lightText}
                      disabled={!canUpdate || isUpdating}
                      onChange={next => updateTheme({ lightTextColor: next })}
                      resetLabel={t("appearancePage.colors.auto")}
                      invalidMessage={t("appearancePage.colors.invalidHex", { example: neutralDefaults.lightText })}
                    />
                  </div>
                </div>

                <div className="space-y-3">
                  <div className="text-xs font-semibold uppercase tracking-wide text-txt-tertiary">
                    {t("appearancePage.preview.dark")}
                  </div>
                  <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                    <CompliancePortalColorField
                      label={t("appearancePage.surfaces.background")}
                      value={currentTheme.darkBackgroundColor}
                      fallbackHex={neutralDefaults.darkBackground}
                      disabled={!canUpdate || isUpdating}
                      onChange={next => updateTheme({ darkBackgroundColor: next })}
                      resetLabel={t("appearancePage.colors.auto")}
                      invalidMessage={t("appearancePage.colors.invalidHex", { example: neutralDefaults.darkBackground })}
                    />
                    <CompliancePortalColorField
                      label={t("appearancePage.surfaces.surface")}
                      value={currentTheme.darkSurfaceColor}
                      fallbackHex={neutralDefaults.darkSurface}
                      disabled={!canUpdate || isUpdating}
                      onChange={next => updateTheme({ darkSurfaceColor: next })}
                      resetLabel={t("appearancePage.colors.auto")}
                      invalidMessage={t("appearancePage.colors.invalidHex", { example: neutralDefaults.darkSurface })}
                    />
                    <CompliancePortalColorField
                      label={t("appearancePage.surfaces.text")}
                      value={currentTheme.darkTextColor}
                      fallbackHex={neutralDefaults.darkText}
                      disabled={!canUpdate || isUpdating}
                      onChange={next => updateTheme({ darkTextColor: next })}
                      resetLabel={t("appearancePage.colors.auto")}
                      invalidMessage={t("appearancePage.colors.invalidHex", { example: neutralDefaults.darkText })}
                    />
                  </div>
                </div>
              </div>
            )}
          </div>
        </Card>
      </section>

      {/* Header, Navigation & Controls */}
      <section className="space-y-4">
        <div>
          <h2 className="text-base font-medium">{t("appearancePage.components.title")}</h2>
          <p className="text-sm text-txt-tertiary">{t("appearancePage.components.description")}</p>
        </div>

        <Card padded className="space-y-6">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div className="space-y-2">
              <Label>{t("appearancePage.components.primaryButtonStyle.label")}</Label>
              <div className="flex flex-wrap gap-2">
                {BUTTON_STYLES.map((style) => {
                  const selected = currentTheme.primaryButtonStyle === style;
                  return (
                    <button
                      key={style}
                      type="button"
                      aria-pressed={selected}
                      disabled={!canUpdate || isUpdating}
                      onClick={() => updateTheme({ primaryButtonStyle: style })}
                      className={`inline-flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-60 ${
                        selected
                          ? "border-border-active bg-surface-secondary text-txt-primary ring-1 ring-border-active"
                          : "border-border-solid bg-level-1 text-txt-secondary hover:bg-surface-secondary hover:text-txt-primary"
                      }`}
                    >
                      {selected && <CheckIcon className="size-3.5" weight="bold" />}
                      {t(`appearancePage.components.primaryButtonStyle.options.${style}`)}
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="space-y-2">
              <Label>{t("appearancePage.components.headerStyle.label")}</Label>
              <div className="flex flex-wrap gap-2">
                {HEADER_STYLES.map((style) => {
                  const selected = currentTheme.headerStyle === style;
                  return (
                    <button
                      key={style}
                      type="button"
                      aria-pressed={selected}
                      disabled={!canUpdate || isUpdating}
                      onClick={() => updateTheme({ headerStyle: style })}
                      className={`inline-flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-60 ${
                        selected
                          ? "border-border-active bg-surface-secondary text-txt-primary ring-1 ring-border-active"
                          : "border-border-solid bg-level-1 text-txt-secondary hover:bg-surface-secondary hover:text-txt-primary"
                      }`}
                    >
                      {selected && <CheckIcon className="size-3.5" weight="bold" />}
                      {t(`appearancePage.components.headerStyle.options.${style}`)}
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="space-y-2">
              <Label>{t("appearancePage.components.radius.label")}</Label>
              <div className="flex flex-wrap gap-2">
                {CORNER_RADII.map((radius) => {
                  const selected = currentTheme.radius === radius;
                  return (
                    <button
                      key={radius}
                      type="button"
                      aria-pressed={selected}
                      disabled={!canUpdate || isUpdating}
                      onClick={() => updateTheme({ radius })}
                      className={`inline-flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-60 ${
                        selected
                          ? "border-border-active bg-surface-secondary text-txt-primary ring-1 ring-border-active"
                          : "border-border-solid bg-level-1 text-txt-secondary hover:bg-surface-secondary hover:text-txt-primary"
                      }`}
                    >
                      {selected && <CheckIcon className="size-3.5" weight="bold" />}
                      {t(`appearancePage.components.radius.options.${radius}`)}
                    </button>
                  );
                })}
              </div>
            </div>
          </div>

          <div className="border-t border-border-solid pt-4 space-y-4">
            <div className="flex items-center justify-between gap-4">
              <div>
                <div className="text-sm font-medium">{t("appearancePage.components.activeNavAccent.label")}</div>
                <p className="text-xs text-txt-tertiary">{t("appearancePage.components.activeNavAccent.description")}</p>
              </div>
              <Toggle
                checked={currentTheme.activeNavAccent}
                onChange={checked => updateTheme({ activeNavAccent: checked })}
                disabled={!canUpdate || isUpdating}
                aria-label={t("appearancePage.components.activeNavAccent.label")}
              />
            </div>

            <div className="flex items-center justify-between gap-4">
              <div>
                <div className="text-sm font-medium">{t("appearancePage.components.accentFocusRing.label")}</div>
                <p className="text-xs text-txt-tertiary">{t("appearancePage.components.accentFocusRing.description")}</p>
              </div>
              <Toggle
                checked={currentTheme.accentFocusRing}
                onChange={checked => updateTheme({ accentFocusRing: checked })}
                disabled={!canUpdate || isUpdating}
                aria-label={t("appearancePage.components.accentFocusRing.label")}
              />
            </div>
          </div>
        </Card>
      </section>

      {/* Advanced: Custom CSS */}
      <section className="space-y-4">
        <div>
          <h2 className="text-base font-medium">{t("appearancePage.customCss.title")}</h2>
          <p className="text-sm text-txt-tertiary">{t("appearancePage.customCss.description")}</p>
        </div>

        <Card padded className="space-y-2">
          <Label htmlFor={customCSSId}>{t("appearancePage.customCss.fieldLabel")}</Label>
          <Textarea
            id={customCSSId}
            name="customCss"
            value={currentCustomCSS}
            onChange={event => setCustomCSSDraft(event.target.value)}
            readOnly={!canUpdate}
            disabled={isUpdating}
            rows={10}
            aria-invalid={customCSSTooLong || undefined}
            spellCheck={false}
            autoCorrect="off"
            autoCapitalize="off"
            placeholder={t("appearancePage.customCss.placeholder")}
            className="font-mono text-xs"
          />
          <div className="flex items-center justify-between gap-4 text-xs text-txt-tertiary">
            <p className={customCSSTooLong ? "text-red-600" : undefined}>
              {customCSSTooLong
                ? t("appearancePage.customCss.tooLong", { max: numberFormat.format(maxCustomCSSBytes) })
                : t("appearancePage.customCss.hint")}
            </p>
            <span className={`shrink-0 tabular-nums ${customCSSTooLong ? "text-red-600 font-medium" : ""}`}>
              {t("appearancePage.customCss.characterCount", {
                count: numberFormat.format(customCSSByteLength),
                max: numberFormat.format(maxCustomCSSBytes),
              })}
            </span>
          </div>
        </Card>
      </section>
    </form>
  );
}
