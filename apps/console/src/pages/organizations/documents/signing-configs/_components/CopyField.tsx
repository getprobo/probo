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

import { IconCopy } from "@probo/ui";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { useTranslation } from "react-i18next";

export function CopyField(props: { value: string; masked?: boolean }) {
  const { value, masked = false } = props;
  const { t } = useTranslation();
  const toast = useToast();

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      toast.add({ title: t("copyField.copied"), type: "success" });
    } catch {
      toast.add({ title: t("copyField.copyFailed"), type: "error" });
    }
  };

  const displayValue = masked ? "•".repeat(Math.min(value.length, 32)) : value;

  return (
    <div className="flex items-center gap-2 bg-sand-2 border border-border-solid rounded-2 px-3 py-2 font-mono text-sm">
      <span className="flex-1 truncate text-txt-secondary">{displayValue}</span>
      <button
        type="button"
        onClick={handleCopy}
        className="text-txt-secondary hover:text-txt-primary transition-colors flex-shrink-0"
        title={t("copyField.copy")}
      >
        <IconCopy size={16} />
      </button>
    </div>
  );
}
