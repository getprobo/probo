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

import { MagnifyingGlassIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dialog } from "@probo/ui/src/v2/Dialog/Dialog";
import { DialogBody } from "@probo/ui/src/v2/Dialog/DialogBody";
import { DialogClose } from "@probo/ui/src/v2/Dialog/DialogClose";
import { DialogFooter } from "@probo/ui/src/v2/Dialog/DialogFooter";
import { DialogHeader } from "@probo/ui/src/v2/Dialog/DialogHeader";
import { DialogPopup } from "@probo/ui/src/v2/Dialog/DialogPopup";
import { DialogTitle } from "@probo/ui/src/v2/Dialog/DialogTitle";
import { ErrorBoundary } from "@probo/ui/src/v2/ErrorBoundary/ErrorBoundary";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { InlineError } from "@probo/ui/src/v2/InlineError/InlineError";
import { Spinner } from "@probo/ui/src/v2/Spinner/Spinner";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { type ReactNode, Suspense, useState } from "react";
import { useTranslation } from "react-i18next";

import { linkDialog } from "./variants";

interface LinkDialogProps {
  open: boolean;
  title: string;
  searchPlaceholder: string;
  linkedCount: number;
  // Renders the results. It may suspend, and it mounts each time the dialog opens.
  // Pass fetchKey to the query: Relay caches a failed one, so a retry needs a new key.
  children: (search: string, fetchKey: number) => ReactNode;
  onOpenChange: (open: boolean) => void;
}

export function LinkDialog(props: LinkDialogProps) {
  const { open, title, searchPlaceholder, linkedCount, children, onOpenChange } = props;
  const { t } = useTranslation();
  const [search, setSearch] = useState("");
  const [fetchKey, setFetchKey] = useState(0);
  const slots = linkDialog();

  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      onOpenChangeComplete={(nextOpen) => {
        if (!nextOpen) {
          setSearch("");
          setFetchKey(key => key + 1);
        }
      }}
    >
      <DialogPopup lockScroll>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
        </DialogHeader>
        <DialogBody className={slots.body()}>
          <Field label={t("linkedItems.search")}>
            <TextField
              type="search"
              icon={<MagnifyingGlassIcon />}
              value={search}
              placeholder={searchPlaceholder}
              onValueChange={setSearch}
            />
          </Field>
          <ErrorBoundary
            fallback={(_error, reset) => (
              <div className={slots.placeholder()}>
                <InlineError
                  message={t("linkedItems.loadError")}
                  retryLabel={t("common.actions.tryAgain")}
                  onRetry={() => {
                    setFetchKey(key => key + 1);
                    reset();
                  }}
                />
              </div>
            )}
          >
            <Suspense
              fallback={(
                <div className={slots.placeholder()}>
                  <Spinner aria-label={t("linkedItems.loading")} />
                </div>
              )}
            >
              {children(search, fetchKey)}
            </Suspense>
          </ErrorBoundary>
        </DialogBody>
        <DialogFooter>
          <Text size={2} role="status" className={slots.linkedCount()}>
            {t("linkedItems.linkedCount", { count: linkedCount })}
          </Text>
          <DialogClose
            render={(
              <Button variant="soft" color="neutral">
                {t("common.actions.close")}
              </Button>
            )}
          />
        </DialogFooter>
      </DialogPopup>
    </Dialog>
  );
}
