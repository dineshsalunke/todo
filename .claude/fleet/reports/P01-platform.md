# Report P01 — platform
Status: done

## What changed
- docs/plan/platform.md: rewritten for Postgres via CloudNativePG (layout, Pooler, goose migrate Job, full-text search, Barman Cloud plugin backups), SeaweedFS, Traefik + own edge, plain gRPC v1, k3d only. Answered questions removed; open items in section 6.
- PLAN.md: stack, layout, order of work, rules, decision log and open questions updated.
- docs/plan/backlog.md: S01 becomes the monorepo walking skeleton (no docker compose); S14 Postgres full-text; S29 SeaweedFS; service tags and flagged-slice notes added.

## How it was verified
- Versions and maintenance via `gh api` (CNPG v1.31.0, barman plugin v0.16.0, River, pgx, goose, SeaweedFS operator). `grep` shows remaining SQLite/MinIO mentions are history only. Docs-only; no code or tests.

## Deviations from the brief and why
- None. S01 is large; I flagged it for a possible split instead of re-planning.

## Conventions
- Docs only; each file under 300 lines (GEN-3).

## Follow-ups / risks
- Judgement calls for the supervisor: River needs a direct `rw` connection, not the PgBouncer pooler [inferred]; shared CNPG cluster means shared failover and noisy neighbours (cluster-per-service is the fallback).
- job-queue.md still says SQLite; the events worker owns that update.
- features.md has no "Still to decide" section, though PLAN.md points to it.
- S01 spikes: backup and restore on SeaweedFS, presigned links, CNPG `Database` resources, pgx behind PgBouncer.
