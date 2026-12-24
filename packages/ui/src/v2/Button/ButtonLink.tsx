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

import type { ComponentProps, ReactNode } from "react";
import { Link as RouterLink } from "react-router";
import type { VariantProps } from "tailwind-variants/lite";

import { button } from "./variants";

export type ButtonLinkProps
  = Omit<ComponentProps<typeof RouterLink>, "color">
    & VariantProps<typeof button>
    & {
      iconStart?: ReactNode;
      iconEnd?: ReactNode;
    };

// In-app navigation that looks like a Button. Renders a react-router Link; for
// a button-styled <a> use ButtonAnchor, for underlined text use Link/Anchor.
// Set `active` for the selected nav state. See contrib/claude/ui.md.
export function ButtonLink(props: ButtonLinkProps) {
  const {
    size, density, variant, color, highContrast, active, className,
    iconStart, iconEnd, children, ...rest
  } = props;

  return (
    <RouterLink
      aria-current={active ? "page" : undefined}
      className={button({ size, density, variant, color, highContrast, active, className })}
      {...rest}
    >
      {iconStart}
      {children}
      {iconEnd}
    </RouterLink>
  );
}
