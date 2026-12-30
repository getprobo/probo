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

import { useState } from "react";
import { MemoryRouter } from "react-router";

import { Badge } from "../Badge/Badge";

import { Tabs } from "./Tabs";
import { TabsIndicator } from "./TabsIndicator";
import { TabsList } from "./TabsList";
import { TabsNav } from "./TabsNav";
import { TabsNavLink } from "./TabsNavLink";
import { TabsPanel } from "./TabsPanel";
import { TabsSkeleton } from "./TabsSkeleton";
import { TabsTab } from "./TabsTab";

export default {
  title: "v2/Tabs",
  component: Tabs,
};

export function Default() {
  return (
    <Tabs defaultValue="all">
      <TabsList>
        <TabsTab value="all">All</TabsTab>
        <TabsTab value="public">Public</TabsTab>
        <TabsTab value="private">Private</TabsTab>
        <TabsIndicator />
      </TabsList>
    </Tabs>
  );
}

export function Controlled() {
  const [value, setValue] = useState<string>("all");
  return (
    <div className="flex flex-col gap-3">
      <Tabs value={value} onValueChange={next => setValue(next as string)}>
        <TabsList>
          <TabsTab value="all">All</TabsTab>
          <TabsTab value="public">Public</TabsTab>
          <TabsTab value="private">Private</TabsTab>
          <TabsIndicator />
        </TabsList>
      </Tabs>
      <span className="text-2 text-sand-11">
        Selected:
        {" "}
        {value}
      </span>
    </div>
  );
}

export function WithPanels() {
  return (
    <Tabs defaultValue="all">
      <TabsList>
        <TabsTab value="all">All</TabsTab>
        <TabsTab value="public">Public</TabsTab>
        <TabsTab value="private">Private</TabsTab>
        <TabsIndicator />
      </TabsList>
      <TabsPanel value="all" keepMounted>
        All panel
      </TabsPanel>
      <TabsPanel value="public">
        Public panel
      </TabsPanel>
      <TabsPanel value="private">
        Private panel
      </TabsPanel>
    </Tabs>
  );
}

export function Skeleton() {
  return <TabsSkeleton />;
}

export function RouteTabs() {
  return (
    <MemoryRouter initialEntries={["/mitigations"]}>
      <TabsNav aria-label="Risk sections">
        <TabsNavLink to="/mitigations">
          Mitigations
          <Badge size={1}>3</Badge>
        </TabsNavLink>
        <TabsNavLink to="/documents">Documents</TabsNavLink>
        <TabsNavLink to="/overview">Overview</TabsNavLink>
      </TabsNav>
    </MemoryRouter>
  );
}
