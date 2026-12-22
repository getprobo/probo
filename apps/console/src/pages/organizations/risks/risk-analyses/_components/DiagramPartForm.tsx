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

import { Button } from "@probo/ui/src/v2/Button/Button";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import type { ComponentProps, ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { riskDialog } from "../../variants";

interface DiagramPartFormProps {
  title: string;
  submitLabel: string;
  loading: boolean;
  onSubmit: NonNullable<ComponentProps<"form">["onSubmit"]>;
  children: ReactNode;
}

// Render it inside DialogPopup, which unmounts on close, so every opening
// starts from the saved values.
export function DiagramPartForm({ title, submitLabel, loading, onSubmit, children }: DiagramPartFormProps) {
  const { t } = useTranslation();
  const { layout, fields } = riskDialog();

  return (
    <form noValidate className={layout()} onSubmit={onSubmit}>
      <DialogHeader>
        <DialogTitle>{title}</DialogTitle>
      </DialogHeader>
      <DialogBody>
        <div className={fields()}>{children}</div>
      </DialogBody>
      <DialogFooter>
        <DialogClose
          render={(
            <Button type="button" variant="soft" color="neutral">
              {t("common.actions.cancel")}
            </Button>
          )}
        />
        <Button type="submit" variant="solid" loading={loading}>{submitLabel}</Button>
      </DialogFooter>
    </form>
  );
}
