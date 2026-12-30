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

import { Button, type ButtonProps } from "@probo/ui/src/v2/Button/Button";
import { Spinner } from "@probo/ui/src/v2/Spinner/Spinner";

import { pendingButton } from "./variants";

interface PendingButtonProps extends Omit<ButtonProps, "className" | "disabled" | "loading"> {
  pending: boolean;
}

/**
 * A button that keeps focus while its request runs. The `loading` prop of
 * Button disables the element, and the browser then moves focus to the body.
 */
export function PendingButton({ pending, iconStart, onClick, ...rest }: PendingButtonProps) {
  return (
    <Button
      {...rest}
      className={pendingButton()}
      iconStart={pending ? <Spinner /> : iconStart}
      aria-busy={pending || undefined}
      aria-disabled={pending || undefined}
      onClick={pending ? undefined : onClick}
    />
  );
}
