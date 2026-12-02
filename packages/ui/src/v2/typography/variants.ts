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

// FTR: Numbered type scale (text-1 … text-9). Each utility carries its paired
// font-size, line-height, and letter-spacing from the v2 theme. Shared across
// the typography primitives and their skeletons so placeholders match the real
// line height.
const size = {
  1: "text-1",
  2: "text-2",
  3: "text-3",
  4: "text-4",
  5: "text-5",
  6: "text-6",
  7: "text-7",
  8: "text-8",
  9: "text-9",
} as const;

// FTR: Shared look across Text and Heading: only their defaults differ.
const typographyVariants = {
  size,
  weight: {
    light: "font-light",
    regular: "font-normal",
    medium: "font-medium",
    bold: "font-bold",
  },
  align: {
    left: "text-left",
    center: "text-center",
    right: "text-right",
  },
  // FTR: Hue only; the resolved text step comes from the color × highContrast
  // compound variants below (step 11 low-contrast, step 12 high-contrast).
  // `faint` is a de-emphasized neutral (sand alpha 8) for fine-print metadata.
  // `current` emits no color class so the text inherits from its parent.
  color: {
    neutral: "",
    faint: "",
    current: "",
    gold: "",
    red: "",
    green: "",
    amber: "",
    sky: "",
    indigo: "",
  },
  highContrast: {
    true: "",
    false: "",
  },
};

const colorCompoundVariants = [
  { color: "neutral", highContrast: false, class: "text-sand-11" },
  { color: "neutral", highContrast: true, class: "text-sand-12" },
  // FTR: Faint metadata; a single de-emphasized step regardless of highContrast.
  { color: "faint", highContrast: false, class: "text-sand-a8" },
  { color: "faint", highContrast: true, class: "text-sand-a8" },
  { color: "gold", highContrast: false, class: "text-gold-11" },
  { color: "gold", highContrast: true, class: "text-gold-12" },
  { color: "red", highContrast: false, class: "text-red-11" },
  { color: "red", highContrast: true, class: "text-red-12" },
  { color: "green", highContrast: false, class: "text-green-11" },
  { color: "green", highContrast: true, class: "text-green-12" },
  { color: "amber", highContrast: false, class: "text-amber-11" },
  { color: "amber", highContrast: true, class: "text-amber-12" },
  { color: "sky", highContrast: false, class: "text-sky-11" },
  { color: "sky", highContrast: true, class: "text-sky-12" },
  { color: "indigo", highContrast: false, class: "text-indigo-11" },
  { color: "indigo", highContrast: true, class: "text-indigo-12" },
] as const;

export const text = tv({
  variants: typographyVariants,
  compoundVariants: [...colorCompoundVariants],
  defaultVariants: {
    size: 3,
    weight: "regular",
    color: "neutral",
    highContrast: false,
  },
});

export const heading = tv({
  variants: typographyVariants,
  compoundVariants: [...colorCompoundVariants],
  defaultVariants: {
    size: 6,
    weight: "bold",
    color: "neutral",
    highContrast: false,
  },
});

const skeletonBase = "inline-block animate-pulse select-none rounded-2 bg-sand-3 text-transparent";

export const textSkeleton = tv({
  base: skeletonBase,
  variants: {
    size,
  },
  defaultVariants: {
    size: 3,
  },
});

export const headingSkeleton = tv({
  base: skeletonBase,
  variants: {
    size,
  },
  defaultVariants: {
    size: 6,
  },
});

// FTR: Inline code (Radix "Code"). Accent-only (gold), matching the Figma. Soft is
// the default surface; extra hues are omitted until a consumer needs them.
export const code = tv({
  base: "inline font-mono rounded-1",
  variants: {
    size,
    weight: {
      regular: "font-normal",
      bold: "font-bold",
    },
    variant: {
      solid: "px-1",
      soft: "px-1",
      outline: "border px-1",
      ghost: "",
    },
    highContrast: {
      true: "",
      false: "",
    },
  },
  compoundVariants: [
    { variant: "soft", highContrast: false, class: "bg-gold-3 text-gold-11" },
    { variant: "soft", highContrast: true, class: "bg-gold-3 text-gold-12" },
    { variant: "solid", highContrast: false, class: "bg-gold-9 text-white" },
    { variant: "solid", highContrast: true, class: "bg-gold-12 text-gold-1" },
    { variant: "outline", highContrast: false, class: "border-gold-6 text-gold-11" },
    { variant: "outline", highContrast: true, class: "border-gold-6 text-gold-12" },
    { variant: "ghost", highContrast: false, class: "text-gold-11" },
    { variant: "ghost", highContrast: true, class: "text-gold-12" },
  ],
  defaultVariants: {
    size: 2,
    variant: "soft",
    weight: "regular",
    highContrast: false,
  },
});

export const codeSkeleton = tv({
  base: "inline-block animate-pulse select-none rounded-1 bg-sand-3 text-transparent",
  variants: {
    size,
  },
  defaultVariants: {
    size: 2,
  },
});
