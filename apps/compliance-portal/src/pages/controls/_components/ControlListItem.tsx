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

import { Text } from "@probo/ui/src/v2/typography/Text";
import { graphql, useFragment } from "react-relay";

import type { ControlListItem_control$key } from "./__generated__/ControlListItem_control.graphql";

const controlListItemFragment = graphql`
  fragment ControlListItem_control on Control {
    name
    description
  }
`;

interface ControlListItemProps {
  controlKey: ControlListItem_control$key;
}

export function ControlListItem({ controlKey }: ControlListItemProps) {
  const control = useFragment(controlListItemFragment, controlKey);

  return (
    <div className="flex flex-col gap-2 px-5 py-4">
      <Text size={2} weight="medium" color="neutral" highContrast>
        {control.name}
      </Text>
      {control.description && (
        <Text size={2} color="neutral" className="wrap-anywhere whitespace-pre-line">
          {control.description}
        </Text>
      )}
    </div>
  );
}
