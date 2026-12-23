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

import { faviconUrl } from "@probo/helpers";
import { Avatar } from "@probo/ui/src/v2/Avatar/Avatar";

export interface ThirdPartyAvatarProps {
  name: string;
  websiteUrl: string | null | undefined;
  // Size 2 is 24px. Size 1 is 16px, which fits a line of text inside a control.
  size?: 1 | 2;
  // Set when the name is already written next to the avatar.
  decorative?: boolean;
}

export function ThirdPartyAvatar(props: ThirdPartyAvatarProps) {
  const { name, websiteUrl, size = 2, decorative = false } = props;

  return (
    <Avatar
      size={1}
      variant="soft"
      color="neutral"
      radius="small"
      src={faviconUrl(websiteUrl) ?? undefined}
      alt={decorative ? "" : name}
      fallback={name.charAt(0) || "?"}
      aria-hidden={decorative || undefined}
      // Avatar has no 16px step. The important utility wins over its size class.
      className={size === 1 ? "size-4!" : undefined}
    />
  );
}
