# Platform and architecture

Current decided state (see the board's decision list in `.claude/fleet/board.md`). Tags: **[verified]** = checked against a primary source on 2026-12-11; **[inferred]** = reasoned, not tested; **[unmeasured]** = no numbers yet. Research notes behind this are in `.claude/fleet/reports/R03-platform.md`.

## Decisions at a glance

| Area | Decision |
|---|---|
| Services | edge, identity, todo (incl. sharing), notification, media, thumbnailer (stateless worker) |
| Public API | REST only at the edge (`api/openapi.yaml`); gRPC between services (`api/proto/<svc>/v1/*.proto`) |
| Database | Postgres via CloudNativePG; one cluster, one database and one role per service; no service reads another's database |
| Object store | SeaweedFS (S3 API) |
| Ingress / gateway | Traefik (k3d built-in) for TLS and routing; own go-kit edge behind it |
| Service-to-service security | plain gRPC plus NetworkPolicies in v1; mTLS in v2 |
| Events and jobs | outbox in each service's Postgres, relay to Valkey Streams; River jobs on Postgres. Details: [job-queue.md](job-queue.md) |
| Observability | OTel SDK, direct OTLP, VictoriaMetrics, Jaeger. Details: [observability.md](observability.md) |
| Rollouts | seconds of downtime are fine in v1; stateless services run 2+ replicas |
| Environment | local k3d only: Tilt, Kustomize for our manifests, Helm for Valkey, SeaweedFS and the CNPG operator |
| Load tests | k6; rate-limit and k6 numbers are **proposed** until the user confirms them |

## 1. Service split, checked against the stories

```
client ─REST─▶ Traefik ─▶ edge ─gRPC─▶ identity      (Postgres db, signs JWTs)
                            │  ─gRPC─▶ todo          (Postgres db + full-text, owns sharing)
                            │  ─gRPC─▶ notification  (Postgres db, owns reminders + channels)
                            └─gRPC─▶ media           (Postgres db) ◀─ thumbnailer (stateless)
events: todo/identity/media ▶ outbox ▶ relay ▶ Valkey Streams ▶ notification, thumbnailer
```

**The edge is the only REST server.** It owns the OpenAPI contract, JWT and API-key auth, rate limiting, request IDs and the one error shape. Domain services speak gRPC only.

| Service | Owns | Serves (stories) | Sync gRPC it offers | Events |
|---|---|---|---|---|
| **edge** | nothing durable (Valkey for limits) | all REST routes, health | calls the others | none |
| **identity** | users, password hashes, refresh sessions, API keys | sign up, login, refresh, logout, API keys (US-01..03, 02a) | `ValidateAPIKey`, `LookupUserByEmail`, `GetPublicKey` | `UserCreated` |
| **todo** | todos, projects, tags, checklists, invites, shares, search index | todos, projects, tags, find/filter/search, checklists, sharing (US-05..18, 27..35) | `CheckAccess(user, todo)` | `TodoChanged` (due, done, deleted, recipients = owner + editors), `AccessChanged`, `ProjectDeleted` |
| **notification** | reminders, lead time, webhook URL, delivery log | lead time, webhook settings (US-04, 19, 20) | none | consumes todo and identity events |
| **media** | attachment rows, counters, thumbnail state | upload link, confirm, list, download, delete (US-36..38) | `SetThumbnail` | `AttachmentConfirmed`, `AttachmentDeleted` |
| **thumbnailer** | nothing (ffmpeg) | none | none | consumes `AttachmentConfirmed`; reads and writes SeaweedFS; calls `media.SetThumbnail` |

### Cross-service stories: the call or event for each
| Story | Mechanism |
|---|---|
| US-30 invite by email, 404 if unknown | todo calls identity `LookupUserByEmail` (sync) |
| US-19, US-35a reminders for owner and editors at their own lead time | `TodoChanged` carries recipient ids; notification reschedules per recipient; `AccessChanged` updates recipients |
| US-09, US-11 cancel reminders on delete | `ProjectDeleted` plus one `TodoChanged{deleted}` per todo, written to the outbox in the same transaction as the change |
| US-04 lead time change | notification only |
| US-01 lead time starts at 15 min | notification applies 15 min when no row exists, so sign-up needs no event |
| US-03 revoked key returns 401 at once | edge calls identity `ValidateAPIKey` per request; no edge cache until measured, later a Valkey cache that identity evicts on revoke |
| US-34 removal effective on next request, cache included | todo owns the read cache and invalidates it in the same code path as the share change; edge never caches access |
| US-35 attachment access by role | media calls todo `CheckAccess` per request |
| US-22 rate limits, fail open | edge, token bucket in Valkey (shared by all edge replicas) |
| US-23 readiness | each service checks its own Postgres plus the Valkey or SeaweedFS it uses |

Todo includes sharing because filter, sort, search and "shared with me" lists (US-33) join shares to todos in one database.

**Risk:** todo carries almost all slices (S06..S28). Lanes in `backlog.md` still work because they touch different packages. [inferred]

### Identity propagation and go-kit's gRPC fit
- Identity signs the JWT; the edge validates it locally with the public key, then sends `user-id`, `request-id` and trace context as gRPC metadata. NetworkPolicies limit who can call whom (v1); mTLS comes in v2.
- go-kit's gRPC transport [verified with `go doc`, v0.13.0]: unary only (`Server`, `Client`, `ServerBefore/After`, `ClientBefore`, `ServerErrorHandler`, `Interceptor`). No streaming, which this design does not need. Metadata in and out via `ServerBefore` and `ClientBefore`.
- **Flag:** go-kit was last released 2023-08-25, last push 2024-07-19 [verified]. No code generator, so handlers are wired by hand. Stubs come from `buf` and `protoc-gen-go-grpc`.
- gRPC errors map to REST statuses and the one error shape at the edge (`NotFound`→404, `InvalidArgument`→422 or 400, `AlreadyExists`→409, `Unauthenticated`→401, `ResourceExhausted`→429). [inferred]

## 2. Database: Postgres via CloudNativePG

Reason: the user assumes very high traffic, which a single-writer SQLite file per service cannot serve, and Postgres lets every service run 2+ replicas.

CloudNativePG (CNPG) operator v1.31.0, chart `cloudnative-pg` 0.30.0, both released 2026-12-10 [verified].

**Layout**
- One CNPG `Cluster` for the app. One database and one role per service (`identity`, `todo`, `notification`, `media`); each service gets only its own credentials from a Secret. No service reads another's database; cross-service data moves by gRPC or events.
- Roles through the cluster's managed roles; databases declared as CNPG `Database` resources [inferred, confirm in S01]. k3d: 1 instance for plain dev, 2 to exercise failover [proposed].
- **Trade-off of one shared cluster:** one failover and one set of resources for all services, so a noisy service affects the rest. The boundary is kept by roles and databases, so splitting into a cluster per service later changes only connection strings. Brought up as a question below.
- Connection pooling: a CNPG `Pooler` (PgBouncer) in front of each service's database, transaction mode [verified that Pooler exists]. Caveat [inferred]: River's notifier uses LISTEN/NOTIFY, which transaction pooling breaks. River connects straight to the cluster's `rw` service; request traffic goes through the pooler. With pgx, use a mode that works with PgBouncer's prepared statements.

**Schema and queries**
- Driver `pgx` v5.11.0 [verified]; plain SQL (sqlc or hand-written, decided at S01b).
- Search (US-17): generated `tsvector` column on title and description plus a GIN index, queried with `websearch_to_tsquery`. Replaces FTS5. Must combine with filters, sort and keyset cursors. [inferred]
- Cursor paging (US-18): keyset on (sort field, id).
- Soft delete and project cascade run in one transaction, as before.

**Migrations (no longer single-pod-safe)**
- Tool: `goose` v3.30.2 [verified], SQL files embedded in each service binary.
- Method: a Kustomize `Job` per service runs `<svc> migrate` before the Deployment rolls out; Tilt makes the Deployment wait for the Job. The migrate command takes a Postgres advisory lock, so a double run is harmless [inferred]. Services never migrate at start-up.
- With 2+ replicas rolling, a migration must be backward compatible with the previous release: add first, switch code, drop later (expand and contract).

**Backups**
- Barman Cloud plugin v0.16.0 [verified] with an `ObjectStore` resource pointing at SeaweedFS (S3 API), a separate bucket and credentials from media. WAL archiving plus a `ScheduledBackup`.
- The plugin needs cert-manager [verified in docs], so cert-manager is part of the local stack.
- The older in-tree `barmanObjectStore` method is deprecated since CNPG 1.26 and planned for removal in 1.32.0 [verified], so we start on the plugin.
- Risk: S3-compatibility quirks between the Barman tools and SeaweedFS (the plugin docs mention an `x-amz-content-sha256` workaround for some stores) [verified that it is documented; unmeasured on SeaweedFS]. Spike a backup and a restore in S01.

**Stateless services**
- edge, identity, todo, notification, media run 2+ replicas. River workers on several replicas are safe because jobs are claimed in Postgres. Every outbox relay claims rows with `FOR UPDATE SKIP LOCKED` so replicas never double-send [inferred]. The thumbnailer scales with the stream backlog.
- [job-queue.md](job-queue.md) still describes SQLite; the events worker owns that update.

## 3. Gateway: decided

**Traefik** (k3d's built-in) terminates TLS and routes everything to the edge. **Own go-kit edge** does the rest.

What the stories need from the edge, and why no off-the-shelf gateway covers it:
- API keys are user-created, hashed, and a revoked key is 401 at once (US-03): needs a per-request lookup in identity.
- 429 with `Retry-After`, limit headers on every response, fail open when Valkey is down (US-22), one error shape for gateway-made 401 and 429, request ID kept or created (US-24).
- REST to gRPC translation.

Envoy Gateway, Traefik and Kong each still need custom code for live-revoked user keys, so the edge is needed regardless. Traefik's own limiter is per instance unless Hub is used [verified in docs], so it is only a coarse per-IP guard, not the per-user limiter. The edge runs 2+ replicas, so its limits live in Valkey.

## 4. Monorepo layout and codegen

One Go module (`go.mod`).

```
api/openapi.yaml            public REST contract (edge only)
api/proto/<svc>/v1/*.proto  internal gRPC contracts (buf)
services/<svc>/
  cmd/<svc>/main.go
  internal/{endpoint,transport,service,store,migrations}
pkg/                        shared: logging, requestid, obs (OTel), pgxpool, errors, outbox, grpcmeta
deploy/base/<svc>/          Kustomize base per service (Deployment, Service, migrate Job, NetworkPolicy)
deploy/overlays/local/      k3d overlay
deploy/values/              Helm values: valkey, seaweedfs, cnpg operator, cert-manager
docs/db/<svc>.dbml          one DBML per service
features/<area>/            Gherkin
loadtest/                   k6
```
- **OpenAPI codegen:** `oapi-codegen` v2.9.0 [verified], strict server on `net/http`. No go-kit template exists. The generated strict interface is implemented by thin methods that call go-kit endpoints, which call the gRPC clients.
- **Proto codegen:** `buf`; commit the stubs or generate in CI (choose in S01b).
- **Docker:** one multi-stage Dockerfile parameterised by service; thumbnailer adds ffmpeg.
- Domain code never imports another service's `internal`.

## 5. Local dev and deploy (k3d only)

| Concern | Choice | Evidence |
|---|---|---|
| Cluster | **k3d**, keeping its built-in Traefik. k3s ships a NetworkPolicy controller [inferred], so v1 policies can be tested | k3d pushed 2026-12-04 [verified]; not installed on this machine yet |
| Dev loop | **Tilt** v0.38.0 (2026-12-05) [verified]; builds images, applies Kustomize, runs Helm releases, orders migrate Jobs before Deployments | Skaffold is the fallback |
| Our manifests | Kustomize (`kubectl kustomize` is built in; standalone `kustomize` and `helm` are not installed here) | |
| Third-party | Helm: Valkey (official chart `valkey-io/valkey-helm` 1.1.1, 2026-12-09 [verified]; a reported 1.0.0 rename of `dataStorage` to `persistence`, so pin the chart), SeaweedFS, CNPG operator, cert-manager | |
| Load tests | **k6**; `k6-operator` v1.8.0 [verified] with `TestRun` for in-cluster runs, plain `k6 run` locally; target the edge REST API | |

No docker compose: every dependency runs in k3d. Because the cluster is one laptop, k6 numbers are relative, not capacity proof. [inferred]

### Object store: SeaweedFS
Decided because MinIO CE is archived (2026-04-24, last release 2025-10-15 [verified]). SeaweedFS is active (4.57, 2026-12-07 [verified]) and an operator exists (`seaweedfs-operator` 0.2.2 [verified]). Which Helm chart to use is chosen in S01. Code uses `aws-sdk-go-v2` and never a MinIO-specific client. To confirm in S29: presigned upload and download links, and the S3 behaviours Barman needs.

## 6. Still open
- Rate-limit and k6 target numbers: provisional, supervisor proposes defaults.
- Cluster per service instead of one shared cluster: revisit after v1 (v1 uses one shared cluster).
- Instances per cluster in k3d (1 or 2).
- Spikes: Barman backup and restore on SeaweedFS and the `Database` resources (S01); PgBouncer plus pgx behaviour (S01b); SeaweedFS presigned links (S29).
