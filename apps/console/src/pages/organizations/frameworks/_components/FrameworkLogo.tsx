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

import { Avatar } from "@probo/ui/src/v2/Avatar/Avatar";

import { frameworkLogo } from "../variants";

interface FrameworkLogoProps {
  name: string;
  lightLogoURL?: string | null;
  darkLogoURL?: string | null;
  size?: "sm" | "md" | "lg";
}

const avatarSizeByLogoSize = {
  sm: 2,
  md: 3,
  lg: 4,
} as const;

export function FrameworkLogo({
  name,
  lightLogoURL,
  darkLogoURL,
  size = "md",
}: FrameworkLogoProps) {
  const { light, dark } = frameworkLogo({ size });

  const lightSrc = lightLogoURL ?? darkLogoURL;
  const darkSrc = darkLogoURL ?? lightLogoURL;

  if (!lightSrc && !darkSrc) {
    return <Avatar name={name} size={avatarSizeByLogoSize[size]} />;
  }

  return (
    <>
      {lightSrc && (
        <img src={lightSrc} className={light()} alt={name} />
      )}
      {darkSrc && (
        <img src={darkSrc} className={dark()} alt={name} />
      )}
    </>
  );
}
