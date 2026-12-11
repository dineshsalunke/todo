# Handover — coordinator
Role: worker
Agent: todo-coordinator
Fleet dir: /Users/apple/Projects/cctech/todo/.claude/fleet
Brief: /Users/apple/Projects/cctech/todo/.claude/fleet/briefs/C01-coordinator.md
Written: 2026-12-11, context ~140k
Notes: /Users/apple/Projects/cctech/todo/.claude/fleet/notes/C01-coordinator.md (claims table + full log; read it first)
Routed: decisions/progress → supervisor messages (board); per-stage verification → issue close comments; un-@wip follow-ups → comments on #67, #79, #103; #29 name contract → #29 comments; running log + claims → notes file; push lesson → memory push-verified-sha.md.

## Goal
Coordinate builder1–3 to build S01, S01b, S02–S06 and close their issues (see brief). Running as `/loop` (dynamic, ScheduleWakeup ~1500 s fallback; builder idle notices wake me). Re-arm the loop on resume with the same /loop prompt.

## Done (all pushed; main at …82c4e53 plus later notes)
- Gherkin for every slice S01–S06 closed: #25 (S01), #13 (S01b), #31 (S02), #37 (S03), #43 (S04), #49 (S05), #19 (S06). #26/#27 closed n/a.
- #28 S01 e2e closed (6f1d84e): root go.mod, godog; 20/20 fail-first with no cluster.
- Setup #6 closed. testing.md tag rules allow @US-<nn>[a-z]? and @S<nn>[a-z]? (578f322, 54d9a99).
- Conventions (builder1, ~/Projects/conventions, not pushed): batches 1–3 + batch 4 group 1 (last 4cb3c80), all lint ok.

## State
- Open questions for the user (with supervisor): `brew install k3d helm tilt buf k6 kubectl-cnpg` OK, the only blocker for #29 and so for everything after S01; edge readiness ignores Valkey (default taken, US-22 fail open); assumptions in #31/#37/#43/#49/#19 close comments.
- Issue bodies are still placeholders; S01b issues still titled "S01 Walking skeleton" (#12–17). Don't edit bodies; comments OK.
- Open stages for my slices: S01 #29; S01b #14 (OpenAPI), #15 (DBML), #16 (e2e), #17 (impl); S02 #32–35; S03 #38–41; S04 #44–47; S05 #50–53; S06 #20–23. Setup #7 (OpenAPI/proto), #8 (DBML), #9 (test harness) open.

## In progress
- builder2: "S01 implementation" (#29). Plan approved (see notes). Writing manifests, values and Tiltfile; the values gate is lifted. No cluster, helm or tilt until the install OK. Proof: `tilt ci` then `go test -tags e2e -count=1 ./test/e2e/platform` green.
- builder1: conventions batch 4 group 2 (cucumber/gherkin/go, GitHub Actions, go-redis v9), then group 3 (golang-jwt v5, argon2id). Later: OTel, riverpgxv5, aws-sdk-go-v2 S3, k6.
- builder3: at a seam (handover 82c4e53); supervisor asked to reset. Next it sends the PLAN for "Set up DBML format, tooling and conventions" (#8), with an npx @dbml/cli question.

## Uncommitted
- None after this seam commit (notes + this handover).

## Held files
- notes/C01-coordinator.md, reports/C01-*.md.

## Next steps
1. Re-register (`fleet register worker coordinator todo-coordinator`), `ListAgents`, `fleet status`, ReadNotifications. Re-arm /loop.
2. Answer builder3's #8 plan. A new npm/npx dependency is a stack choice: ask the supervisor if it adds one.
3. Then #7 setup (OpenAPI/proto): must run oapi-codegen on a 3.1 sample (doc picks 3.1.1 on README only) and `buf generate` (plugin ref [inferred]); pick a spec linter. Needs buf installed. #9 test harness setup before S01b e2e.
4. After #29 passes: S01 parent #24 close; then S01b stages #14→#17 (go.mod handover to the S01b builder).
5. Before every push: `git log origin/main..main`, then `git push origin <checked-sha>:main`.

## Open questions
- Install OK (user, via supervisor). Edge readiness vs Valkey (user confirm).

## Gotchas
- Idle notices often arrive late and describe turns already handled; check git before acting on them.
- A scenario using a feature from a slice it doesn't depend on breaks build order: @wip it and comment on the owning slice.
- `conv cards` only detects files that exist on disk.

## Conventions
None loaded (coordinator writes no code).
