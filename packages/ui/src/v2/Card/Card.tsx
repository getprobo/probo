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

import type { ComponentProps } from "react";
import type { VariantProps } from "tailwind-variants/lite";

import { CardProvider } from "./context";
import { card } from "./variants";

export type CardProps = ComponentProps<"div"> & VariantProps<typeof card>;

// FTR: Container that groups related content (Radix "Card"). Renders a <div>. For a
// clickable card set `interactive` and put a CardLink or CardButton inside.
// Use CardInset for content that should bleed to the card's edges.
export function Card(props: CardProps) {
  const { size = 1, padding = size, variant, interactive, className, children, ...rest } = props;

  return (
    <div className={card({ size, padding, variant, interactive, className })} {...rest}>
      <CardProvider value={padding}>{children}</CardProvider>
    </div>
  );
}
