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

import type { Meta, StoryObj } from "@storybook/react";

import { ProgressBar } from "./ProgressBar";
import { ProgressBarSkeleton } from "./ProgressBarSkeleton";

export default {
  title: "v2/ProgressBar",
  component: ProgressBar,
  args: {
    "aria-label": "Implementation progress",
    "total": 5,
    "segments": [
      { value: 2, color: "green" },
      { value: 1, color: "amber" },
      { value: 1, color: "red" },
    ],
  },
} satisfies Meta<typeof ProgressBar>;

type Story = StoryObj<typeof ProgressBar>;

export const Playground: Story = {};

export const Empty: Story = {
  args: {
    total: 0,
    segments: [],
  },
};

export const Complete: Story = {
  args: {
    total: 4,
    segments: [{ value: 4, color: "green" }],
  },
};

export const Mixed: Story = {
  render: () => (
    <div className="flex w-80 flex-col gap-3">
      <ProgressBar aria-label="Two of five implemented" total={5} segments={[{ value: 2, color: "green" }, { value: 1, color: "amber" }, { value: 1, color: "red" }]} />
      <ProgressBar aria-label="One of four implemented" total={4} segments={[{ value: 1, color: "green" }]} />
      <ProgressBar aria-label="Nothing tracked" total={0} segments={[]} />
    </div>
  ),
};

export const Skeleton: Story = {
  render: () => (
    <div className="w-80">
      <ProgressBarSkeleton />
    </div>
  ),
};
