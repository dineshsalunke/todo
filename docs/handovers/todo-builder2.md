# Handover — builder2
Role: worker
Agent: todo-builder2
Fleet dir: /Users/apple/Projects/cctech/todo/.claude/fleet
Brief: /Users/apple/Projects/cctech/todo/.claude/fleet/briefs/B01-builder.md
Written: 2026-12-11, context 151k
Notes: /Users/apple/Projects/cctech/todo/.claude/fleet/notes/B01-builder2.md
Routed: assumed-name contract for #29 → reports/28-builder2.md; tool/port findings → reports/24-tools-builder2.md and docs/ports.md; no decisions pending, no new lessons.

## Goal
Build stage sub-issues for the todo API as assigned by todo-coordinator (lead). My slice so far: S01 Local platform (#24).

## Done
- #24 docs/ports.md, block 14100–14119 (fc91897, pushed by coordinator).
- #24 tool check report (a3387ae, pushed).
- #28 S01 e2e tests: godog strict suite in test/e2e/platform (build tag e2e), root go.mod/go.sum (6f1d84e, NOT pushed). No-cluster run: 20 scenarios failed, 65 steps skipped, 0 undefined. Report: reports/28-builder2.md.

## State
- Step bodies after the Background step are unproven (no cluster existed). They get proven when #29 runs.
- go.mod/go.sum are mine until S01b. k3d, helm, tilt, buf, k6, kubectl-cnpg install awaits the user's OK via the coordinator; nothing installed by me.
- Coordinator said I will own the k3d cluster (name `todo`, context `k3d-todo`) once installs are OK'd and the e2e stage is reached.

## In progress
Nothing half-done. Waiting for the coordinator's answer on the #29 name contract and the next assignment.

## Uncommitted
None of mine.

## Held files
None (go.mod, go.sum, test/e2e/platform/** are mine by the coordinator's claim until S01b).

## Next steps
1. Read coordinator's reply on the #28 contract; change names in test/e2e/platform/names_test.go if #29 differs, re-run vet and the no-cluster run, commit.
2. If assigned #29 (S01 implementation: k3d config, Kustomize, Helm values, Tilt) or cluster creation: run `conv cards` for the files, wait for the install OK, use only ports from docs/ports.md, run `go test -tags e2e -count=1 ./test/e2e/platform` until green.
3. Report as reports/<issue>-builder2.md and message todo-coordinator `#<issue> done — <sha>`.

## Open questions
- #29 names (see contract list in reports/28-builder2.md): waiting on todo-coordinator.
- Brew install OK for k3d helm tilt buf k6 kubectl-cnpg: waiting on the user via the supervisor.

## Gotchas
- Never write go.mod or source with shell redirects; use `go mod init` / Edit / Write.
- Only the coordinator pushes; push as `<sha>:main` per memory.

## Conventions
`conv cards test/e2e/platform/suite_test.go go.mod` (go + godog cards); for #29: `conv cards deploy/k3d deploy/base deploy/overlays/local deploy/values`
