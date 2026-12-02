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

import { DrawerBody } from "@probo/ui/src/v2/Drawer/DrawerBody";
import { DrawerHeader } from "@probo/ui/src/v2/Drawer/DrawerHeader";
import { DrawerTitle } from "@probo/ui/src/v2/Drawer/DrawerTitle";
import { TableSkeleton } from "@probo/ui/src/v2/Table/TableSkeleton";
import { HeadingSkeleton } from "@probo/ui/src/v2/typography/HeadingSkeleton";
import { TextSkeleton } from "@probo/ui/src/v2/typography/TextSkeleton";
import { useTranslation } from "react-i18next";

import { connectorHealthDrawer } from "../variants";

export function ConnectorHealthChecksDrawerSkeleton() {
  const { t } = useTranslation("organizations/settings/integrations");
  const { heading, title, list, hiddenTitle } = connectorHealthDrawer();

  return (
    <>
      <DrawerHeader>
        {/* Names the drawer while the connector's checks load. */}
        <DrawerTitle className={hiddenTitle()}>{t("healthPage.checks.title")}</DrawerTitle>
        <div className={heading()} aria-hidden>
          <div className={title()}>
            <HeadingSkeleton size={4} className="w-40" />
          </div>
          <TextSkeleton size={2} className="w-48" />
        </div>
      </DrawerHeader>
      <DrawerBody>
        <div className={list()} aria-hidden>
          <TableSkeleton variant="surface" size={1} count={6} columns={3} />
        </div>
      </DrawerBody>
    </>
  );
}
