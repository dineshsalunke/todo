# Notes R03 — platform

- Read board, PLAN.md, features, stories, backlog, brief (user decisions override Goal list).
- Verified with `gh api` (2026-12-11): minio/minio archived 2026-04-24, last release 2025-10-15; litestream v0.5.20; go-kit v0.13.0 (2023-08), last push 2024-07; Tilt v0.38.0; Skaffold v2.25.0; valkey-helm 1.1.1; Envoy Gateway v1.10.1; k6-operator v1.8.0; oapi-codegen v2.9.0; SeaweedFS 4.57; Garage active.
- `go doc` on go-kit transport/grpc: unary only, no streaming. Kept: fits our need.
- Gateway: every off-the-shelf option needs custom code for live-revoked user API keys, so recommended own go-kit edge; Envoy Gateway + extAuth as fallback spike.
- Not verified: Envoy 429 body/Retry-After/fail-open, modernc FTS5 default build, Litestream custom-endpoint fix, SeaweedFS presign. Marked in the doc.
- Dropped: Traefik and Kong (weak fit).
