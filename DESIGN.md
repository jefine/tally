---
name: Tally
description: Quiet Workspace — a Notion & Obsidian inspired minimalist, offline-first personal work control plane.
colors:
  canvas-ground: "#FFFFFF"
  surface-subtle: "#F7F7F5"
  surface-card: "#FFFFFF"
  surface-hover: "#EFEFED"
  border-hairline: "#E8E8E5"
  border-strong: "#D3D3CE"
  ink-primary: "#1F1F1E"
  ink-secondary: "#5C5C57"
  ink-muted: "#595955"
  btn-primary: "#1F1F1E"
  btn-primary-hover: "#373734"
  accent-blue: "#2383E2"
  accent-blue-hover: "#1B6EC2"
  accent-blue-tint: "#EBF5FE"
  accent-blue-ink: "#1565B8"
  on-accent: "#FFFFFF"
  issue-border: "#E8D5A3"
  issue-tint: "#FBF3DB"
  issue-ink: "#82530E"
  danger-ink: "#A62626"
  danger-tint: "#FDEBEB"
  success-ink: "#1C633D"
  success-tint: "#E8F5EE"
  prio-low: "#8E8E89"
  prio-high: "#D97706"
  prio-urgent: "#DC2626"
  dark-ground: "#191919"
  dark-subtle: "#202020"
  dark-card: "#262626"
  dark-hover: "#2F2F2F"
  dark-border: "#323232"
  dark-ink: "#E8E8E6"
  dark-secondary: "#A6A6A2"
  dark-muted: "#9E9E98"
  dark-accent: "#529CCA"
  dark-accent-ink: "#7EC0E8"
  dark-accent-tint: "#1B2D3A"
typography:
  display:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "1.75rem"
    fontWeight: 700
    lineHeight: 1.25
    letterSpacing: "-0.025em"
  auth:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: 1.3
    letterSpacing: "-0.02em"
  brand:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: "-0.02em"
  title:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "1.375rem"
    fontWeight: 700
    lineHeight: 1.35
    letterSpacing: "-0.02em"
  subhead:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 600
    lineHeight: 1.4
    letterSpacing: "-0.01em"
  heading:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "0.875rem"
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
    lineHeight: 1.25
    letterSpacing: "0em"
  label:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.3
    letterSpacing: "0em"
  micro:
    fontFamily: "IBM Plex Sans, PingFang SC, Hiragino Sans GB, Noto Sans CJK SC, Microsoft YaHei, system-ui, sans-serif"
    fontSize: "0.6875rem"
    fontWeight: 500
    lineHeight: 1.3
    letterSpacing: "0em"
  mono:
    fontFamily: "IBM Plex Mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.35
    letterSpacing: "0em"
rounded:
  xxs: "2px"
  xs: "3px"
  chip: "4px"
  tag: "5px"
  sm: "6px"
  md: "8px"
  lg: "10px"
  col: "12px"
  sheet: "16px"
  pill: "9999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
---

# Design System: Tally

## Overview

**Creative North Star: "Quiet Workspace"**

Tally is an Operate-mode personal work control plane inspired by Notion and Obsidian: pure white paper light mode with whisper warm-alabaster column surfaces, neutral charcoal dark mode, dual Board/List views, and a centered document modal ("Center Peek") with one-click full-page expansion.

## Colors

- **Light Mode (Notion Paper)**: Pure white canvas (`#FFFFFF`), warm alabaster subtle containers (`#F7F7F5`), whisper hairlines (`#E8E8E5`), warm graphite ink & primary actions (`#1F1F1E`), and restrained Notion blue (`#2383E2`) strictly for focus, links, active states, and progress.
- **Dark Mode (Obsidian Charcoal)**: True neutral charcoal ground (`#191919`), subtle beds (`#202020`), elevated sheets (`#262626`), hairlines (`#323232`), crisp off-white ink (`#E8E8E6`), and muted steel blue (`#529CCA`).
- **Uniform Card Surface**: All cards rest on clean `#FFFFFF` (light) / `#262626` (dark) with `1px` hairlines — semantic types (`quick`, `issue`, `project`) use soft low-saturation Notion tags instead of full-card color washes.

## Layout & Interactions

- **Single-Row Minimal Topbar**: Translucent single-row sticky header with brand, date/summary, command-style search (`/`), primary `+ 记一条`, and settings/theme icons.
- **Inline View Bar**: Notion-style view/filter tabs (`全部` / `琐事催办` / `现场反馈` / `推进项目` / `待确认`) on the left, paired with a **看板 / 清单 (Board / List)** segmented switcher and `+ 新增列` on the right.
- **Compact 1-Line Briefing**: `此刻速览` defaults to a single-line summary strip showing live pill counts (`到期/琐事`, `静置`, `催办/等待`, `待讨论`), expanding into the 4-column quick-jump grid on click.
- **Centered Document Modal ("Center Peek")**: Clicking any card or list row opens a centered document modal (`max-width: 760px`) with an inline large title, hairline-divided metadata/markdown/refs/logs, and a header button to expand to a full-page reading/editing view (`max-width: 1060px`). On mobile (`< 640px`), modals adapt to bottom sheets.
