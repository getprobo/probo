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

import { Checkbox } from "@probo/ui/src/v2/Checkbox/Checkbox";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useId } from "react";
import { useTranslation } from "react-i18next";

import { riskLevelKey } from "#/components/risks/riskLevels";

import { scoreLevelsField } from "../variants";

import type { ScoreLevelDraft } from "./scoreLevels";

interface ScoreLevelsFieldProps {
  value: ReadonlyArray<ScoreLevelDraft>;
  maxScore: number;
  error?: string;
  onChange: (value: ScoreLevelDraft[]) => void;
}

export function ScoreLevelsField({ value, maxScore, error, onChange }: ScoreLevelsFieldProps) {
  const { t } = useTranslation();
  const id = useId();
  const { root, levels, level: levelRow, name, score } = scoreLevelsField();

  function update(index: number, patch: Partial<ScoreLevelDraft>) {
    onChange(value.map((level, levelIndex) => (
      levelIndex === index ? { ...level, ...patch } : level
    )));
  }

  return (
    <div
      role="group"
      aria-labelledby={`${id}-label`}
      aria-describedby={error ? `${id}-hint ${id}-error` : `${id}-hint`}
      className={root()}
    >
      <Text id={`${id}-label`} size={2} weight="medium" highContrast>{t("scoreLevels.field")}</Text>
      <Text id={`${id}-hint`} size={1}>{t("scoreLevels.hint", { max: maxScore })}</Text>
      <div className={levels()}>
        {value.map((level, index) => {
          const levelName = t(riskLevelKey(level.level));
          return (
            <div key={level.level} className={levelRow()}>
              <Checkbox
                checked={level.included}
                aria-label={levelName}
                onCheckedChange={included => update(index, { included })}
              />
              <Text size={2} highContrast className={name()}>{levelName}</Text>
              <TextField
                type="number"
                min={1}
                max={maxScore}
                className={score()}
                disabled={!level.included}
                aria-label={t("scoreLevels.minScore", { level: levelName })}
                aria-invalid={error != null || undefined}
                value={Number.isNaN(level.minScore) ? "" : level.minScore}
                onChange={event => update(index, {
                  minScore: event.target.value === "" ? Number.NaN : Number(event.target.value),
                })}
              />
            </div>
          );
        })}
      </div>
      {error && <Text id={`${id}-error`} size={1} color="red">{error}</Text>}
    </div>
  );
}
