---
name: Tally
description: The Field Ledger — a restrained, cool mineral-slate, offline-first personal work control plane.
colors:
  canvas-ground: "#F0F2F4"
  surface-chrome: "#E6EAEE"
  surface-card: "#FFFFFF"
  surface-hover: "#EBF0F3"
  border-hairline: "#D2D8DE"
  border-strong: "#B6C0CA"
  ink-primary: "#151B20"
  ink-secondary: "#48545F"
  ink-muted: "#586571"
  accent-teal: "#0F5C63"
  accent-teal-hover: "#0B464C"
  accent-teal-tint: "#E4F2F3"
  accent-teal-ink: "#0C4B51"
  on-accent: "#FFFFFF"
  on-accent-dark: "#101A1B"
  issue-border: "#DEC291"
  issue-tint: "#FDF7EC"
  issue-ink: "#784B0D"
  danger-ink: "#962727"
  danger-tint: "#FBECEB"
  success-ink: "#1A5D3B"
  success-tint: "#E7F4EC"
  dark-ground: "#121518"
  dark-chrome: "#181C20"
  dark-card: "#1F2429"
  dark-hover: "#272E35"
  dark-border: "#303841"
  dark-ink: "#EDF1F4"
  dark-secondary: "#BDC6CF"
  dark-muted: "#93A0AC"
  dark-accent: "#4CB5BE"
  dark-accent-ink: "#88DCE3"
  dark-accent-tint: "#163135"
typography:
  auth:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: 1.3
    letterSpacing: "-0.02em"
  title:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.35
    letterSpacing: "-0.02em"
  heading:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 600
    lineHeight: 1.4
    letterSpacing: "-0.01em"
  body:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.55
    letterSpacing: "0em"
  control:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 500
    lineHeight: 1.35
    letterSpacing: "0em"
  label:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.3
    letterSpacing: "0.01em"
  micro:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "0.6875rem"
    fontWeight: 500
    lineHeight: 1.3
    letterSpacing: "0.01em"
  mono:
    fontFamily: "IBM Plex Mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.35
    letterSpacing: "0em"
rounded:
  xs: "2px"
  chip: "4px"
  mark: "5px"
  sm: "6px"
  md: "10px"
  lg: "12px"
  col: "14px"
  sheet: "16px"
  pill: "9999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
components:
  button-primary:
    backgroundColor: "{colors.accent-teal}"
    textColor: "{colors.on-accent}"
    rounded: "{rounded.sm}"
    padding: "6px 12px"
  button-primary-hover:
    backgroundColor: "{colors.accent-teal-hover}"
  button-secondary:
    backgroundColor: "{colors.surface-card}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.sm}"
    padding: "6px 12px"
  chip-filter:
    backgroundColor: "{colors.surface-card}"
    textColor: "{colors.ink-secondary}"
    rounded: "{rounded.pill}"
    padding: "4px 11px"
  chip-filter-active:
    backgroundColor: "{colors.accent-teal}"
    textColor: "{colors.on-accent}"
  card-item:
    backgroundColor: "{colors.surface-card}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.lg}"
    padding: "11px 13px"
---

# Design System: Tally

## Overview

**Creative North Star: "The Field Ledger"**

Tally is an Operate-mode personal work control plane designed to feel like a calm, crisp mineral-slate engineering ledger rather than a noisy SaaS kanban or default cream template. Cool mineral-slate chrome frames pure white hairline-bordered card sheets in daylight, switching smoothly to slate-charcoal in dark mode.

Visual ambition is expressed through precision, typographic clarity, and effortless task scanning — never decorative fluff, neon accents, or dashboard gimmickry.

**Key Characteristics:**
- Offline-first self-hosted typography and unified crisp 15px–16px stroke SVG icons (no CDNs, no emoji icons).
- Cool mineral-slate ground paired with crisp hairline-framed white cards (flat elevation at rest).
- Single disciplined primary accent (Deep Petrol Teal) reserved for primary actions, active filters, focus rings, and selection states.
- Clear 3-way visual distinction between `quick`, `issue`, and `project` via subtle full borders, soft tints, and consistent leading icon badges.

## Colors

The palette pairs cool architectural slate-gray neutrals with Deep Petrol Teal and restrained semantic amber for field issues, calibrated for >= 4.5:1 body text contrast.

### Primary
- **Deep Petrol Teal** (`#0F5C63` light / `#4CB5BE` dark): Primary action buttons, active filter pill, focus outline, selection highlights, and `needs_review` dashed frames.
- **Deep Petrol Teal Hover** (`#0B464C`): Hover and pressed feedback on primary buttons.
- **Teal Wash** (`#E4F2F3` light / `#163135` dark): Soft selection tint, active chips, and parent-link badges.

### Secondary
- **Field Issue Amber** (`#784B0D` ink, `#FDF7EC` tint, `#DEC291` border): Full-perimeter distinction for `issue` (customer/factory field feedback) cards and stale unclosed indicators.

### Neutral
- **Mineral Slate Ground** (`#F0F2F4` light / `#121518` dark): Main app canvas.
- **Ledger Chrome** (`#E6EAEE` light / `#181C20` dark): Sticky top bar, filter controls, column beds, and folded bottom shelf.
- **Clean Card Sheet** (`#FFFFFF` light / `#1F2429` dark): Primary item cards, input fields, drawers, and modals.
- **Slate Hairline** (`#D2D8DE` light / `#303841` dark): Single elevation rule borders and internal drawer dividers.
- **Slate Ink / Secondary / Muted** (`#151B20` / `#48545F` / `#586571` light; `#EDF1F4` / `#BDC6CF` / `#93A0AC` dark): Strict high-contrast text hierarchy.

### Named Rules
**The Restrained Ink Rule.** Color serves status and action only — never decoration. At rest, > 85% of the viewport stays neutral slate, white, and ink.

## Typography

A single sans-serif family carries headings, navigation, controls, and prose (`IBM Plex Sans` falling back to system CJK sans fonts — never `Inter`). `IBM Plex Mono` is used strictly for tabular data tokens: item IDs (`T-101`), timestamps, local file paths, backup filenames, and 6-digit TOTP codes.

## Layout

- **Desktop (>= 1024px)**: Sticky compact top bar + slim filter bar + collapsible briefing strip + responsive multi-column board grid + folded shelf below for `以后再说` and `已归档`.
- **Tablet (640px – 1023px)**: Adaptive multi-column grid with compact search bar.
- **Mobile (< 640px)**: Structural switch to a single-column sticky tab bar (one tap per column) with a bottom-right floating `+` action button and bottom-sheet drawers.

## Elevation & Depth

**The Single-Elevation Rule.** Resting cards declare depth strictly with a `1px` hairline border — never a `1px` border combined with a wide drop shadow. Floating overlays (detail drawer, quick-capture sheet, settings sheet, toast) use a soft offset shadow (`0 18px 48px rgba(21, 27, 32, 0.16)`).

## Shapes

- Cards use `12px`, column beds `14px`, mobile bottom sheets `16px`.
- Controls, inputs, and buttons use `6px` corners (`4px` for compact chips/badges inside cards).
- Filter chips and compact status badges use full pill radii (`9999px`).

## Components

- **Standard (`project`)**: `1px solid` hairline border on white sheet; displays subtask progress bar, highlighted `5 分钟待讨论` rows, `waiting_on`, child count pill, and compact `refs` bar.
- **Field Issue (`issue`)**: Full `1px solid` warm amber border (`#DEC291`) with soft tint badge showing customer/factory `source`, optional `静置 N 天` alert pill, latest log line, and inline **解决并归档** trigger.
- **Quick Chore (`quick`)**: Compact vertical footprint; displays due/overdue badge, repeat pill, optional parent link (`T-103`), and inline **复制文案** / **复制并归档** / **完成本期** actions.
- **Draft (`needs_review`)**: Dashed teal full border with inline **确认采纳** and **丢弃** controls.

## Do's and Don'ts

### Do:
- **Do** use unified outline SVG icons (`stroke-width: 1.75`) everywhere.
- **Do** enforce `tabular-nums` on IDs, counters, due dates, and TOTP codes.
- **Do** provide hover, focus-visible, active, disabled, empty, and error states.
- **Do** maintain >= 4.5:1 text contrast on light and dark surfaces and tinted badges.

### Don't:
- **Don't** use one-sided colored accent bars (`border-left: 3px solid ...`) on rounded cards.
- **Don't** use emoji characters as UI icons.
- **Don't** add eyebrow/kicker labels above headings.
- **Don't** nest bordered cards inside bordered cards inside drawers.
- **Don't** load external CDNs (Tailwind, icon packs, Google Fonts).
