# Tally — Product Context

## Platform
web

## Who It Is For
A single technical owner juggling multi-day engineering projects, rapid customer/factory field issues, and daily follow-ups/reminders across mobile phone, tablet, and desktop.

## Core Job
Act as a lightweight, self-hosted **control plane** separate from the data plane (Obsidian notes, GitHub/GitLab repos, PingCode tickets, OneDrive/Tencent/Aliyun drives, S3/R2 image host). Tally tracks only three things:
1. Where each active thread stands right now.
2. Small chores, timed customer messages, and follow-up nudges that must not slip.
3. External entry pointers (`refs`) telling you where the real files live.

## Hard Constraints
- Zero binary attachments stored in Tally (pure text SQLite + single zero-CGO Go binary).
- Zero external CDN dependencies in the embedded PWA frontend (100% offline-capable).
- Dynamic mutable columns (default 5: 琐事 & 催办, 现场反馈, 推进中, 以后再说, 已归档; Future & Done folded by default).
- Explicit 3-way kind separation: `quick` (chores/reminders/message copy + lightweight recurrence), `issue` (customer/factory field feedback + resolution summary searchable after archive), `project` (multi-day work + checklist + `5 分钟待讨论` + strict 1-level `parent_id` child items).
- Pull-only AI secretary gateway over HTTP with strict hard guardrails (no `DELETE`, no column/settings/auth mutation, no overwriting human-authored core fields, forced `needs_review=true` on creation).
- Multi-message staging inbox (`/api/inbox/stage` -> `/api/inbox/commit`) for collecting forwarded chat snippets before triggering capture.
- Standalone optional TOTP 2FA (password optional, default off) with revocable 90-day session cookies and per-IP brute-force rate limiting.
- Restrained, legible, zero-slop utility interface aligned with Impeccable Operate mode.
