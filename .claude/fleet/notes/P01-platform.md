# Notes P01 — platform

- Verified via gh (2026-12-11): CNPG v1.31.0, charts cloudnative-pg-v0.30.0, plugin-barman-cloud v0.16.0 (needs cert-manager; in-tree barmanObjectStore deprecated since 1.26, removal planned 1.32.0 per docs), River v0.51.2, pgx v5.11.0, goose v3.30.2, seaweedfs-operator 0.2.2.
- Rewrote platform.md for Postgres/CNPG, Traefik + own edge, SeaweedFS, k3d only; PLAN.md rewritten as current state; backlog.md: S01, S14, S29 edited, flagged-slice notes added.
- Judgement calls made (flagged in doc): River connects directly to `rw` (LISTEN/NOTIFY breaks in PgBouncer transaction mode) [inferred]; migrations run as a Kustomize Job per service with an advisory lock, expand-and-contract rule; shared cluster default with cluster-per-service as open question.
- Not tested: Database CRD, SeaweedFS with Barman, pgx behind PgBouncer. Listed as S01 spikes.
- features.md "Still to decide" section is referenced in PLAN.md but does not exist; left as is (not my file).
