# Notes C01 — coordinator

## Claims (current)
| paths | builder | task | since |
|---|---|---|---|
| /Users/apple/Projects/conventions (docs, families.txt, INDEX.md; not bin/conv; no commits yet) | builder1 | conv batch 1 | 2026-12-11 |
| .claude/fleet/notes/C01-coordinator.md, reports/C01-*.md | coordinator | C01 | 2026-12-11 |

## Log
- 2026-12-11 start. Hello to builder1–3: all three replied (delivery works both ways). builder2 = `todo-builder2 [fc1db4]` (an offline duplicate row exists).
- Issues today: #12–17 are the old "S01 Walking skeleton" (to be retitled S01b), #18–23 S06. "S01 Local platform" not filed yet. Do not assign from old numbers; re-run `gh issue list` first.
- builder1: conv batch 1 = gherkin, k3d, k8s manifests + Kustomize, Helm values. Later batches (draft): Tilt, CNPG, DBML, buf/protobuf/grpc, go-kit, riverpgxv5, OTel, go-redis v9, aws-sdk-go-v2, golang-jwt + x/crypto, k6, GitHub Actions.
- Finding: `conv cards` detects languages only from a hardcoded extension list in bin/conv. .feature, k8s/Helm yaml, Tiltfile, .dbml, .proto, k6 js, GH Actions yml are not detected, so the gate passes silently. Asked supervisor (options: extend bin/conv / project override / manual).
- Conventions repo is dirty with other projects' edits; builder1 writes but does not commit until supervisor sets policy.
- Asked supervisor: library picks (go-redis v9, golang-jwt/v5, x/crypto hash), and board conflict "Valkey + MinIO in Docker" vs platform.md (all in k3d, SeaweedFS). Default: follow platform.md.
- Push rule for me: run `git log origin/main..main` before each push; only push verified commits.
