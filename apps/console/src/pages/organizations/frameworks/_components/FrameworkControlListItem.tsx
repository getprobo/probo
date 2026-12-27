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
import { useEffect, useRef } from "react";
import { useFragment } from "react-relay";
import { Link } from "react-router";
import { graphql } from "relay-runtime";

import type { FrameworkControlListItem_control$key } from "#/__generated__/core/FrameworkControlListItem_control.graphql";

import { frameworkControlListItem } from "../variants";

const fragment = graphql`
  fragment FrameworkControlListItem_control on Control {
    sectionTitle
    name
  }
`;

interface FrameworkControlListItemProps {
  controlKey: FrameworkControlListItem_control$key;
  to: string;
  active: boolean;
}

export function FrameworkControlListItem({
  controlKey,
  to,
  active,
}: FrameworkControlListItemProps) {
  const control = useFragment(fragment, controlKey);
  const linkRef = useRef<HTMLAnchorElement>(null);
  const { link, sectionTitle, name } = frameworkControlListItem({ active });

  useEffect(() => {
    if (active) {
      linkRef.current?.scrollIntoView({ behavior: "smooth", block: "center" });
    }
  }, [active]);

  return (
    <Link ref={linkRef} to={to} aria-current={active ? "page" : undefined} className={link()}>
      <Badge variant="soft" color="neutral" size={1} className={sectionTitle()}>
        {control.sectionTitle}
      </Badge>
      <Text size={2} weight={active ? "medium" : "regular"} highContrast={active} className={name()}>
        {control.name}
      </Text>
    </Link>
  );
}
