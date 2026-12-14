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
import type { ReactNode } from "react";
import { MemoryRouter } from "react-router";

import { Badge } from "../Badge/Badge";
import { Table } from "../Table/Table";
import { TableBody } from "../Table/TableBody";
import { TableCell } from "../Table/TableCell";
import { TableColumnHeaderCell } from "../Table/TableColumnHeaderCell";
import { TableHeader } from "../Table/TableHeader";
import { TableLink } from "../Table/TableLink";
import { TableRow } from "../Table/TableRow";
import { TableRowHeaderCell } from "../Table/TableRowHeaderCell";

import { TagList, type TagListItem, type TagListProps } from "./TagList";
import { TagListSkeleton } from "./TagListSkeleton";

const labels: TagListProps["labels"] = {
  list: "Tags",
  overflowHeader: count => `${count} more`,
  overflowTrigger: (count, names) => `${count} more: ${names.join(", ")}`,
};

function tag(id: string, name: string, color: string | null = null): TagListItem {
  return { id, name, color };
}

const shortTags = [
  tag("soc2", "SOC 2", "indigo"),
  tag("hr", "HR", "gold"),
] as const;

const overflowTags = [
  tag("soc2", "SOC 2", "indigo"),
  tag("endpoint", "Endpoint", "sky"),
  tag("q1", "Q1 review", "cyan"),
  tag("hr", "HR", "gold"),
  tag("physical", "Physical security", "orange"),
] as const;

const manyTags = [
  ...overflowTags,
  tag("vendor", "Vendor", "plum"),
  tag("access", "Access", "violet"),
] as const;

const unknownTags = [
  tag("unset", "Unset", null),
  tag("legacy", "Legacy hex", "#ff0000"),
  tag("banana", "Banana", "banana"),
] as const;

function Frame({ width, children }: { width?: number; children: ReactNode }) {
  return (
    <div className="outline outline-sand-6" style={width == null ? undefined : { width }}>
      {children}
    </div>
  );
}

export default {
  title: "v2/TagList",
  component: TagList,
} satisfies Meta<typeof TagList>;

type Story = StoryObj<typeof TagList>;

export const FitsAll: Story = {
  name: "Fits all",
  render: () => (
    <Frame width={280}>
      <TagList tags={shortTags} labels={labels} />
    </Frame>
  ),
};

export const Overflow: Story = {
  render: () => (
    <Frame width={240}>
      <TagList tags={overflowTags} labels={labels} />
    </Frame>
  ),
};

export const Many: Story = {
  name: "Many",
  render: () => (
    <Frame width={200}>
      <TagList tags={manyTags} labels={labels} />
    </Frame>
  ),
};

export const SingleLongTag: Story = {
  name: "Single long tag narrow",
  render: () => (
    <Frame width={60}>
      <TagList tags={[tag("cloud", "Cloud infrastructure", "sky")]} labels={labels} />
    </Frame>
  ),
};

export const Empty: Story = {
  render: () => <TagList tags={[]} labels={labels} />,
};

export const UnknownColours: Story = {
  name: "Unknown colours",
  render: () => (
    <div className="flex flex-col gap-3">
      <TagList tags={unknownTags} labels={labels} />
      <TagList tags={unknownTags} labels={labels} />
    </div>
  ),
};

export const InATable: Story = {
  name: "In a table",
  render: () => (
    <MemoryRouter>
      <div className="w-xl max-w-full resize-x overflow-auto rounded-3 border border-sand-6">
        <Table variant="surface" layout="fixed">
          <TableHeader>
            <TableRow>
              <TableColumnHeaderCell>Risk</TableColumnHeaderCell>
              <TableColumnHeaderCell>Status</TableColumnHeaderCell>
              <TableColumnHeaderCell>Tags</TableColumnHeaderCell>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow align="center" interactive>
              <TableRowHeaderCell>
                <TableLink to="/risks/vendor-outage">Vendor outage</TableLink>
              </TableRowHeaderCell>
              <TableCell>
                <Badge variant="soft" color="amber">Open</Badge>
              </TableCell>
              <TableCell interactive>
                <TagList tags={overflowTags} labels={labels} />
              </TableCell>
            </TableRow>
            <TableRow align="center">
              <TableRowHeaderCell>Data retention</TableRowHeaderCell>
              <TableCell>
                <Badge variant="soft" color="green">Mitigated</Badge>
              </TableCell>
              <TableCell>
                <TagList tags={shortTags} labels={labels} />
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </MemoryRouter>
  ),
};

export const Skeleton: Story = {
  render: () => (
    <Frame width={240}>
      <TagListSkeleton />
    </Frame>
  ),
};
