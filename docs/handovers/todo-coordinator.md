# Handover — coordinator
Role: worker
Agent: todo-coordinator
Fleet dir: /Users/apple/Projects/cctech/todo/.claude/fleet
Brief: /Users/apple/Projects/cctech/todo/.claude/fleet/briefs/C01-coordinator.md
Written: 2026-12-11, context 150k
Notes: /Users/apple/Projects/cctech/todo/.claude/fleet/notes/C01-coordinator.md (claims table + full log; read it first)
Routed: decisions/progress → supervisor messages (board); per-stage verification → issue close comments; running log + claims → notes file. No new memory lessons.

## Goal
Coordinate builder1–3 to build S01, S01b, S02–S06 and close their issues (see brief). Loop: read builder messages, verify, push + close, assign with claims.

## Done (all pushed to main, last push …8ccd3b0)
- docs/ports.md fc91897 (block 14100–14119); tools report a3387ae.
- "Set up Gherkin format, tooling and conventions" (#6) 87d71c0, closed.
- "S01 Gherkin features: Local platform" (#25) cf8fdda, closed. S01 OpenAPI (#26) and DBML (#27) closed not planned.
- Conventions repo (not ours to push): 678c79f + cdbd947 (gherkin, k3d, kubernetes, kustomize, helm-values docs, bin/conv detection), verified.

## In progress
- builder1: conventions batch 2 (Tilt, CloudNativePG, cert-manager), then batch 3 (OpenAPI spec-authoring doc, buf/protobuf/grpc, DBML, go-kit). Reports to reports/C01-conv-batch*-builder1.md.
- builder2 PLAN for "S01 e2e tests: Local platform" (#28) RECEIVED, unanswered (WAITING on me). Pick (a): root go.mod now (module github.com/dineshsalunke/todo, only dep godog), godog strict, build tag `e2e`, suite in test/e2e/platform (suite_test.go, kubectl_test.go helper, one *_steps_test.go per Rule, optional README). Steps shell out to `kubectl --context k3d-todo`; probe pods (postgres, valkey, aws-cli images) do in-cluster checks; no port-forward. Names it wants fixed for #29: cluster `todo`, namespace `todo`, ingress 14101/14102, DB cluster `todo-db`, buckets `media` and `backups`. Proof: go vet clean; with no platform all scenarios fail on first step, none undefined; pass after #29. My view: approve once the supervisor OKs go.mod in S01 (asked in the seam message). #27 is closed n/a, so the blocked-by is moot. Put the fixed names into #29 via a comment (not body).
- builder3: "S02 Gherkin features: Sign up" (#31) DONE a50da5a, NOT yet reviewed/pushed. features/identity/sign-up.feature, @S02, 5 Rules, 10 scenarios, all @US-01; report 31-builder3.md. Two scenarios go beyond US-01 (malformed email refused; refused sign-up leaves the first account unchanged): decide keep or drop. builder3 idle, WAITING next assignment (claim features/identity/ ends when #31 closes).
- Supervisor asked user to OK `brew install k3d helm tilt buf k6 kubectl-cnpg`; builder2 installs and owns the k3d cluster. No answer yet.

## Uncommitted
- notes and this handover: committed together at this seam.

## Next steps
1. Re-register, `ListAgents` (builder2 = `todo-builder2 [fc1db4]`; offline duplicate exists).
2. Answer builder2's #28 plan; if it creates go.mod in S01, get supervisor OK first.
3. Verify builder3's #31, push, close; then next design stages ahead of time: S02 OpenAPI (#32) needs #7 setup + OpenAPI/buf docs (builder1 batch 3); S02 DBML (#33) needs #8 setup + DBML doc.
4. S01 implementation (#29) is gated on Tilt + CNPG docs (batch 2) and the installs.
5. Before every push: `git log origin/main..main`.

## Open questions
- Install OK (user, via supervisor). go.mod in S01 (supervisor, once builder2's plan arrives).

## Gotchas
- Supervisor's session holds incoming messages for user approval (different permission mode); tell the user when a notice says held.
- `conv cards` only detects files that exist on disk; test with real files.
- Issue bodies: don't edit until todo-issues reports its refresh done; comments OK. #12 becomes S01b.

## Conventions
None loaded (coordinator writes no code).
