# Report E01 — events
Status: done
## What changed
docs/plan/job-queue.md rewritten for Postgres (CloudNativePG); spikes/events/river_pg_test.go added (River on Postgres, SKIP LOCKED relays); go.mod/go.sum updated.
## How it was verified
Postgres 17 container on 25432: `go test -run 'Postgres|SkipLocked'` pass. River on Postgres: first run 3.1 s (asked 3 s), retry gaps 1.1 s and 2.1 s, cancel and reschedule work. Two relays with FOR UPDATE SKIP LOCKED claimed 200 rows exactly once. Container removed. Not re-run on Postgres: transactional-insert rollback, Streams/inbox tests (ran on SQLite), hard-kill recovery, LISTEN/NOTIFY behind a pooler [unmeasured].
## Deviations from the brief and why
None. Added a judgement: relay should be a single active instance via Postgres advisory lock, because SKIP LOCKED can publish a todo's events out of order.
## Conventions
CONVENTIONS MISSING: pgx, river/riverpgxv5 (plus earlier list). No comments in code.
## Follow-ups / risks
Confirm provisional calls with user; pooler mode vs LISTEN/NOTIFY; outbox and river_job retention; thumbnail result path.
