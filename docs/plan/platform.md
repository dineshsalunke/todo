# Platform and architecture

Research for R03. Settled choices (service split, gRPC, SQLite per service, monorepo, Kustomize, Valkey in Docker locally and Helm on the cluster) get a short record and "how to run it well". Only the gateway is a full comparison. Tags: **[verified]** = checked against a primary source on 2026-12-11; **[inferred]** = reasoned, not tested; **[unmeasured]** = no numbers yet.

## 1. Service split, checked against the stories

```
client ──REST──▶ edge ──gRPC──▶ identity      (SQLite, signs JWTs)
                   │  ──gRPC──▶ todo          (SQLite + FTS5, owns sharing)
                   │  ──gRPC──▶ notification  (SQLite, owns reminders + channels)
                   └──gRPC──▶ media           (SQLite) ◀── thumbnailer (stateless)
 events (outbox → stream, R01 decides the transport): todo/identity/media ▶ notification, media ▶ thumbnailer
```

**Who serves REST: the edge only.** It owns `api/openapi.yaml`, JWT and API-key auth, rate limiting, request IDs and the one error shape. Domain services speak gRPC only. This keeps one public contract and keeps auth out of four places.

| Service | Owns (SQLite) | Endpoints behind it (stories) | Sync gRPC it serves | Events |
|---|---|---|---|---|
| **edge** | nothing durable (Valkey for limits) | all REST routes, health | calls the others | none |
| **identity** | users, password hashes, refresh sessions, API keys | sign up, login, refresh, logout, API keys (US-01..03, 02a) | `ValidateAPIKey`, `LookupUserByEmail`, `GetPublicKey` | emits `UserCreated` |
| **todo** | todos, projects, tags, checklists, invites, shares, FTS5 index | todos, projects, tags, find/filter/search, checklists, sharing (US-05..18, 27..35) | `CheckAccess(user, todo)` for media | emits `TodoChanged` (due, done, deleted, recipients = owner + editors), `AccessChanged`, `ProjectDeleted` |
| **notification** | reminders, lead time, webhook URL, delivery log | lead time, webhook settings (US-04, 19, 20) | none needed | consumes todo and identity events |
| **media** | attachment rows, limits counters, thumbnail state | upload link, confirm, list, download, delete (US-36..38) | `SetThumbnail` for the thumbnailer | emits `AttachmentConfirmed`, `AttachmentDeleted` |
| **thumbnailer** | none (ffmpeg) | none | none | consumes `AttachmentConfirmed`; reads and writes the object store; calls `media.SetThumbnail` |

### Cross-service stories: the call or event for each
| Story | Mechanism |
|---|---|
| US-30 invite by email, 404 if unknown | todo → identity `LookupUserByEmail` (sync, needs an answer now) |
| US-19, US-35a reminders for owner and editors, each at their own lead time | `TodoChanged` carries recipient ids; notification reschedules per recipient. `AccessChanged` updates recipients |
| US-09, US-11 cancel reminders on delete (project delete = many todos) | `ProjectDeleted` plus one `TodoChanged{deleted}` per todo, written in the same SQLite transaction as the change (outbox) |
| US-04 lead time change reschedules pending reminders | notification-only; no cross-service call |
| US-01 lead time starts at 15 min | notification applies 15 min when no row exists, so sign-up needs no event |
| US-03 revoked key returns 401 at once | edge calls identity `ValidateAPIKey` on every request. No edge cache until measured; later a Valkey cache that identity evicts on revoke |
| US-34 removal effective on next request, cache included | todo owns the read cache (Valkey) and invalidates it in the same code path as the share change. Edge never caches access |
| US-35 attachment access by role | media → todo `CheckAccess` per request. Media owns only counts and keys |
| US-22 rate limits per user and key, fail open | edge, Valkey token bucket |
| US-23 readiness | each service checks its own SQLite plus Valkey/object store it uses; edge checks its dependencies |

Why todo includes sharing: filter, sort, search and "shared with me" lists (US-33) must join shares to todos in one database. A split here would force cross-service joins.

**Risk:** todo is the heavy service (almost all slices S06..S28). Lanes in `backlog.md` still work because they touch different packages, not different services. [inferred]

### Identity propagation and go-kit's gRPC fit
- JWT is signed by identity; the edge validates it locally with the public key. The edge then sends `user-id`, `request-id` and trace context as gRPC metadata. Services trust the cluster network (see question on mTLS).
- go-kit's gRPC transport [verified with `go doc`, v0.13.0]: unary only (`Server`, `Client`, `ServerBefore/After`, `ClientBefore`, `ServerErrorHandler`, `Interceptor` for the method name). No streaming support, which this design does not need. It fits: metadata in/out via `ServerBefore` and `ClientBefore`, middleware stays at the endpoint layer.
- **Flag:** go-kit is lightly maintained: last release v0.13.0 on 2023-08-25, last push 2024-07-19 [verified]. Low risk for a thin library, but there is no code generator for it, so handlers are wired by hand. Protobuf stubs come from `buf` + `protoc-gen-go-grpc`.
- gRPC errors map to REST statuses and the one error shape at the edge (`NotFound`→404, `InvalidArgument`→422/400, `AlreadyExists`→409, `Unauthenticated`→401, `ResourceExhausted`→429). [inferred]

## 2. Database: SQLite per service on Kubernetes

Decided. Trade-off record against Postgres (CloudNativePG, active, pushed 2026-12-10 [verified]):

| | SQLite per service | Postgres + CloudNativePG |
|---|---|---|
| Ops | no server; a file on a PVC plus a backup sidecar | an operator, a cluster, roles, backups |
| HA | none: one pod. Rollout or node loss = downtime until the pod is back | replicas and failover |
| Writes | single writer per service; fine at todo-app volume [unmeasured] | scales further |
| Search | FTS5 built in | needs `tsvector` or extra service |
| Cross-service | impossible by design (good boundary, forces events) | tempting shared DB |
| Cost | lowest | highest |

**How to run it well**
- **Workload:** one `StatefulSet` per service, `replicas: 1`, `ReadWriteOnce` PVC. Never scale it; a second writer corrupts the file. Rollouts have a few seconds of downtime because the old pod must stop before the new one starts. Callers need gRPC retries with backoff. [inferred]
- **Pragmas:** `journal_mode=WAL`, `synchronous=NORMAL`, `busy_timeout=5000`, `foreign_keys=ON`. One write connection, a small read pool.
- **Driver:** `modernc.org/sqlite` (pure Go, no cgo, simple scratch-style images; pushed 2026-12-09 [verified]). FTS5 support in the default build: [inferred], confirm in the S01 skeleton before S14. Fallback is `mattn/go-sqlite3` with cgo and the `sqlite_fts5` tag.
- **Backups:** Litestream sidecar, v0.5.20 released 2026-12-08, repo active [verified]. v0.5 uses the LTX format, and the official guide runs it in a StatefulSet [verified via docs]. Run it as `litestream replicate -exec <app>` or as a sidecar, and restore in an init container with `litestream restore -if-db-not-exists -if-replica-exists`. Early 0.5.0 had a bug with custom S3 endpoints; a fix is [inferred] given 20 patch releases since. Test against our object store in S01.
- **Backup target:** an S3 bucket per service on the same object store as media, but a separate bucket and separate credentials. RPO is seconds [unmeasured]; RTO is the restore time of a small file.
- **Migrations:** embedded SQL files (`goose` or `golang-migrate`), run by the service at start-up before it reports ready. Safe because there is exactly one pod. Never run migrations from a second pod or job.
- **Thumbnailer:** has no database. It gets work from an event, reads and writes the object store, and calls `media.SetThumbnail`. Nothing ever opens another service's file.
- **Readiness:** ready only after restore, migrations and a `SELECT 1`.

## 3. Gateway (open decision)

What the stories need from the edge:
- API keys are user-created, hashed, and a revoked key is 401 at once (US-03): needs a per-request lookup in identity, not a static key list.
- 429 with `Retry-After`, limit and remaining headers on every response, fail open when Valkey is down (US-22).
- One error shape for gateway-made 401 and 429; request ID kept or created (US-24).
- REST to gRPC translation, since services are gRPC only.

| Option | JWT | API keys with live revoke | Per-user limit on Valkey | Error shape / headers / fail open | Verdict |
|---|---|---|---|---|---|
| **Own go-kit edge** | yes, in code | yes: call identity per request | yes: token bucket in Valkey, code we control | all trivial in code | fits every story; most code to own; also does REST→gRPC |
| **Envoy Gateway** (v1.10.1 active [verified]) | `SecurityPolicy` JWT | only via `extAuth` calling identity (gRPC) | global rate limit with a Redis-protocol backend; key from a header, e.g. mapped from a JWT claim via `claimToHeaders` [docs seen, combo not tested] | custom 401/429 bodies, `Retry-After`, fail-open: [unverified], needs a spike | strong ingress; we still need a service for REST→gRPC and API keys |
| **Traefik** | forward-auth middleware | via forward-auth | built-in limiter can use Redis; the "distributed" middleware is Traefik Hub only [verified in docs] | custom bodies limited [unverified] | weakest for per-key limits and shape |
| **Kong** (active [verified]) | plugin | key-auth plugin stores keys in Kong, so a user-managed hashed key store in identity means a custom plugin | rate-limiting plugin with Redis | plugin ecosystem, extra DB or DB-less config | heavy for this size |

**Recommendation: own go-kit edge service**, behind the cluster's plain ingress (k3d's built-in or Envoy Gateway as a TLS router only). Reasons: the edge is needed anyway for REST→gRPC and the OpenAPI contract; auth, limits and error shape are then one code path we test with the Gherkin features; every off-the-shelf option still needs a custom piece for API keys. Cost: we own rate-limit and auth code (S03, S05, S19). Plan B if that proves heavy: Envoy Gateway with `extAuth` to identity plus global rate limit, run as a spike first. Not recommended: Traefik, Kong.

## 4. Monorepo layout and codegen

Single Go module for v1 (one `go.mod`; simplest CI and refactors). Revisit `go.work` only if services must version independently.

```
api/openapi.yaml            public REST contract (edge only)
api/proto/<svc>/v1/*.proto  internal gRPC contracts (buf.yaml, buf.gen.yaml)
services/<svc>/
  cmd/<svc>/main.go
  internal/{endpoint,transport,service,store,migrations}
pkg/                        shared: logging, requestid, otel, sqliteopen, errors, outbox, grpcmeta
deploy/base/<svc>/          Kustomize base per service
deploy/overlays/{local,cluster}/
deploy/values/{valkey,objectstore}.yaml   Helm values for third-party charts
docs/db/<svc>.dbml          one DBML per service (PLAN.md showed a single schema.dbml)
features/<svc-or-area>/     Gherkin
loadtest/                   k6
```
- **OpenAPI codegen:** `oapi-codegen` v2.9.0 [verified], strict server mode on `net/http` (Go 1.22 routing). It has no go-kit template [verified by search]. Pattern: the generated strict interface is implemented by thin methods that call go-kit endpoints, which call the gRPC clients. Install with `go get -tool` and run via `//go:generate go tool oapi-codegen`.
- **Proto codegen:** `buf`; stubs committed or generated in CI (pick one in S01).
- **Docker:** one multi-stage Dockerfile parameterised by service name; `modernc` keeps images cgo-free. The thumbnailer image adds ffmpeg.
- `pkg/` must stay small and stable; domain code never imports another service's `internal`.
- This layout departs from `PLAN.md` ("docs/api", one schema). If accepted, update `PLAN.md`.

## 5. Local dev and deploy

| Concern | Recommendation | Evidence |
|---|---|---|
| Fast inner loop | `docker compose` with Valkey + object store; services run with `go run` | decided |
| Local cluster | **k3d** (k3s in Docker, built-in registry). Disable its bundled Traefik if Envoy Gateway or our edge is the router. kind is fine too | k3d pushed 2026-12-04, kind 2026-12-10 [verified]; neither is installed on this machine yet |
| Dev loop on the cluster | **Tilt** (v0.38.0, 2026-12-05) over Skaffold (v2.25.0, 2026-09-16): live update and one UI; both maintained [verified] | |
| App manifests | Kustomize (`kubectl kustomize` is built in; standalone `kustomize` and `helm` are not installed here) | |
| Third-party | Helm for Valkey and the object store; values files under `deploy/values/`. Tilt can run `helm template` | |
| Valkey | official chart `valkey-io/valkey-helm` 1.1.1 (2026-12-09) [verified], standalone, persistence on. A 1.0.0 release reportedly renamed `dataStorage` to `persistence`; pin the chart and read its values file [secondary source] | |
| Load tests | **k6**; `k6-operator` v1.8.0 [verified] with a `TestRun` resource and scripts in ConfigMaps for in-cluster runs; plain `k6 run` locally. Target the edge REST API only | |

### Object store: the MinIO decision is in trouble
`minio/minio` is **archived** (2026-04-24), its last release is `RELEASE.2025-10-15` [verified]. Secondary sources say official images and binaries stopped in Oct 2025, so a Helm chart that pulls the minio image has nothing maintained to pull [inferred]. Media (presigned links) and Litestream backups both depend on an S3 API.
Options, same S3 API so code does not change (use `aws-sdk-go-v2`, never a MinIO-specific client):
1. **SeaweedFS**: active (4.57 on 2026-12-07, 36k stars [verified]), S3 gateway, Helm chart. Pick. Presigned URL support [inferred], test in S29.
2. **Garage** (`deuxfleurs-org/garage`): lightweight S3 store, active (pushed 2026-12-09, not archived [verified]). Built for small multi-node setups; presigned support [inferred].
3. **Pin the last MinIO image or a Chainguard build**: works today, no upstream fixes. Short-term only.

## 6. Recommendations

| Question | Recommendation |
|---|---|
| Service split | As confirmed. Add thumbnailer as a stateless consumer; put lead time and webhook settings in notification |
| REST vs gRPC | REST only at the edge; gRPC inside; go-kit unary transport is enough |
| Database | SQLite per service as decided; Litestream to S3; one writer pod; accept short rollout downtime |
| Gateway | Own go-kit edge behind a plain ingress; Envoy Gateway + extAuth as the fallback spike |
| Repo | One module, layout above, per-service DBML |
| Local / deploy | compose for inner loop; k3d + Tilt for cluster; Kustomize own apps; Helm for Valkey and object store; k6 + k6-operator |
| Object store | Replace MinIO with SeaweedFS (or accept a pinned image) |

## 7. Questions only the user can answer
1. **Object store:** MinIO CE is archived. Switch to SeaweedFS, keep a pinned MinIO image, or choose another S3 store? PLAN.md and the decision log say MinIO.
2. **Gateway:** own go-kit edge (recommended) or Envoy Gateway with a custom auth service?
3. **Availability:** is a few seconds of downtime per rollout and no HA per service acceptable for v1?
4. **Service-to-service security:** plain gRPC inside the cluster with NetworkPolicies, or mTLS (adds a mesh or cert tooling)?
5. **Rate-limit numbers** per user and per key, and the load-test targets (RPS, p95).
6. **Single `go.mod`** and per-service DBML: OK to change the layout in PLAN.md?
7. **Target environments:** local k3d only, or also a real cluster (affects ingress, storage class, backups)?
