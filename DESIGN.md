---
name: Probo
description: A quiet sand desk for compliance work, with color only for status and action.
colors:
  sand-1: "#fdfdfc"
  sand-2: "#f9f9f8"
  sand-3: "#f1f0ef"
  sand-4: "#e9e8e6"
  sand-5: "#e2e1de"
  sand-6: "#dad9d6"
  sand-7: "#cfceca"
  sand-8: "#bcbbb5"
  sand-9: "#8d8d86"
  sand-10: "#82827c"
  sand-11: "#63635e"
  sand-12: "#21201c"
  indigo-3: "#edf2fe"
  indigo-9: "#3e63dd"
  indigo-10: "#3358d4"
  indigo-11: "#3a5bc7"
  indigo-12: "#1f2d5c"
  gold-3: "#f2f0e7"
  gold-5: "#e1dccf"
  gold-9: "#978365"
  gold-10: "#8c7a5e"
  gold-11: "#71624b"
  green-3: "#e6f6eb"
  green-9: "#30a46c"
  green-11: "#218358"
  red-3: "#feebec"
  red-9: "#e5484d"
  red-11: "#ce2c31"
  amber-3: "#fff7c2"
  amber-9: "#ffc53d"
  amber-12: "#4f3422"
  sky-3: "#e1f6fd"
  sky-9: "#7ce2fe"
  sky-12: "#1d3e56"
  lime-9: "#e6ff03"
  linear: "#5e6ad2"
  white: "#ffffff"
  black: "#000000"
typography:
  display:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "3.75rem"
    lineHeight: "3.75rem"
    letterSpacing: "-0.025em"
  headline:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 500
    lineHeight: "1.875rem"
    letterSpacing: "-0.00625em"
  title:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 500
    lineHeight: "1.75rem"
    letterSpacing: "-0.005em"
  body:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: "1.5rem"
    letterSpacing: "0em"
  label:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: "1.25rem"
    letterSpacing: "0em"
rounded:
  "1": "0.1875rem"
  "2": "0.25rem"
  "3": "0.375rem"
  "4": "0.5rem"
  "5": "0.75rem"
  "6": "1rem"
components:
  button-solid:
    backgroundColor: "{colors.gold-9}"
    textColor: "{colors.white}"
    typography: "{typography.label}"
    rounded: "{rounded.2}"
    padding: "0 12px"
    height: "32px"
  button-solid-hover:
    backgroundColor: "{colors.gold-10}"
    textColor: "{colors.white}"
  button-action:
    backgroundColor: "{colors.indigo-9}"
    textColor: "{colors.white}"
    typography: "{typography.label}"
    rounded: "{rounded.2}"
    padding: "0 12px"
    height: "32px"
  button-action-hover:
    backgroundColor: "{colors.indigo-10}"
    textColor: "{colors.white}"
  button-soft:
    backgroundColor: "{colors.sand-3}"
    textColor: "{colors.sand-11}"
    typography: "{typography.label}"
    rounded: "{rounded.2}"
    padding: "0 12px"
    height: "32px"
  button-outline:
    textColor: "{colors.sand-11}"
    typography: "{typography.label}"
    rounded: "{rounded.2}"
    padding: "0 12px"
    height: "32px"
  button-ghost:
    textColor: "{colors.sand-11}"
    typography: "{typography.label}"
    rounded: "{rounded.2}"
    padding: "0 12px"
    height: "32px"
  button-ghost-active:
    backgroundColor: "{colors.sand-3}"
    textColor: "{colors.sand-12}"
    typography: "{typography.label}"
    rounded: "{rounded.2}"
    padding: "0 12px"
    height: "32px"
  badge-soft:
    backgroundColor: "{colors.sand-3}"
    textColor: "{colors.sand-11}"
    rounded: "{rounded.1}"
    padding: "2px 6px"
  card-surface:
    backgroundColor: "{colors.sand-2}"
    textColor: "{colors.sand-12}"
    rounded: "{rounded.4}"
    padding: "12px"
  input-surface:
    backgroundColor: "{colors.sand-1}"
    textColor: "{colors.sand-12}"
    typography: "{typography.label}"
    rounded: "{rounded.2}"
    padding: "0 8px"
    height: "32px"
---

# Design System: Probo

## Overview

**Creative North Star: "The Audit Desk"**

The Audit Desk is a place to keep a record, not a place to perform. The page is warm paper. Chrome stays quiet: medium-weight Inter, small corners, no decorative fill. A color appears when a record has a status, or when the person at the desk needs to act.

This is the v2 theme. Sand is the paper, indigo is the action, and a single lime step is the brand wash. Numbered scales do the work: twelve color steps, nine type steps, six radii. The employee portal and the compliance portal run this theme, and new console surfaces use it. The confirmed visual refusal is the older forest-green console theme. A new screen does not take its text color, its tokens, or its green-black.

Density is the density of a review. The default control is 32px tall, body text is 16px, and a card is one sand step off the page with a hairline border. The page is flat. A shadow shows up only to separate a layer that is not the page: a classic control, a menu, a dialog. It is a separator, not a mood.

**Key Characteristics:**

- Warm paper neutrals, with hue reserved for status and action
- Numbered scales: color steps 1–12, type steps 1–9, radius steps 1–6
- Quiet controls: medium weight, small radius, color steps instead of decoration
- A flat page; a shadow only separates a floating layer
- Dark mode flips the same steps; the older forest-green theme stays out

## Colors

The desk is Paper Sand. Hue is rare, and each hue is a 12-step scale with one job per step. The hex values below are the light-mode source. A `.dark` class on an ancestor swaps the same variables. Wide-gamut displays get the theme's P3 overrides of those same variables. Components do not write a second palette.

### Primary

- **Action Indigo** (`indigo-9`, #3e63dd): the solid fill for the action on the desk, with white text. The hovered solid is `indigo-10`. A quiet action uses the step-3 wash (`indigo-3`) with `indigo-11` text.

### Secondary

- **Acid Lime** (`lime-9`, #e6ff03): one step, not a scale. It is a radial wash behind a header or an auth panel, faded out to the page. In dark mode the same hue drops to lightness 0.50 so it does not bloom. It is not a button fill and not body text.

### Tertiary

- **Warm Gold** (`gold-9`, #978365): the kit's default solid button, white text, hovering to `gold-10`. The same hue tints a surface that asks for attention, such as an open review comment: `gold-3` fill, `gold-5` border.

### Neutral

- **Paper** (`sand-1`, #fdfdfc): the page.
- **Paper sheet** (`sand-2`, #f9f9f8): cards and surface controls.
- **Element** (`sand-3`, #f1f0ef): the resting tint of a soft control. Hover moves to `sand-4`, pressed to `sand-5`.
- **Hairline** (`sand-6`, #dad9d6): subtle borders. The default control border and focus ring use `sand-7` and `sand-8`.
- **Solid sand** (`sand-9`, #8d8d86): a neutral solid fill. Hover is `sand-10`.
- **Quiet text** (`sand-11`, #63635e): secondary text and the label on a soft or outline control.
- **Ink** (`sand-12`, #21201c): primary text and the label of a selected control.

Status uses the same steps on its own hue. Success green (`green-9`, #30a46c) for a positive solid, with `green-3` / `green-11` for a soft status. Danger red (`red-9`, #e5484d; soft `red-3` / `red-11`). Warning amber (`amber-9`, #ffc53d) and info sky (`sky-9`, #7ce2fe) are light solids: their text is the step-12 ink of that hue (`amber-12`, `sky-12`), not white. Linear (`linear`, #5e6ad2) is one solid for Linear integration, not a Probo scale.

**The Step Rule.** Every hue runs twelve steps. Steps 1–2 are the page, 3–5 are controls, 6–8 are borders and focus, 9–10 are solid fills, 11–12 are text. A text step is never a fill, except a high-contrast solid, which uses step 12 as the fill and step 1 as the text.

**The Rare Color Rule.** Sand carries the screen. A hue appears for a status, an action, the gold attention tint, or the lime wash.

## Typography

**Display / body font:** Inter Variable (with ui-sans-serif, system-ui, sans-serif)
**Label weight:** medium (500) on controls and headings; regular (400) on reading text
**Mono:** Menlo (with Consolas, Liberation Mono, Monaco, monospace)

**Character:** One sans for the whole desk. Sizes are numbered steps, each with its own line-height and tracking. The face is quiet. Medium weight does the emphasis, not a second family.

### Hierarchy

- **Display** (step 9, 60px, line-height 60px, tracking -0.025em): hero only. Weight is not bound to the step.
- **Headline** (medium, step 6, 24px, line-height 30px, tracking -0.00625em): the page heading.
- **Title** (medium, step 5, 20px, line-height 28px, tracking -0.005em): a section heading.
- **Body** (regular, step 3, 16px, line-height 24px): reading text. Dense tables and secondary copy use step 2 (14px).
- **Label** (medium, step 2, 14px, line-height 20px): buttons, fields, and field labels. Captions and the default badge use step 1 (12px, tracking 0.0025em).

Steps 4 (18px), 7 (28px), and 8 (35px) sit between these roles. Weights available on any step are light (300), regular (400), medium (500), and bold (700).

**The Numbered Type Rule.** Use type steps 1–9. A t-shirt size or a one-off pixel size is outside the desk.

## Layout

The kit does not define a page grid or its own breakpoints. Spacing is the framework's 4px scale. A default card pads 12px. A default control is 32px tall, with 12px of horizontal padding and an 8px gap. The page is Paper (`sand-1`). A sheet on that page is `sand-2`. Control sizes run 24px, 32px, 40px, and 48px, and the type step and radius move with that size.

## Elevation & Depth

The page is flat. Depth is a sand step: the page, then a sheet, then a hovered control. A shadow is a separator for a layer that is not the page. The default card and the default button have no shadow. The classic variant, menus, and dialogs add one. The shadow is sand-tinted, so the same token flips in dark mode. It is not a glow.

### Shadow Vocabulary

- **Separator** (step 2): classic buttons and classic cards. A 1px sand ring plus a short drop.
- **Menu** (step 3): dropdowns and popovers.
- **Dialog** (step 4): dialogs.
- **Overlay** (steps 5 and 6): larger overlays, then the highest layer.
- **Recess** (inset steps 1–3): the classic field, which sits slightly into the page.

Stacks are sand-alpha and black-alpha layers. The full values live in the sidecar.

**The Flat Page Rule.** A resting surface is a sand step and a hairline. A shadow only separates a layer that floats above the page.

Stacking follows the same numbered habit. Local overlap is step 1, sticky chrome is step 2 (10), menus are step 3 (30), backdrops are step 4 (40), dialogs are step 5 (50), and toasts are step 6 (60).

## Shapes

Corners are small and tied to the control. The smallest badge is 3px. Buttons and fields at the default size, and badges one step up, are 4px. Larger buttons are 6px. Cards grow from 8px to 12px to 16px as the card size grows. A true circle stays fully round. Borders are hairlines: `sand-6` on a card, `sand-7` on an outline button, a translucent sand alpha on a field.

**The Bound Radius Rule.** Radius comes from the component's size. It is not a per-screen choice.

## Components

Quiet and exact. Medium weight, a small radius, and a color step. Hover moves one step up the same hue. Focus is a 2px `sand-8` ring, 1px outside the control, on a `sand-1` offset. Disabled drops to 50% opacity and ignores the pointer.

### Buttons

- **Shape:** 4px at the default 32px size (6px at 40px and 48px). Horizontal padding 12px. Label is step 2, medium.
- **Solid:** the default. Warm Gold fill, white text, transparent border. Hover is `gold-10`. There is no shadow.
- **Action:** the same solid treatment in Action Indigo when the control is the action on the desk.
- **Classic:** the solid button plus the separator shadow.
- **Soft:** `sand-3` fill, `sand-11` text. Hover is `sand-4`.
- **Surface:** `sand-2` fill, `sand-6` border, `sand-11` text. Hover fills `sand-3`.
- **Outline:** transparent, `sand-7` border, `sand-11` text. Hover fills `sand-3`.
- **Ghost:** transparent until hover, then `sand-3`. Selected navigation keeps `sand-3` and switches the label to Ink.
- **High contrast:** a solid becomes the step-12 fill with step-1 text. Tinted variants bump the label to step 12.
- Amber and sky solids keep that hue's step-12 text. Every other solid uses white.

### Chips

Badges are status, not buttons. The default is soft, neutral, 12px type, 3px radius, padding 2px 6px: `sand-3` with `sand-11` text. A status swaps the hue and keeps the steps: green, red, amber, or sky, soft or solid. Solid amber and sky use step-12 text.

### Cards / Containers

- **Corner style:** 8px at the default size, 12px, then 16px as the card grows.
- **Background:** `sand-2` for surface and classic. Soft is `sand-1` with a translucent sand border. Ghost has no chrome.
- **Shadow strategy:** none on the default surface. Classic adds the separator.
- **Border:** 1px `sand-6`, except the gold attention card.
- **Internal padding:** 12px at the default size, then 16px, 20px, 24px, and 32px.
- **Attention:** Warm Gold, `gold-3` fill and `gold-5` border, for something that asks to be read, such as an open review comment.

### Inputs / Fields

- **Style:** 32px tall at the default, 4px radius, Paper fill, translucent sand border, Ink text, quiet placeholder.
- **Focus:** the same 2px `sand-8` ring as a button.
- **Classic:** the surface field plus a recessed inset shadow.
- **Soft:** a `gold-3` tint and no border. The accent that ships on a field is gold.
- **Error / disabled:** the error message is step 1 in a red alpha. Disabled is 50% opacity.

### Navigation

Navigation is a row of ghost buttons. The current item keeps the `sand-3` tint and Ink. The rest stay transparent with `sand-11` until hover. The compliance portal top bar is this pattern.

## Do's and Don'ts

### Do:

- **Do** build chrome from the sand steps, and spend a hue on status or action.
- **Do** use type steps 1–9, radius steps 1–6, and the framework's 4px spacing scale.
- **Do** let `.dark` flip the scales. Write the light step and stop.
- **Do** keep Acid Lime as a wash behind a header or an auth panel.
- **Do** use white text on solid gold, indigo, green, red, and sand, and step-12 text on solid amber and sky.

### Don't:

- **Don't** use the older forest-green console theme, its text tokens, or its green-black (`#141e12`).
- **Don't** hardcode a hex, a t-shirt type size, `rounded-lg`, or `shadow-md`.
- **Don't** fill a control with a text step (11 or 12), except a high-contrast solid, which uses step 12 with step-1 text.
- **Don't** use Acid Lime as a button fill or as body text.
- **Don't** put a shadow on a resting card or a default button. A shadow only separates a floating layer.
- **Don't** base console design critique on mobile UI/UX.
