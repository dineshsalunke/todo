# Backlog: vertical slices

Each slice is shippable on its own. It goes through every layer it touches: REST route at the edge → go-kit endpoint → gRPC call → owning service → Postgres store (→ Valkey / River jobs / events / SeaweedFS when needed) → tests (unit + Gherkin e2e). Every slice also updates the OpenAPI spec (edge), the proto files (if a gRPC call changes) and the owning service's DBML.

Stories are in [stories.md](stories.md). Architecture is in [platform.md](platform.md). The design work (Gherkin, OpenAPI, DBML, test harness) comes first. Build slices start after it.

**Service tags.** Each slice names the services it touches: `edge`, `identity`, `todo`, `notification`, `media`, `thumbnailer`. Stateless services run 2+ replicas, so every slice must be safe with several replicas and backward-compatible migrations (see platform.md).

**Flagged slices** (scope changed by the architecture; not re-planned here): S01, S01b, S03, S05, S14, S15, S16, S17, S18, S19, S20, S21, S24, S28, S29, S32, S33, S34. The reasons are in the notes under the tables.

## M1 Core

| # | Slice | Stories | Depends on |
|---|---|---|---|
| S01 | **Local platform**: k3d cluster with Tilt, Kustomize base and local overlay, Traefik ingress, CNPG operator and one shared cluster with `Database` resources (one database and role per service), Valkey and SeaweedFS via Helm, cert-manager, Barman Cloud backup and restore on SeaweedFS, NetworkPolicies. No docker compose. Includes the spikes: CNPG `Database` resources, backup and restore on SeaweedFS | none (platform only) | design phase |
| S01b | **Walking skeleton** (edge + one domain service, `identity`): one `go.mod`, `pkg/` shared libs, buf + oapi-codegen wiring, goose migrate Job, edge → identity gRPC call, per-service liveness and readiness, request IDs, JSON logs, CI. Includes the spike: pgx behind PgBouncer (Pooler) | US-23, US-24 | S01 |
| S02 | Sign up | US-01 | S01b |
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
| S14 | Search todos (Postgres full-text: `tsvector` column + GIN index) | US-17 | S12 |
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
| S29 | SeaweedFS setup (Helm), pre-signed upload link, confirm upload, with limits and type checks | US-36 | M1 |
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

## Notes on flagged slices

Services and scope changes the split and the new stack bring. Each slice keeps its stories; the owner of a slice should confirm the scope when it is picked up.

- **S01 and S01b** replace the old single walking-skeleton slice. S01 is the cluster and its dependencies (no Go service code); S01b is the monorepo, shared libraries and the first edge → identity call. Other slices still depend on "S01" in the sense of the platform, but their first build dependency is S01b.
- **S03 Log in and JWT middleware** (`edge`, `identity`): the JWT is signed in identity and validated in the edge. Auth middleware lives in the edge, not in each service.
- **S05 API keys** (`edge`, `identity`): auth by key is an edge call to identity `ValidateAPIKey` on every request, so a revoked key stops at once.
- **S14 Search** (`todo`): Postgres full-text instead of FTS5; must combine with filters, sort and keyset cursors.
- **S15, S16, S17 Reminders** (`todo`, `notification`): reminders live in notification with River jobs on its Postgres. `todo` writes `TodoChanged` events through an outbox; notification consumes them. S16 (lead time) and S17 (webhook) are notification-only plus edge routes. S15 also needs the outbox, relay and Valkey Streams from [job-queue.md](job-queue.md); consider a separate slice for the shared outbox library.
- **S18 Read cache** (`todo`, Valkey): replicas share the Valkey cache; invalidation stays inside `todo`.
- **S19 Rate limiting** (`edge`): token bucket in Valkey shared by all edge replicas; numbers proposed, not confirmed.
- **S20, S21 Tracing and metrics** (all services): now cover gRPC hops and event relays; the shared `pkg/obs` package comes from [observability.md](observability.md).
- **S24 Project invites** (`todo`, `identity`): invite by email calls identity `LookupUserByEmail`.
- **S28 Reminders for owners and editors** (`todo`, `notification`): `TodoChanged` and `AccessChanged` carry the recipient list.
- **S29 Media setup** (`media`, SeaweedFS): confirm presigned link behaviour on SeaweedFS in this slice.
- **S32, S33 Thumbnails** (`media`, `thumbnailer`): thumbnailer is a stateless worker with no database; it reads an event, reads and writes SeaweedFS, and calls `media.SetThumbnail`.
- **S34 Collaborator access to attachments** (`media`, `todo`): media calls todo `CheckAccess` per request.
- Not changed in scope: S02, S04, S06 to S13, S22, S23, S25 to S27, S30, S31, S35 (they still go through the edge and one owning service).
