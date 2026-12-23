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

import { CheckCircleIcon, CircleDashedIcon, ClockIcon } from "@phosphor-icons/react";

export type ControlImplementationStatusValue
  = | "NOT_IMPLEMENTED"
    | "IN_PROGRESS"
    | "IMPLEMENTED"
    | "OPERATING";

interface ControlStatusIconProps {
  status: ControlImplementationStatusValue;
  label?: string;
}

export function ControlStatusIcon({ status, label }: ControlStatusIconProps) {
  let icon;
  switch (status) {
    case "IMPLEMENTED":
    case "OPERATING":
      icon = (
        <CheckCircleIcon
          weight="fill"
          className="size-4 shrink-0 text-green-9"
          aria-hidden
        />
      );
      break;
    case "IN_PROGRESS":
      icon = (
        <ClockIcon
          weight="fill"
          className="size-4 shrink-0 text-amber-9"
          aria-hidden
        />
      );
      break;
    default:
      icon = (
        <CircleDashedIcon
          className="size-4 shrink-0 text-sand-9"
          aria-hidden
        />
      );
      break;
  }

  if (!label) {
    return icon;
  }

  return (
    <span className="inline-flex shrink-0 items-center">
      {icon}
      <span className="sr-only">{label}</span>
    </span>
  );
}
