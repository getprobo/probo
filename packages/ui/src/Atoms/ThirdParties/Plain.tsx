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

import type { ComponentProps } from "react";

export function Plain(props: ComponentProps<"svg">) {
  return (
    <svg viewBox="72 72 136 136" xmlns="http://www.w3.org/2000/svg" {...props}>
      <path
        fill="#1AD379"
        d="M206.2 117.5C206.2 92.704 186.196 72.6 161.522 72.6H126.688C123.741 72.6 119.773 74.4577 117.876 76.7252L87.286 113.375C85.3888 115.642 86.2476 117.5 89.1943 117.5H132.385C156.133 117.5 175.548 136.133 176.968 159.639C185.561 156.44 192.969 150.687 198.196 143.154C203.423 135.621 206.212 126.669 206.2 117.5ZM114.211 162.4C111.258 162.4 107.296 164.252 105.399 166.525L74.8086 203.175C72.9114 205.442 73.7702 207.3 76.717 207.3H132.385C157.059 207.3 177.064 187.196 177.064 162.4C177.06 161.479 177.028 160.558 176.968 159.639C172.026 161.469 166.797 162.404 161.527 162.4H114.211Z"
      />
    </svg>
  );
}
