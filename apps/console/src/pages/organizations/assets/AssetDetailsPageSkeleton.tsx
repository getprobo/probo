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

import { ButtonSkeleton } from "@probo/ui/src/v2/Button/ButtonSkeleton";
import { TextFieldSkeleton } from "@probo/ui/src/v2/form/TextFieldSkeleton";
import { TableSkeleton } from "@probo/ui/src/v2/Table/TableSkeleton";
import { HeadingSkeleton } from "@probo/ui/src/v2/typography/HeadingSkeleton";
import { TextSkeleton } from "@probo/ui/src/v2/typography/TextSkeleton";

import { tonedCard } from "#/components/TonedCard/variants";

import { assetCardFields, inventoryAssetsPage } from "./_components/variants";

// One placeholder per field on the loaded details card. The last one is the
// tags row, which spans the card.
const detailFieldCount = 13;

export function AssetDetailsPageSkeleton() {
  const { root, header, intro, actions, sections, history } = inventoryAssetsPage();
  const {
    frame,
    header: cardHeader,
    icon,
    lead,
    control,
    body,
  } = tonedCard({ tone: "green", fill: false, size: 1 });
  const { root: fields, property, wide } = assetCardFields();

  return (
    <div className={root()}>
      <TextSkeleton size={2} className="w-20" />
      <div className={header()}>
        <div className={intro()}>
          <HeadingSkeleton size={6} className="w-48" />
        </div>
        <div className={actions()}>
          <ButtonSkeleton size={2} className="w-28" />
        </div>
      </div>
      <div className={sections()}>
        <div className={frame()}>
          <div className={cardHeader()}>
            <div className={icon()}>
              <span className="size-6 animate-pulse rounded-2 bg-sand-3" />
            </div>
            <div className={lead()}>
              <HeadingSkeleton size={4} className="w-32" />
            </div>
            <div className={control()}>
              <ButtonSkeleton size={2} className="w-16" />
            </div>
          </div>
          <div className={body()}>
            <div className={fields()}>
              {Array.from({ length: detailFieldCount - 1 }, (_, index) => (
                <div key={index} className={property()}>
                  <TextSkeleton size={1} className="w-16" />
                  <TextFieldSkeleton size={2} className="w-full" />
                </div>
              ))}
              <div className={wide()}>
                <TextSkeleton size={1} className="w-16" />
                <TextFieldSkeleton size={2} className="w-full" />
              </div>
            </div>
          </div>
        </div>
        <section className={history()}>
          <HeadingSkeleton size={3} className="w-32" />
          <TableSkeleton size={2} variant="surface" columns={3} count={4} />
        </section>
      </div>
    </div>
  );
}
