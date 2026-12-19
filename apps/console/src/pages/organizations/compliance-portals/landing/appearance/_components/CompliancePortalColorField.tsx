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

import { Button, Input, Label } from "@probo/ui";
import { useId } from "react";

import { isValidHexColor } from "../_lib/themePresets";

interface CompliancePortalColorFieldProps {
  label: string;
  description?: string;
  value: string | null;
  fallbackHex: string;
  disabled?: boolean;
  onChange: (next: string | null) => void;
  resetLabel: string;
  invalidMessage: string;
}

export function CompliancePortalColorField({
  label,
  description,
  value,
  fallbackHex,
  disabled,
  onChange,
  resetLabel,
  invalidMessage,
}: CompliancePortalColorFieldProps) {
  const inputId = useId();
  const errorId = useId();
  const displayHex = value ?? "";
  const swatchHex = value && isValidHexColor(value) ? normalizeToSixHex(value) : fallbackHex;
  const isInvalid = displayHex.trim().length > 0 && !isValidHexColor(displayHex);

  return (
    <div className="space-y-1.5">
      <div className="flex items-center justify-between gap-2">
        <Label htmlFor={inputId}>{label}</Label>
        {value !== null && !disabled && (
          <Button
            type="button"
            variant="quaternary"
            onClick={() => onChange(null)}
            className="h-auto px-1.5 py-0.5 text-xs"
          >
            {resetLabel}
          </Button>
        )}
      </div>
      {description && (
        <p className="text-xs text-txt-tertiary">{description}</p>
      )}
      <div className="flex items-center gap-2">
        <input
          type="color"
          aria-label={label}
          value={swatchHex}
          disabled={disabled}
          onChange={event => onChange(event.target.value.toLowerCase())}
          className="size-9 shrink-0 cursor-pointer rounded-md border border-border-solid bg-transparent p-0.5 disabled:cursor-not-allowed disabled:opacity-50"
        />
        <Input
          id={inputId}
          value={displayHex}
          placeholder={fallbackHex}
          disabled={disabled}
          maxLength={7}
          aria-invalid={isInvalid || undefined}
          aria-describedby={isInvalid ? errorId : undefined}
          onChange={(event) => {
            const raw = event.target.value;
            onChange(raw.length === 0 ? null : raw);
          }}
          className="font-mono text-xs"
        />
      </div>
      {isInvalid && (
        <p id={errorId} className="text-xs text-red-600">{invalidMessage}</p>
      )}
    </div>
  );
}

function normalizeToSixHex(hex: string): string {
  const trimmed = hex.trim().toLowerCase();
  if (trimmed.length === 4 && trimmed.startsWith("#")) {
    return `#${trimmed[1]}${trimmed[1]}${trimmed[2]}${trimmed[2]}${trimmed[3]}${trimmed[3]}`;
  }
  return trimmed;
}
