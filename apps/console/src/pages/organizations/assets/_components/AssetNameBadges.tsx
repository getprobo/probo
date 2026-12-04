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

import { TruncatedText } from "./TruncatedText";
import { assetListRow } from "./variants";

interface AssetNameBadgesProps {
  items: readonly { id: string; name: string }[];
  totalCount: number;
  emptyLabel: string;
}

export function AssetNameBadges(props: AssetNameBadgesProps) {
  const { items, totalCount, emptyLabel } = props;
  const { badges, badgeName, badgeExtra } = assetListRow();
  if (totalCount === 0) {
    return <Text size={2}>{emptyLabel}</Text>;
  }

  const extra = totalCount - items.length;

  return (
    <span className={badges()}>
      {items.map(item => (
        <Badge
          key={item.id}
          className={badgeName()}
          variant="soft"
          color="neutral"
        >
          <TruncatedText value={item.name} size={1} color="current" />
        </Badge>
      ))}
      {extra > 0 && (
        <Badge className={badgeExtra()} variant="soft" color="neutral">
          +
          {extra}
        </Badge>
      )}
    </span>
  );
}
