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

import { AvatarSkeleton } from "@probo/ui/src/v2/Avatar/AvatarSkeleton";
import { BadgeSkeleton } from "@probo/ui/src/v2/Badge/BadgeSkeleton";
import { ButtonSkeleton } from "@probo/ui/src/v2/Button/ButtonSkeleton";
import { Card } from "@probo/ui/src/v2/Card/Card";
import { CardSkeleton } from "@probo/ui/src/v2/Card/CardSkeleton";
import { Separator } from "@probo/ui/src/v2/Separator/Separator";
import { HeadingSkeleton } from "@probo/ui/src/v2/typography/HeadingSkeleton";
import { TextSkeleton } from "@probo/ui/src/v2/typography/TextSkeleton";

import { frameworkDetailLayoutSkeleton } from "./variants";

export function FrameworkDetailLayoutSkeleton() {
  const {
    root,
    header,
    identity,
    heading,
    actions,
    workspace,
    sidebar,
    sidebarHeader,
    sidebarList,
    content,
  } = frameworkDetailLayoutSkeleton();

  return (
    <div className={root()}>
      <TextSkeleton size={2} className="w-24" />
      <div className={header()}>
        <div className={identity()}>
          <AvatarSkeleton size={5} />
          <div className={heading()}>
            <HeadingSkeleton size={6} className="w-48" />
            <TextSkeleton size={2} className="w-80" />
          </div>
        </div>
        <div className={actions()}>
          <ButtonSkeleton size={2} className="w-20" />
          <ButtonSkeleton size={2} className="w-36" />
        </div>
      </div>
      <div className={workspace()}>
        <Card variant="soft" size={2} padding="none" className={sidebar()}>
          <div className={sidebarHeader()}>
            <TextSkeleton size={2} className="w-36" />
            <BadgeSkeleton size={1} />
          </div>
          <Separator />
          <div className={sidebarList()}>
            <TextSkeleton size={2} className="w-full" />
            <TextSkeleton size={2} className="w-full" />
            <TextSkeleton size={2} className="w-full" />
            <TextSkeleton size={2} className="w-full" />
            <TextSkeleton size={2} className="w-full" />
          </div>
        </Card>
        <div className={content()}>
          <CardSkeleton size={4} />
          <CardSkeleton size={4} />
        </div>
      </div>
    </div>
  );
}
