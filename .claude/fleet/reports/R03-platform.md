# Report R03 — platform
Status: done

## What changed
- docs/plan/platform.md (new, ~150 lines), .claude/fleet/notes/R03-platform.md, this report.

## How it was verified
- Repo status, releases and archive flags via `gh api`; go-kit gRPC API via `go doc` (v0.13.0). Unverified claims are tagged [inferred]/[unverified] in the doc.

## Deviations from the brief and why
- Settled decisions get short records, not full comparisons. Only the gateway is compared in full.
- Commit trailer: Sonnet 5.5, as the supervisor confirmed.

## Conventions
- Docs only; no code. File under 300 lines (GEN-3).

## Follow-ups / risks
- MinIO CE is archived: conflicts with a fixed decision. Needs user choice (SeaweedFS recommended).
- go-kit is lightly maintained (last release 2023).
- Spikes needed in S01: modernc FTS5, Litestream with our object store, presigned URLs on SeaweedFS.
- PLAN.md layout and the MinIO wording need updating once the user answers.
- Seven user questions are at the end of platform.md.
