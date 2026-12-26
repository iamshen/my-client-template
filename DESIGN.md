---
name: "Calm Monochrome Precision"
version: "1.0"
spec: "https://getdesign.md/"
description: "Native surfaces, quiet hierarchy and explicit actions across three platforms."
colors:
  light:
    Background: "oklch(100% 0 0)"
    Surface: "oklch(98% 0 0)"
    Muted: "oklch(95% 0 0)"
    Hover: "oklch(91% 0 0)"
    Border: "oklch(86% 0 0)"
    Text: "oklch(18% 0 0)"
    Secondary: "oklch(47% 0 0)"
    Accent: "oklch(24% 0 0)"
    OnAccent: "oklch(100% 0 0)"
  dark:
    Background: "oklch(19% 0 0)"
    Surface: "oklch(23% 0 0)"
    Muted: "oklch(28% 0 0)"
    Hover: "oklch(34% 0 0)"
    Border: "oklch(39% 0 0)"
    Text: "oklch(96% 0 0)"
    Secondary: "oklch(74% 0 0)"
    Accent: "oklch(92% 0 0)"
    OnAccent: "oklch(19% 0 0)"
typography:
  family: "system-ui, sans-serif"
  weights: [300, 400]
  sizes: [12, 14, 18, 24]
spacing:
  unit: 4
  scale: [4, 8, 12, 16, 20, 24, 32]
radii:
  small: 4
  control: 8
  surface: 12
motion:
  fast: "130ms ease-out"
  fade: "140ms ease-out"
  spring: "200ms bounce 0"
  panel: "220ms bounce 0"
---

# Calm Monochrome Precision

Use whitespace to separate tasks. Keep navigation on Surface, content on Background, selections on Accent with OnAccent text. Reserve Border for a real boundary. A critical state needs a readable label, an actionable next step and, when useful, a distinct symbol.

## Native mapping

Desktop uses style.Oklch(L/100, 0, 0). SwiftUI AppPalette and Compose AppPalette use the same token with a lowercase initial. Convert neutral lightness to 8-bit sRGB by rounding 255 × (1.055 × L^1.25 − 0.055) for these tiers, with L in [0,1]. Apply one value to all three channels.

| Desktop | iOS / Android | Light byte | Dark byte |
|---|---|---:|---:|
| Background | background | 255 | 20 |
| Surface | surface | 248 | 29 |
| Muted | muted | 238 | 41 |
| Hover | hover | 225 | 56 |
| Border | border | 209 | 69 |
| Text | text | 18 | 242 |
| Secondary | secondary | 91 | 171 |
| Accent | accent | 31 | 228 |
| OnAccent | onAccent | 255 | 20 |

Change all three palettes together. Desktop uses logical pixels, iOS points and Android dp, with sp for Android type. Respect OS appearance and text scaling.

## Type and layout

Use exactly two roles. CoreText smoothing adds apparent weight, so desktop body is 300 and emphasis 400. On mobile use regular and medium. Body 14/20, detail 12/16, section 18/24 and title 24/32 on desktop. Track large titles at −0.15 px and leave body spacing natural. Prefer native text styles on mobile. Use TabularNums (tnum, monospacedDigit on iOS) for changing values. Keep digits and units together.

Use a single-line end ellipsis for navigation, middle truncation for paths and a full accessible name. Wrap errors, instructions and large accessibility text. Never truncate a primary decision or hide a state change. Increase row height when needed.

Use 4-unit steps. Compact gaps 8, standard 16, section 24. Controls use radius 8, surfaces 12 and keycaps 4. Touch targets are at least 44 pt or 48 dp. Keep normal surfaces flat. For a floating dialog use one shadow (0, 8, blur 24, black 12%) and a 30% scrim. Never nest raised cards.

## Interaction

Use the fast preset for hover and a 0.98 press scale. Fade only opacity. Use the zero-bounce spring for small changes and panel spring for dialogs with at most 8 units of travel. Reduced motion removes scale and translation. Animate only committed new events. Lucide icons use a 24×24 viewBox, 2 px rounded strokes and current text color. Label every icon-only action. Provide focus indication and Escape dismissal.

## Do / Don't

- Do use one clear primary action, native controls and progressive disclosure.
- Do verify both languages, dark appearance, keyboard focus and large text.
- Don't add decorative stripes, duplicate captions, badges without meaning, or color-only warnings.

## Agent Prompt Guide

“Build [task] in [existing view]. Reuse the closest component. Identify the main decision, remove redundant copy, specify empty/error behavior and assign stable keys. Map each color and spacing to this file. Keep focus order and accessible names. Test light/dark × en/zh-Hans, reduced motion and keyboard dismissal. Report platform differences and keep captures outside the tree.”
