# Todo API — Plan

A todo REST API in Go, built with go-kit. Work is planned up front, then delivered in **vertical slices** (each slice goes from HTTP endpoint to database, with its tests), tracked as GitHub issues and handed to fleet workers.

## Stack

| Concern | Choice | Status |
|---|---|---|
| Language | Go | decided |
| Service toolkit | go-kit (endpoints, transports, middleware) | decided |
| Database | SQLite | decided |
| Cache and rate limiting | Valkey | decided |
| File storage (attachments) | MinIO, pre-signed upload and download links | decided |
| Thumbnails | made by background jobs; ffmpeg for video | decided |
| Job queue (side effects: notifications etc.) | lightweight, adds no infra beyond SQLite/Valkey | research spike |
| Auth | JWT for users, API keys for integrations | decided |
| Logs | structured logs | decided |
| Tracing | spans and tracing (OpenTelemetry is the default candidate) | research spike |
| Metrics | lightweight alternative to Prometheus | research spike |
| API docs | Swagger / OpenAPI | decided |
| Schema docs | DBML | decided |
| Behaviour specs | Gherkin | decided |
| Load tests | to pick (k6 is the default candidate) | open |

## Order of work

1. **Brainstorm features** together; agree on scope for v1. Done: see [docs/plan/features.md](docs/plan/features.md).
2. **User stories** for the agreed features, with acceptance criteria.
3. **Architecture design**, with a local visual artifact.
4. **Gherkin features**, with a local visual artifact for review.
5. **Swagger / OpenAPI** documentation.
6. **DBML** schema, with a local visual artifact for review.
7. **Unit and e2e tests**, written from the Swagger spec and the Gherkin features.
8. **Load test scripts**.

In parallel with steps 1–3: a **job queue research spike** and an **observability research spike** (metrics and tracing).

After step 2, the user stories are **sliced vertically** into a backlog: one GitHub issue per slice, each covering transport, endpoint, service, storage, cache/queue (if any), and tests. Implementation is then offloaded to fleet workers.

## Rules

- **Artifacts stay local.** Nothing is published to any public or hosted artifact service. Artifacts live in `docs/artifacts/` as static HTML opened from disk.
- **Artifacts are visual first** (diagrams, tables, flows over prose) and designed with the `impeccable` skill. They get their own visual identity, not a personal theme.
- **Vertical slices only.** No "build the whole DB layer" issues; every slice is shippable and testable end to end.
- **No Python or Perl tooling.** Use Go, or shell and Unix tools.

## Repo layout (planned)

```
docs/
  plan/          stories, architecture notes, research
  artifacts/     local visual review pages (HTML)
  api/           openapi.yaml
  db/            schema.dbml
features/        Gherkin .feature files
loadtest/        load test scripts
```

## Open questions

- Feature details still to decide: see "Still to decide" in docs/plan/features.md.
- Load test tool and target numbers (RPS, p95 latency)?
