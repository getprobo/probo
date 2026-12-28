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

import { tv } from "tailwind-variants/lite";

export const frameworksPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex flex-wrap items-start justify-between gap-4",
    intro: "flex min-w-0 flex-col gap-1",
    actions: "flex shrink-0 flex-wrap items-center gap-2",
    fileInput: "sr-only",
  },
});

export const frameworksPageSkeleton = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex flex-wrap items-start justify-between gap-4",
    intro: "flex min-w-0 flex-col gap-1",
    actions: "flex shrink-0 flex-wrap items-center gap-2",
    grid: "grid grid-cols-3 gap-3 max-xl:grid-cols-2 max-lg:grid-cols-1",
  },
});

export const frameworksList = tv({
  slots: {
    grid: "grid grid-cols-3 gap-3 max-xl:grid-cols-2 max-lg:grid-cols-1",
    empty: "flex flex-col items-center gap-3 py-12 text-center",
    emptyIcon: "text-sand-11",
  },
});

export const frameworkListItem = tv({
  slots: {
    card: "relative flex h-full min-w-0 flex-col",
    body: "flex flex-1 items-start gap-4 px-4 py-4 pr-12",
    logo: "shrink-0",
    identity: "flex min-w-0 flex-1 flex-col gap-1",
    title: "min-w-0 truncate leading-tight",
    description: "line-clamp-2 min-w-0",
    meta: "flex items-center justify-between gap-2 px-4 py-3",
    menu: "absolute top-3 right-3 z-1",
  },
});

export const frameworkLogo = tv({
  slots: {
    light: "block dark:hidden shrink-0 object-contain",
    dark: "hidden dark:block shrink-0 object-contain",
  },
  variants: {
    size: {
      sm: {
        light: "size-8",
        dark: "size-8",
      },
      md: {
        light: "size-10",
        dark: "size-10",
      },
      lg: {
        light: "size-12",
        dark: "size-12",
      },
    },
  },
  defaultVariants: {
    size: "md",
  },
});

export const frameworkSelectorMenu = tv({
  slots: {
    popup: "max-h-96 w-64 overflow-y-auto",
    customIcon: "flex size-6 shrink-0 items-center justify-center rounded-full bg-sand-3 text-sand-12",
    logo: "size-6 shrink-0",
  },
});

export const frameworkFormDialog = tv({
  slots: {
    fields: "flex flex-col gap-4",
  },
});

export const frameworkDetailLayout = tv({
  slots: {
    root: "flex flex-col gap-6",
    back: "self-start",
    header: "flex flex-wrap items-start justify-between gap-4",
    identity: "flex min-w-0 flex-1 items-start gap-4",
    heading: "flex min-w-0 flex-1 flex-col gap-1",
    title: "min-w-0 truncate",
    nameInput: "w-full rounded-2 border-0 bg-transparent p-0 text-6 font-medium text-sand-12 outline-none focus-visible:ring-2 focus-visible:ring-gold-8 placeholder:text-sand-a9",
    description: "min-w-0",
    descriptionInput: "w-full resize-none rounded-2 border-0 bg-transparent p-0 text-2 text-sand-11 outline-none focus-visible:ring-2 focus-visible:ring-gold-8 placeholder:text-sand-a9",
    actions: "flex shrink-0 items-center gap-2",
    workspace: "grid grid-cols-[280px_1fr] items-start gap-6 max-lg:grid-cols-1",
    sidebar: "sticky top-4 flex max-h-[calc(100vh-2rem)] flex-col overflow-hidden max-lg:static max-lg:max-h-96",
    sidebarHeader: "flex items-center justify-between gap-2 px-4 py-3",
    sidebarList: "flex flex-1 flex-col gap-0.5 overflow-y-auto p-2",
    sidebarLoadError: "flex flex-col items-start gap-2 p-4",
    sidebarFooter: "p-2",
    addControlButton: "w-full justify-start",
    content: "min-w-0",
    empty: "flex flex-col items-center gap-3 py-12 text-center",
    emptyIcon: "text-sand-11",
    emptyCopy: "flex flex-col items-center gap-1",
  },
});

export const frameworkControlListItem = tv({
  slots: {
    link: "flex flex-col gap-1 rounded-3 px-3 py-2.5 text-left transition-colors",
    sectionTitle: "w-fit font-mono",
    name: "line-clamp-2",
  },
  variants: {
    active: {
      true: {
        link: "bg-sand-4",
      },
      false: {
        link: "hover:bg-sand-3",
      },
    },
  },
  defaultVariants: {
    active: false,
  },
});

export const frameworkDetailLayoutSkeleton = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex items-start justify-between gap-4",
    identity: "flex min-w-0 flex-1 items-start gap-4",
    heading: "flex min-w-0 flex-1 flex-col gap-2",
    actions: "flex shrink-0 items-center gap-2",
    workspace: "grid grid-cols-[280px_1fr] items-start gap-6 max-lg:grid-cols-1",
    sidebar: "flex flex-col gap-2",
    sidebarHeader: "flex items-center justify-between px-4 py-3",
    sidebarList: "flex flex-col gap-2 p-3",
    content: "flex flex-col gap-4",
  },
});

export const frameworkControlPage = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex flex-wrap items-start justify-between gap-4",
    heading: "flex min-w-0 flex-1 flex-col gap-2",
    titleRow: "flex min-w-0 flex-wrap items-center gap-2",
    sectionBadge: "font-mono",
    sectionInput: "w-24 shrink-0 rounded-2 border-0 bg-sand-a3 px-2 py-0.5 font-mono text-2 font-medium text-sand-12 outline-none focus-visible:ring-2 focus-visible:ring-gold-8 placeholder:text-sand-a9",
    title: "min-w-0",
    nameInput: "min-w-0 flex-1 rounded-2 border-0 bg-transparent p-0 text-5 font-medium text-sand-12 outline-none focus-visible:ring-2 focus-visible:ring-gold-8 placeholder:text-sand-a9",
    description: "whitespace-pre-wrap",
    descriptionInput: "w-full resize-none rounded-2 border-0 bg-transparent p-0 text-2 text-sand-11 outline-none focus-visible:ring-2 focus-visible:ring-gold-8 placeholder:text-sand-a9",
    actions: "flex shrink-0 items-center gap-2",
    properties: "flex flex-col gap-4",
    propertiesGrid: "grid grid-cols-2 gap-4 max-sm:grid-cols-1",
    property: "flex flex-col gap-1.5",
    checkboxRow: "flex items-center gap-2",
    checkboxLabel: "cursor-pointer select-none",
    maturitySelect: "w-48",
    justification: "flex flex-col gap-1.5",
    justificationBody: "whitespace-pre-wrap",
    links: "flex flex-col gap-4",
  },
});

export const frameworkControlPageSkeleton = tv({
  slots: {
    root: "flex flex-col gap-6",
    header: "flex items-start justify-between gap-4",
    heading: "flex min-w-0 flex-1 flex-col gap-2",
    actions: "flex shrink-0 items-center gap-2",
    properties: "flex flex-col gap-3",
    links: "flex flex-col gap-4",
  },
});

export const frameworkControlDialog = tv({
  slots: {
    fields: "flex flex-col gap-4",
    row: "grid grid-cols-2 gap-3 max-sm:grid-cols-1",
    checkboxRow: "flex items-center gap-2.5",
    checkboxLabel: "cursor-pointer select-none",
  },
});
