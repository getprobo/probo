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

import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { type Control, type FieldPath, type FieldValues, useFormState } from "react-hook-form";
import { useTranslation } from "react-i18next";

interface DiagramTextFieldProps<TValues extends FieldValues> {
  control: Control<TValues>;
  name: FieldPath<TValues>;
  label: string;
  placeholder?: string;
}

// Required single-line text. It registers itself on render, like
// DiagramSelectField, so the first invalid field on screen gets the focus.
export function DiagramTextField<TValues extends FieldValues>(props: DiagramTextFieldProps<TValues>) {
  const { control, name, label, placeholder } = props;
  const { t } = useTranslation();
  const formState = useFormState({ control, name });
  const { error } = control.getFieldState(name, formState);

  return (
    <Field label={label} required error={error?.message}>
      <TextField
        {...control.register(name, {
          validate: value => String(value).trim() !== "" || t("diagramPartForm.required"),
        })}
        placeholder={placeholder}
      />
    </Field>
  );
}
