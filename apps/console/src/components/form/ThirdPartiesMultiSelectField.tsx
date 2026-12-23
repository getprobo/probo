// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

import { Field } from "@probo/ui";
import { TextFieldSkeleton } from "@probo/ui/src/v2/form/TextFieldSkeleton";
import { Suspense } from "react";
import { type Control, Controller, type FieldPath, type FieldValues } from "react-hook-form";

import {
  ThirdPartyMultiSelect,
  type ThirdPartyOption,
} from "#/components/third-parties/ThirdPartyMultiSelect";

interface ThirdPartiesMultiSelectFieldProps<T extends FieldValues> {
  organizationId: string;
  control: Control<T>;
  name: FieldPath<T>;
  label: string;
  selectionDisplay?: "list" | "inline";
  readOnly?: boolean;
  selectedThirdParties?: readonly ThirdPartyOption[];
}

export function ThirdPartiesMultiSelectField<T extends FieldValues = FieldValues>(
  props: ThirdPartiesMultiSelectFieldProps<T>,
) {
  const {
    organizationId,
    control,
    name,
    label,
    selectionDisplay,
    readOnly = false,
    selectedThirdParties,
  } = props;

  return (
    <Field name={name} label={label}>
      <Suspense fallback={<TextFieldSkeleton />}>
        <Controller
          control={control}
          name={name}
          render={({ field }) => (
            <ThirdPartyMultiSelect
              id={name}
              organizationId={organizationId}
              value={Array.isArray(field.value) ? field.value as string[] : []}
              disabled={false}
              selectionDisplay={selectionDisplay}
              readOnly={readOnly}
              // Leaving an editable form through a link would drop its changes.
              linked={readOnly}
              labeled={false}
              label={label}
              known={selectedThirdParties}
              onOpenChange={(open) => {
                if (!open) {
                  field.onBlur();
                }
              }}
              onValueChange={field.onChange}
            />
          )}
        />
      </Suspense>
    </Field>
  );
}
