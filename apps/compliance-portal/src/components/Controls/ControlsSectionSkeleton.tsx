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

import { TextSkeleton } from "@probo/ui/src/v2/typography/TextSkeleton";

import { homeSection } from "#/components/HomeSection/variants";

const CARD_PLACEHOLDERS = ["a", "b", "c", "d"];

export function ControlsSectionSkeleton() {
  const slots = homeSection();

  return (
    <div className={slots.root()} aria-hidden>
      <div className={slots.header()}>
        <TextSkeleton size={2} className="w-24" />
        <TextSkeleton size={2} className="w-16" />
      </div>
      <div className="grid grid-cols-2 gap-4 max-md:grid-cols-1">
        {CARD_PLACEHOLDERS.map(placeholder => (
          <div key={placeholder} className="h-44 animate-pulse rounded-5 bg-sand-3" />
        ))}
      </div>
    </div>
  );
}
