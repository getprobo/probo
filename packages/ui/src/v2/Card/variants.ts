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

// Container that groups related content (Radix "Card"). The surface treatment
// resolves in the compound variants below.
export const card = tv({
  base: "block overflow-hidden",
  variants: {
    // Radius scales with size (per the Figma).
    size: {
      1: "rounded-4",
      2: "rounded-4",
      3: "rounded-5",
      4: "rounded-5",
      5: "rounded-6",
    },
    // FTR: Padding defaults to match `size` (set in Card.tsx); pass `padding="none"`
    // for cards whose regions own their own padding (e.g. full-bleed media).
    padding: {
      1: "p-3",
      2: "p-4",
      3: "p-5",
      4: "p-6",
      5: "p-8",
      none: "p-0",
    },
    variant: {
      surface: "border border-sand-6 bg-sand-2",
      classic: "border border-sand-6 bg-sand-2 shadow-2",
      // Soft surface: translucent neutral border on the app background.
      soft: "border border-sand-a3 bg-sand-1",
      // FTR: Gold tinted surface for content that asks for attention, such as an
      // open review comment.
      gold: "border border-gold-5 bg-gold-3",
      ghost: "",
    },
    // FTR: Hover/active affordance for clickable cards, and the containing block
    // for a CardLink / CardButton ::after. Look only; the card stays a div.
    interactive: {
      true: "relative cursor-pointer transition-colors",
      false: "",
    },
  },
  compoundVariants: [
    { variant: ["surface", "classic", "soft"], interactive: true, class: "hover:bg-sand-3 active:bg-sand-4" },
    { variant: "gold", interactive: true, class: "hover:border-gold-6 hover:bg-gold-4 active:bg-gold-5" },
    { variant: "ghost", interactive: true, class: "hover:bg-sand-3 active:bg-sand-4" },
  ],
  defaultVariants: {
    size: 1,
    variant: "surface",
    interactive: false,
  },
});

// FTR: Negates the card's padding so content bleeds to its edges. The negative
// margin must match the card's resolved padding (1→3, 2→4, 3→5, 4→6, 5→8), so
// the matrix is keyed on the padding (from context) and side. `padding="none"`
// has nothing to negate. `overflow-hidden` clips bled media.
export const cardInset = tv({
  base: "overflow-hidden",
  variants: {
    padding: { 1: "", 2: "", 3: "", 4: "", 5: "", none: "" },
    side: { all: "", x: "", y: "", top: "", bottom: "" },
  },
  compoundVariants: [
    { padding: 1, side: "all", class: "-m-3" },
    { padding: 1, side: "x", class: "-mx-3" },
    { padding: 1, side: "y", class: "-my-3" },
    { padding: 1, side: "top", class: "-mx-3 -mt-3 mb-3" },
    { padding: 1, side: "bottom", class: "-mx-3 -mb-3 mt-3" },
    { padding: 2, side: "all", class: "-m-4" },
    { padding: 2, side: "x", class: "-mx-4" },
    { padding: 2, side: "y", class: "-my-4" },
    { padding: 2, side: "top", class: "-mx-4 -mt-4 mb-4" },
    { padding: 2, side: "bottom", class: "-mx-4 -mb-4 mt-4" },
    { padding: 3, side: "all", class: "-m-5" },
    { padding: 3, side: "x", class: "-mx-5" },
    { padding: 3, side: "y", class: "-my-5" },
    { padding: 3, side: "top", class: "-mx-5 -mt-5 mb-5" },
    { padding: 3, side: "bottom", class: "-mx-5 -mb-5 mt-5" },
    { padding: 4, side: "all", class: "-m-6" },
    { padding: 4, side: "x", class: "-mx-6" },
    { padding: 4, side: "y", class: "-my-6" },
    { padding: 4, side: "top", class: "-mx-6 -mt-6 mb-6" },
    { padding: 4, side: "bottom", class: "-mx-6 -mb-6 mt-6" },
    { padding: 5, side: "all", class: "-m-8" },
    { padding: 5, side: "x", class: "-mx-8" },
    { padding: 5, side: "y", class: "-my-8" },
    { padding: 5, side: "top", class: "-mx-8 -mt-8 mb-8" },
    { padding: 5, side: "bottom", class: "-mx-8 -mb-8 mt-8" },
  ],
  defaultVariants: {
    padding: 1,
    side: "all",
  },
});

// FTR: Stretched card hit target (CardLink / CardButton). ::after is positioned
// against the interactive Card; do not make this relative or the overlay
// shrinks to the label. Unstyled — not the underlined Link recipe.
export const cardLink = tv({
  base: [
    "min-w-0 cursor-pointer pointer-events-auto disabled:cursor-default",
    "after:absolute after:inset-0 after:content-['']",
    "outline-none focus-visible:ring-2 focus-visible:ring-sand-8 focus-visible:ring-offset-1 focus-visible:ring-offset-sand-1",
  ],
});

export const cardSkeleton = tv({
  base: "block w-full animate-pulse rounded-4 bg-sand-3",
  variants: {
    size: {
      1: "h-20",
      2: "h-24",
      3: "h-28",
      4: "h-32",
      5: "h-40",
    },
  },
  defaultVariants: {
    size: 1,
  },
});
