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
import { useState } from "react";

import { TagList, type TagListProps } from "../TagList/TagList";

import { TagEditor, type TagEditorLabels, type TagEditorTag } from "./TagEditor";

const labels: TagEditorLabels = {
  input: "Add a tag",
  list: "Tags",
  remove: name => `Remove ${name}`,
  create: name => `Create "${name}"`,
  empty: "No matching tags",
};

const listLabels: TagListProps["labels"] = {
  list: "Tags",
  overflowHeader: count => `${count} more`,
  overflowTrigger: (count, names) => `${count} more: ${names.join(", ")}`,
};

const catalog: TagEditorTag[] = [
  { id: "prod", name: "Production", color: "sky" },
  { id: "eu", name: "eu-west", color: null },
  { id: "env", name: "aws/Environment:prod", color: "gold" },
  { id: "pci", name: "PCI", color: "indigo" },
];

function Editor() {
  const [value, setValue] = useState<TagEditorTag[]>(
    catalog.filter(tag => tag.id === "prod"),
  );
  const [options, setOptions] = useState(catalog);

  return (
    <div className="flex max-w-md flex-col gap-4">
      <TagList tags={value} labels={listLabels} />
      <TagEditor
        tags={options}
        value={value}
        labels={labels}
        onValueChange={setValue}
        onCreate={(name) => {
          const created = { id: `new-${name}`, name, color: null };
          setOptions(current => [...current, created]);
          setValue(current => [...current, created]);
        }}
      />
    </div>
  );
}

const meta = {
  title: "v2/TagEditor",
  component: TagEditor,
} satisfies Meta<typeof TagEditor>;

export default meta;

type Story = StoryObj<typeof TagEditor>;

export const Editing: Story = {
  render: () => <Editor />,
};
