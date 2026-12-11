# Todo API — Plan

A todo REST API in Go, built with go-kit as microservices on Kubernetes (local k3d). Work is planned up front, then delivered in **vertical slices** (each slice goes from the HTTP endpoint through the services to the database, with its tests), tracked as GitHub issues and handed to fleet workers. Architecture details: [docs/plan/platform.md](docs/plan/platform.md).

## Stack

| Concern | Choice | Status |
|---|---|---|
| Language | Go, one `go.mod` monorepo | decided |
| Service toolkit | go-kit (endpoints, transports, middleware) | decided |
| Services | edge, identity, todo (incl. sharing), notification, media, thumbnailer worker | decided |
| Public API | REST at the edge only | decided |
| Service-to-service | gRPC (go-kit unary transport); NetworkPolicies in v1, mTLS in v2 | decided |
| Ingress / gateway | Traefik (k3d built-in) for TLS and routing; own go-kit edge for JWT, API keys, rate limits, error shape, REST→gRPC | decided |
| Database | Postgres via CloudNativePG: one cluster, one database and role per service | decided |
| Cache and rate limiting | Valkey (Helm chart) | decided |
| Events between services | outbox in each service's Postgres, relay to Valkey Streams | decided; see [job-queue.md](docs/plan/job-queue.md) |
| Background jobs | River on Postgres | decided; see [job-queue.md](docs/plan/job-queue.md) |
| File storage (attachments) | SeaweedFS (S3 API), pre-signed upload and download links | decided |
| Thumbnails | made by the thumbnailer worker; ffmpeg for video | decided |
| Auth | JWT for users, API keys for integrations | decided |
| Logs | structured logs | decided |
| Tracing and metrics | OTel SDK, direct OTLP, Jaeger, VictoriaMetrics | decided; see [observability.md](docs/plan/observability.md) |
| API docs | Swagger / OpenAPI (edge), proto files (internal) | decided |
| Schema docs | DBML, one file per service | decided |
| Behaviour specs | Gherkin | decided |
| Local environment | k3d, Tilt, Kustomize for our manifests, Helm for Valkey, SeaweedFS, CNPG operator, cert-manager | decided |
| Load tests | k6 (k6-operator for in-cluster runs); target numbers proposed, not yet confirmed | decided; numbers open |

Traffic assumption: very high. Services that are stateless run 2+ replicas. Rollout downtime of a few seconds is accepted in v1.

## Order of work

1. **Brainstorm features** together; agree on scope for v1. Done: see [docs/plan/features.md](docs/plan/features.md).
2. **User stories** for the agreed features, with acceptance criteria. Done: [docs/plan/stories.md](docs/plan/stories.md).
3. **Architecture design**, with a local visual artifact. Written up in [docs/plan/platform.md](docs/plan/platform.md).
4. **Gherkin features**, with a local visual artifact for review.
5. **Swagger / OpenAPI** documentation.
6. **DBML** schema per service, with a local visual artifact for review.
7. **Unit and e2e tests**, written from the Swagger spec and the Gherkin features.
8. **Load test scripts**.

The job queue and observability research spikes are done: see [job-queue.md](docs/plan/job-queue.md) and [observability.md](docs/plan/observability.md).

After step 2, the user stories are **sliced vertically** into a backlog: one GitHub issue per slice, each covering transport, endpoint, service, storage, cache or queue (if any), and tests. Implementation is then offloaded to fleet workers.

## Rules

- **Artifacts stay local.** Nothing is published to any public or hosted artifact service. Artifacts live in `docs/artifacts/` as static HTML opened from disk.
- **Artifacts are visual first** (diagrams, tables, flows over prose) and designed with the `impeccable` skill. They get their own visual identity, not a personal theme.
- **Vertical slices only.** No "build the whole DB layer" issues; every slice is shippable and testable end to end.
- **No Python or Perl tooling.** Use Go, or shell and Unix tools.
- **One database per service.** No service reads another service's database; use gRPC or events.

## Repo layout

```
api/
  openapi.yaml             public REST contract (edge)
  proto/<svc>/v1/*.proto   internal gRPC contracts
services/<svc>/            cmd/ and internal/{endpoint,transport,service,store,migrations}
pkg/                       shared libraries (logging, request id, obs, pgxpool, errors, outbox)
deploy/
  base/<svc>/              Kustomize base per service
  overlays/local/          k3d overlay
  values/                  Helm values for third-party charts
docs/
  plan/                    stories, architecture notes, research
  artifacts/               local visual review pages (HTML)
  db/<svc>.dbml            one schema file per service
features/                  Gherkin .feature files
loadtest/                  k6 scripts
```

## Decision log

- Microservices on Kubernetes with the six-service split.
- gRPC between services; plain gRPC with NetworkPolicies in v1, mTLS in v2.
- Postgres via CloudNativePG replaces SQLite per service, because very high traffic is assumed.
- SeaweedFS replaces MinIO, because MinIO Community Edition is archived.
- Traefik as ingress, own go-kit edge behind it.
- Local k3d only; Valkey and SeaweedFS are deployed with Helm, not docker compose.
- Per-slice order: Gherkin, OpenAPI and codegen, DBML, e2e tests, implementation.

## Open questions

- Rate-limit and k6 target numbers (RPS, p95): proposed defaults, to be confirmed.
- One shared CNPG cluster (default) or a cluster per service.
- Feature details still to decide: see "Still to decide" in docs/plan/features.md.
