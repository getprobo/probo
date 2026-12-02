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

import { Switch as BaseSwitch } from "@base-ui/react/switch";
import type { ComponentProps } from "react";
import type { VariantProps } from "tailwind-variants/lite";

import { switchRoot, switchThumb } from "./variants";

export type SwitchProps
  = & Omit<ComponentProps<typeof BaseSwitch.Root>, "className">
    & VariantProps<typeof switchRoot>
    & {
      className?: string;
    };

// FTR: Toggle control (Radix "Switch"). Controlled with `checked` /
// `onCheckedChange` (or uncontrolled via `defaultChecked`). No built-in
// label — compose one beside the control. See contrib/claude/ui.md.
export function Switch(props: SwitchProps) {
  const { size, variant, color, highContrast, className, ...rest } = props;

  return (
    <BaseSwitch.Root
      className={switchRoot({ size, variant, color, highContrast, className })}
      {...rest}
    >
      <BaseSwitch.Thumb className={switchThumb({ size })} />
    </BaseSwitch.Root>
  );
}
