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

import { BadgeSkeleton } from "@probo/ui/src/v2/Badge/BadgeSkeleton";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { ListSkeleton } from "@probo/ui/src/v2/List/ListSkeleton";
import { HeadingSkeleton } from "@probo/ui/src/v2/typography/HeadingSkeleton";
import { TextSkeleton } from "@probo/ui/src/v2/typography/TextSkeleton";

import { accessInventoryGrantPageSkeleton } from "./_components/variants";

export function AccessInventoryGrantPageSkeleton() {
  const {
    root,
    back,
    header,
    intro,
    titleRow,
    title,
    presenceBadge,
    entitlementBadge,
    resourceName,
    properties,
    sectionHeading,
    fields,
    fieldItem,
    history,
    historyHeading,
    historyDescription,
  } = accessInventoryGrantPageSkeleton();

  return (
    <div className={root()}>
      <TextSkeleton size={2} className={back()} />
      <div className={header()}>
        <div className={intro()}>
          <div className={titleRow()}>
            <HeadingSkeleton size={6} className={title()} />
            <BadgeSkeleton size={1} className={presenceBadge()} />
          </div>
          <div className={titleRow()}>
            <BadgeSkeleton size={1} className={entitlementBadge()} />
            <TextSkeleton size={2} className={resourceName()} />
          </div>
        </div>
      </div>
      <section className={properties()}>
        <HeadingSkeleton size={4} className={sectionHeading()} />
        <Card variant="soft" size={2}>
          <div className={fields()}>
            <TextSkeleton size={2} className={fieldItem()} />
            <TextSkeleton size={2} className={fieldItem()} />
            <TextSkeleton size={2} className={fieldItem()} />
            <TextSkeleton size={2} className={fieldItem()} />
            <TextSkeleton size={2} className={fieldItem()} />
            <TextSkeleton size={2} className={fieldItem()} />
            <TextSkeleton size={2} className={fieldItem()} />
            <TextSkeleton size={2} className={fieldItem()} />
            <TextSkeleton size={2} className={fieldItem()} />
          </div>
        </Card>
      </section>
      <div className={history()}>
        <HeadingSkeleton size={4} className={historyHeading()} />
        <TextSkeleton size={2} className={historyDescription()} />
        <ListSkeleton count={4} />
      </div>
    </div>
  );
}
