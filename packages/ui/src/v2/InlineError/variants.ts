// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission to use, copy, modify, and/or distribute this software for any
// purpose with or without fee is hereby granted, provided that the above
// copyright notice and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
// REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
// AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
// INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
// LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
// OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
// PERFORMANCE OF THIS SOFTWARE.

import { tv } from "tailwind-variants/lite";

// FTR: Localized inline error for section / card / list / row load failures (Figma
// "Error message / Inline").
//   vertical    centered column for contained spaces (sections, cards, panels)
//   horizontal  compact row for list / table rows
export const inlineError = tv({
  slots: {
    root: "flex w-full gap-2",
    message: "",
  },
  variants: {
    layout: {
      vertical: {
        root: "flex-col items-center justify-center text-center",
        message: "w-full",
      },
      horizontal: {
        root: "flex-row items-center",
        message: "flex-1 text-left",
      },
    },
  },
  defaultVariants: {
    layout: "vertical",
  },
});
