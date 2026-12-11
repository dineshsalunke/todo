# Backlog: vertical slices

Each slice is shippable on its own. It goes through every layer it touches: HTTP transport → go-kit endpoint → service → SQLite store (→ Valkey / job queue / MinIO when needed) → tests (unit + Gherkin e2e). Every slice also updates the OpenAPI spec and DBML for what it adds.

Stories are in [stories.md](stories.md). The design work (architecture, Gherkin, OpenAPI, DBML, test harness) comes first. Build slices start after it.

## M1 Core

| # | Slice | Stories | Depends on |
|---|---|---|---|
| S01 | **Walking skeleton**: go-kit service, config, SQLite migrations, Valkey client, liveness and readiness, request IDs, JSON logs, docker compose, CI | US-23, US-24 | design phase |
| S02 | Sign up | US-01 | S01 |
| S03 | Log in, plus JWT auth middleware | US-02 | S02 |
| S04 | Refresh tokens (rotation, reuse detection) and log out | US-02a | S03 |
| S05 | API keys: create, list, revoke, and auth by key | US-03 | S03 |
| S06 | Create and view a todo | US-05, US-06 | S03 |
| S07 | Update a todo and mark it done or not done | US-07, US-08 | S06 |
| S08 | Soft-delete a todo | US-09 | S06 |
| S09 | Projects: create, rename, list, and move todos between them | US-10, US-12 | S06 |
| S10 | Delete a project and its todos | US-11 | S09, S08 |
| S11 | Tags: manage tags and tag todos | US-13, US-14 | S06 |
| S12 | List todos with cursor paging | US-18 | S06 |
| S13 | Filter and sort todos | US-15, US-16 | S12, S09, S11 |
| S14 | Search todos (SQLite FTS5) | US-17 | S12 |
| S15 | Job queue and reminders on the log channel, with reschedule and cancel on every todo change | US-19 | S07, S08, job queue spike |
| S16 | Reminder lead time setting | US-04 | S15 |
| S17 | Webhook reminder channel (signed, retried) | US-20 | S15 |
| S18 | Read cache in Valkey, with invalidation on write | US-21 | S13 |
| S19 | Rate limiting per user and per API key | US-22 | S05 |
| S20 | Tracing across layers and jobs | US-25 | S15, observability spike |
| S21 | Metrics for requests and the job queue | US-26 | S15, observability spike |

## M2 Collaboration

| # | Slice | Stories | Depends on |
|---|---|---|---|
| S22 | Checklist items: add, edit, delete, check, uncheck | US-27, US-28 | M1 |
| S23 | Reorder checklist items | US-29 | S22 |
| S24 | Project invites: send, list, accept, decline | US-30, US-32 | M1 |
| S25 | Shared project access with view and edit roles, in reads, lists and search | US-33, US-35 | S24 |
| S26 | Single-todo invites, including the "moved into a project" rule | US-31 | S25 |
| S27 | Manage access: list, change role, remove (cache included) | US-34 | S25 |
| S28 | Reminders for owners and editors | US-35a | S25, S15 |

## M3 Media

| # | Slice | Stories | Depends on |
|---|---|---|---|
| S29 | MinIO setup, pre-signed upload link, confirm upload, with limits and type checks | US-36 | M1 |
| S30 | List and download attachments | US-37 | S29 |
| S31 | Delete attachments (background clean-up) | US-38 | S29 |
| S32 | Image thumbnails | US-39 | S29 |
| S33 | Video thumbnails (ffmpeg) | US-39 | S32 |
| S34 | Collaborator access to attachments (viewers read, editors manage) | US-35 | S29, M2 |

## M4 Recurring

| # | Slice | Stories | Depends on |
|---|---|---|---|
| S35 | Daily and weekly recurring todos | US-40 | M1 |

## Parallel lanes for fleet workers (M1)

After S06, three lanes can run side by side with little file overlap:
- **Auth lane:** S04, S05, S19
- **Todo lane:** S07, S08, S09, S10, S11
- **Finding lane:** S12, S13, S14, S18

The reminders lane (S15, S16, S17) starts once S07 and S08 are in. Tracing and metrics (S20, S21) close out M1.
