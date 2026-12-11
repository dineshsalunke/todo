# Handover — builder1
Role: worker
Agent: todo-builder1
Fleet dir: /Users/apple/Projects/cctech/todo/.claude/fleet
Brief: /Users/apple/Projects/cctech/todo/.claude/fleet/briefs/B01-builder.md
Written: 2026-12-11, context ~155k
Notes: /Users/apple/Projects/cctech/todo/.claude/fleet/notes/B01-builder1.md
Routed: findings → notes file; docs → ~/Projects/conventions (commit 678c79f); no decisions pending beyond the coordinator's two messages below

## Goal
Conv batch 1 for todo-coordinator: docs for Gherkin, k3d, Kubernetes + Kustomize, Helm values; then extend bin/conv detection; then report. Claim: ~/Projects/conventions only.

## Done
- gherkin, k3d, kubernetes, kustomize docs written, `conv lint` ok, committed as 678c79f in ~/Projects/conventions (explicit paths).

## State
- Coordinator's later messages: library picks confirmed (go-redis v9, golang-jwt/jwt/v5, argon2id via golang.org/x/crypto) for later batches. User approved: extend bin/conv detection, and commit own docs there (no push).
- Commit rules: only my own docs and bin/conv, by explicit path. INDEX.md, families.txt, general.md, ignore.txt, typescript.md, react docs, etc. carry other projects' edits: never commit them. I may regenerate INDEX.md or add families.txt lines but leave them uncommitted and list them in the report.
- The conventions repo has no git identity: commit with `git -c user.name=… -c user.email=…` copied from `git -C /Users/apple/Projects/cctech/todo config user.name|user.email`.
- Gap list for the coordinator was promised but NOT sent yet. Draft from the coordinator: Tilt, CloudNativePG, DBML, buf/protobuf/grpc, go-kit, riverpgxv5, OpenTelemetry, go-redis v9, aws-sdk-go-v2 (S3), golang-jwt + x/crypto (argon2id), k6, GitHub Actions; add goose, pgx/v5, Valkey chart/SeaweedFS chart values, kubeconform/kube-linter if wanted. Send with plan-doc line refs (platform.md §4–5, PLAN.md lines 13–27).

## In progress
Nothing half-edited. Helm values doc not started as a file; research notes are in the notes file and clones are in the scratchpad `r/` directory (valkey-helm, charts, helm-www, certm).

## Uncommitted
- ~/Projects/conventions: nothing of mine except possible INDEX.md regeneration (not yet run; `conv index` still to do after all docs exist).
- todo repo: .claude/fleet/notes/B01-builder1.md and this handover (committed by path with this seam).

## Held files (claims)
~/Projects/conventions (languages/, packages/, bin/conv now allowed).

## Next steps
1. Write languages/helm-values.md (id HLM, kind language) per the plan in the notes; verify with `conv lint`.
2. Extend bin/conv detection (small): .feature → gherkin; k8s/Kustomize YAML (kustomization.yaml → kustomize, files with apiVersion+kind under deploy/ → kubernetes), Helm values (deploy/values/*.yaml → helm-values), Tiltfile, .dbml, .proto, k6 .js, GitHub Actions .yml. Existing behaviour must not change: run `conv cards` and `conv missing` on a non-todo TS/Go repo under ~/Projects before and after, keep both outputs for the report. Show `conv cards <real todo path>` loading each new doc.
3. `conv index`; leave INDEX.md/families.txt uncommitted.
4. Commit helm-values.md and bin/conv by explicit path; no push.
5. Write .claude/fleet/reports/C01-conv-batch1-builder1.md (paths, `conv lint` output, SHAs, before/after outputs, uncommitted list, unverified items: gherkin-lint rule names, k3d examples not run, kubeconform/kube-linter not installed).
6. Message todo-coordinator "conv batch1 done" with paths and lint output; send the gap list earlier if possible.

## Open questions
None.

## Gotchas
- `kubectl --dry-run=client` fails here: kubectl's context points at a dead DigitalOcean cluster; use `kubectl kustomize` only, or `--validate=false`.

## Conventions
`conv cards /Users/apple/Projects/conventions/languages/gherkin.md` is not meaningful (docs, not code); for bin/conv (bash/shell) run `conv cards /Users/apple/Projects/conventions/bin/conv`.
