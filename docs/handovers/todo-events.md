# Handover — events
Role: worker
Agent: todo-events
Fleet dir: /Users/apple/Projects/cctech/todo/.claude/fleet
Brief: /Users/apple/Projects/cctech/todo/.claude/fleet/briefs/E01-events.md (earlier: R01-events.md)
Written: 2026-12-11, context ~126k
Notes: /Users/apple/Projects/cctech/todo/.claude/fleet/notes/R01-events.md
Routed: findings → docs/plan/job-queue.md; measurements → reports/R01-events.md, reports/E01-events.md; decisions → board via supervisor (relay advisory lock, pooler direct to CNPG rw, provisional thumbnail/AOF/rescue calls)

## Goal
Job queue and events spike (R01) and its Postgres update (E01).
## Done
- R01: 3aeb8af, dbfb2eb, ea9940e (accepted). E01: a8fd660 (accepted). Final doc tweak (pooler and relay settled) committed with this handover.
## State
- Recommendation: River on Postgres for in-service jobs; outbox → Valkey Streams between services; one active relay via Postgres advisory lock; thumbnail worker separate stateless consumer; Valkey AOF everysec plus outbox replay.
- No containers running (valkey and postgres test containers removed).
## In progress
Nothing.
## Uncommitted
None of mine.
## Held files
None (claims released).
## Next steps
Stay idle until the supervisor assigns new work. Unmeasured items (hard-kill recovery, throughput, Postgres rollback test) belong to slices S01b and S15.
## Open questions
Provisional calls await user confirmation (supervisor).
## Gotchas
No `sed -i`, no `git checkout`, even on go.mod. Spike tests need Valkey on 26379 and Postgres on 25432 (see spikes/events/README.md).
## Conventions
conv cards spikes/events/asynq_test.go spikes/events/river_pg_test.go
