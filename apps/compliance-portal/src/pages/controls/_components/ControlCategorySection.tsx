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

import { Badge } from "@probo/ui/src/v2/Badge/Badge";
import { Text } from "@probo/ui/src/v2/typography/Text";

import type { ControlListItem_control$key } from "./__generated__/ControlListItem_control.graphql";
import { ControlListItem } from "./ControlListItem";

export type ControlNode = ControlListItem_control$key & {
  readonly id: string;
  readonly category: string;
};

interface ControlCategorySectionProps {
  category: string;
  controls: readonly ControlNode[];
}

export function ControlCategorySection({ category, controls }: ControlCategorySectionProps) {
  return (
    <section className="flex flex-col gap-3">
      <div className="flex items-center gap-2">
        <Text size={3} weight="medium" color="neutral" highContrast role="heading" aria-level={2}>
          {category}
        </Text>
        <Badge variant="soft" color="neutral" size={1}>
          {controls.length}
        </Badge>
      </div>
      <div className="divide-y divide-sand-4 overflow-hidden rounded-5 border border-sand-6 bg-sand-1">
        {controls.map(control => (
          <ControlListItem key={control.id} controlKey={control} />
        ))}
      </div>
    </section>
  );
}
