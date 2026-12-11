# Handover — supervisor
Role: supervisor
Agent: todo-supervisor
Fleet dir: /Users/apple/Projects/cctech/todo/.claude/fleet
Written: 2026-12-11 ~17:05, context ~132k
Routed: all decisions (Postgres/CNPG, SeaweedFS, Traefik + own edge, gRPC v1/mTLS v2, k3d only, libraries, push policy, conventions repo rules) → board Decisions; task state → board Tasks; scope → PLAN.md, docs/plan/{platform,job-queue,backlog}.md; build claims → .claude/fleet/notes/C01-coordinator.md (coordinator owns).

## Goal
Multi-user todo API (Go, go-kit, gRPC, Postgres via CNPG, Valkey, SeaweedFS, k3d). Now in build phase: coordinator + 3 builders build slices S01–S06 from GitHub issues (dineshsalunke/todo).

## Done
- Research all accepted: platform 31469ef + a077b7c (S01 split into S01 Local platform + S01b Walking skeleton), events a8fd660 (River on PG, one relay per service via advisory lock), obs cb2e395 (OTel, VictoriaMetrics, Jaeger), backlog artifact 4965c9d.
- Briefs: C01-coordinator.md, B01-builder.md. Spawned coordinator (Opus, w5Z:p9), builder1–3 (Sonnet, w5Z:pA–pC). Coordinator /loop started via `fleet send`.

## State
- Issues worker filing all 36 slices (~35 min from ~17:00), reworded #6–#9 to setup tasks, closed #4 #5 #11. Will reply "I01 done — <sha>" with S01–S06 numbers; #12 → S01b, #18 = S06.
- builder1 on conventions batch 1 (Gherkin, k3d, k8s + Kustomize, Helm) and extending ~/Projects/conventions/bin/conv detection. builders 2/3 stand-by until S01 issues exist.
- Idle old workers: artifacts, events, obs, platform (user may close tabs).

## In progress (updated ~17:40, context 143k)
- ~17:55 update: coordinator /loop restarted after its reset. builder2 reset (f35f8c0), idle until tools installed. #28 closed (root go.mod, godog). Gherkin for S02–S06 reviewed; builder3 on S01b Gherkin (#13). Platform worker did P02 stories.md (39bad12), now on P02b features.md (MinIO/SQLite wording) — verify its "P02b done" message.
- Assumptions shown to user (keep unless told): API key needs a name, private per user, shows last-used date; blank title / invalid due date / unknown priority refused; missing and foreign todo both 404.
- ~18:05: coordinator reset again (962411d). ITS /loop IS NOT RE-ARMED: on resume, `fleet send coordinator "/loop Coordinate the build of S01–S06 per your brief .claude/fleet/briefs/C01-coordinator.md and your handover: each iteration read builder messages, verify finished stages, push and close, assign next work with claims, update your notes. Stop when all 7 slice parents are closed."` once it is idle. builder3 reset (82c4e53), on DBML setup plan (#8). Gherkin S01–S06 + S01b all closed. P02b features.md done b6efeb0.
- User asked to open the backlog artifact: opened docs/artifacts/backlog.html locally.
- builder1 reset twice (latest 179d941); next: conventions buf/protobuf/grpc-go, DBML, go-kit.
- PENDING USER OK: `brew install k3d helm tilt buf k6 kubectl-cnpg` (builder2 installs; 1 Postgres instance default). Blocks "S01 Implementation" (#29).
- Gherkin assumptions shown to user (Sign up: malformed email refused, refused sign-up leaves first account unchanged; Log in: case-insensitive email, password hidden, foreign-key/missing token refused, signup/login need no token). No answer yet = keep.
- Filed: S01 Local platform #24 (#25–29), S02 #30, S03 #36, S04 #42, S05 #48, S06 #18, S01b #12. I01 done message not yet received.
- My messages to the coordinator get held (mode mismatch); user approves in its tab.

## Uncommitted
- .claude/fleet/ is untracked (board, briefs, members). .impeccable/mocks/, .impeccable/review/ intentionally uncommitted.

## Next steps
1. On I01 done: verify a few issues (S01 new, #12 retitled S01b, #18 refreshed), board I01b → done, forward S01–S06 numbers to coordinator if it lacks them.
2. Answer coordinator escalations; user decisions only from the user.
3. Reset builders/coordinator at seams (`fleet reset <name> <handover>`).
4. Still open for user: rate-limit + k6 defaults; R01 provisional calls (separate thumbnailer, Valkey AOF everysec, River rescue per queue).
5. Later: architecture artifact (artifacts worker) incl. backlog fixes (S30 MinIO label, arcs crossing labels).

## Open questions
See board (rate limits/k6 numbers, R01 provisional calls).

## Gotchas
- Spawned workers run in bypassPermissions mode (FLEET_PERMISSION_MODE); messages to them were delivered fine this session.
- A newly spawned session isn't reachable by SendMessage until it has started; retry later.
- Conventions repo (~/Projects/conventions) holds other projects' uncommitted edits; INDEX.md must not be committed by builder1.

## Conventions
No code yet in this repo; builders run `conv cards <paths>`.
