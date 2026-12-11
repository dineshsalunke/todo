# Events and background jobs — research spike

Answers the research spike "lightweight job queue for side effects" (#4). Proof of concept: `spikes/events/` (run with `go test -v ./...`). Constraint: nothing new beyond Valkey and the database. The database is **Postgres via CloudNativePG, one database and role per service** (board decision). Several replicas of a service may run at once.

## Recommendation

Two separate problems, two small tools:

1. **Background jobs inside a service** (reminders, webhook delivery): **River on Postgres** (`riverpgxv5`). The job row is written in the same transaction as the business write, so a job exists if and only if the write committed. No outbox is needed for jobs.
2. **Events between services** (todo → notification, todo → media): a **transactional outbox table in the producer's Postgres, a relay, and a Valkey Stream with one consumer group per consuming service**. The consumer writes an inbox row (event id) and, if needed, its own River job in one transaction, then acknowledges. About 150 lines of our own code; no library.
3. **Thumbnails**: the media service writes an `attachment.uploaded` event to its outbox; a separate stateless thumbnail worker deployment consumes it from Valkey Streams (provisional call, to be confirmed with the user). The worker needs no database of its own for the queue; it reads the stream and writes the result back through the media service or an event.

**Runner-up: asynq on Valkey** for jobs. It works on Valkey 8.1 and its timing is good once `DelayedTaskCheckInterval` is lowered from its 5 s default. Its weakness is the enqueue: the job lives in Valkey and the business write lives in Postgres, so it needs its own outbox to avoid a dual write. It also adds job state to Valkey, which River on Postgres avoids.

## What changed with Postgres (vs the earlier SQLite plan)

- River's native Postgres driver is its best-tested one; the SQLite driver was the younger of the two. The SQLite single-writer limit is gone.
- River wakes workers with `LISTEN/NOTIFY` and falls back to polling. Behind a connection pooler in transaction mode (such as PgBouncer) `LISTEN` does not work, so River's own pool needs session connections or polling only. CloudNativePG's pooler is optional; check the platform choice.
- Many pods can run workers for the same queue at once. River coordinates them with row locks, and elects one leader for maintenance (rescue, cleanup, scheduling).
- Jobs and events live in the same database as the todo data. Backups, `pg_dump` and failover cover them too. Job tables grow: keep River's job retention short.
- The outbox relay can run with 2+ replicas (see below).

## What was run, and what was only read

Valkey 8.1.9 container (reports as Redis 7.2.4), Postgres 17 container, Go 1.27.3, River v0.51.2, asynq v0.26.0. The outbox and Streams tests ran against SQLite in the first round; the Streams, relay and inbox logic does not depend on the database, but it was **not** re-run against Postgres.

| Check | Result | Status |
|---|---|---|
| River on **Postgres**: delayed 3 s, cancel, reschedule, retry with `NextRetry` of `attempt` seconds | first run 3.1 s; retry gaps 1.1 s and 2.1 s | measured |
| River on SQLite (earlier PoC): same scenario | first run 3.2 s; gaps 1.1 s, 2.1 s; job insert and rollback share the business transaction | measured |
| Two relays, `FOR UPDATE SKIP LOCKED`, 200 outbox rows, batches of 10 | each row claimed exactly once | measured |
| Outbox → relay → Stream → consumer group; relay crash after XADD before marking | 1 duplicate in the stream, dropped by the inbox table (run on SQLite) | measured |
| `XAUTOCLAIM` moves an unacked message to another consumer on Valkey 8.1 | pass | measured |
| asynq on Valkey: delayed, retry, dead set, duplicate task id, delete, requeue on shutdown | all pass; delayed 3 s ask fired at 3.5 s with a 500 ms check interval (5.3 s at the default) | measured |
| River on Postgres: transactional insert and rollback | not re-run; the same `InsertTx` path was proven on SQLite and is River's documented Postgres behaviour | [unmeasured] |
| Hard-kill recovery for River or asynq | not tested. River's default rescues a stuck job after **1 hour** (`RescueStuckJobsAfter`), read from source | [unmeasured] |
| Throughput, `LISTEN/NOTIFY` behind a pooler | not tested | [unmeasured] |
| goqite (`jobs/runner.go`, `goqite.go` read), backlite (README read) | not run | [unmeasured] |

## Comparison

| | River + Postgres | asynq + Valkey | Streams, hand-rolled | goqite | backlite |
|---|---|---|---|---|---|
| Delayed jobs | yes, `ScheduledAt` | yes, `ProcessIn`; timer tick 5 s by default, configurable | no: needs our own sorted set and Lua | yes, per-message delay | yes |
| Retries and backoff | yes, per-worker `NextRetry` | yes, `RetryDelayFunc` | all ours | no backoff; re-received after timeout up to `MaxReceive` | yes |
| At-least-once | yes | yes | yes (consumer group, `XAUTOCLAIM`) | yes | yes |
| Idempotency | worker's job; unique-job options exist | worker's job; `TaskID` and `Unique` | inbox table | worker's job | worker's job |
| Outbox fit | job insert joins the business transaction: no outbox for jobs | needs an outbox (dual write) | is the event transport | joins the transaction (SQLite/Postgres) | joins the transaction (SQLite only [unverified for Postgres]) |
| Cancel and reschedule | cancel by job id, then insert (keep the id on the reminder row) | `TaskID` plus `Inspector.DeleteTask`; duplicate id gives `ErrTaskIDConflict`, so delete then enqueue | all ours | delete by id only | by task id |
| Dead jobs | `discarded` state, queryable with SQL | archived set, `Inspector` | all ours | stays in table | failed tasks, web UI |
| Observability | SQL on `river_job`; River UI [unmeasured] | `Inspector`, asynqmon, Prometheus exporter | ours | SQL | web UI |
| go-kit fit | plain `Work(ctx, job)`; wrap in our middleware | plain handler | plain | plain | typed queues, plain callbacks |
| Maintenance | releases through Nov 2026, Postgres is the main target | last tag Feb 2026, commits to Nov 2026; Valkey not documented as supported | n/a | v0.4.0 Feb 2026, 544 stars | v0.8.0 Oct 2026, 157 stars |
| Extra infra | none | Valkey with persistence | Valkey | none | none |

Not recommended: goqite (no backoff, cancel only by message id, small project) and backlite (one maintainer, small user base, SQLite-first). Neither was run. A hand-rolled Streams job queue is more code than any library and is only worth it for events.

## Fit to our jobs

- **Reminders** (notification service). Fire at `due − lead time`. On todo created, due date changed, done or deleted, the todo service writes an event to its outbox. The notification service consumes it and, in one transaction, writes the inbox row, cancels the old job (id kept in a `reminders` table keyed by todo id) and inserts the new one. A lead-time change comes from an identity event and needs the notification service to keep the due dates it has seen. The `reminders` table is also the check "is this reminder still wanted" if a stale job runs.
- **Webhook delivery** (notification service). One River job per delivery, custom `NextRetry` with exponential backoff and jitter, a max attempt count, `discarded` jobs kept for inspection. Receivers must tolerate duplicates: send the job id as an idempotency header.
- **Thumbnails** (media service + separate thumbnail worker). Media publishes `attachment.uploaded` through its outbox. The worker is a stateless deployment with a consumer group on `events:media`, so it scales by adding replicas. It downloads from MinIO, runs image code or ffmpeg, uploads the thumbnail and publishes `attachment.thumbnail_ready` (through the worker's own outbox, or a direct call to the media service; decide in the media slice). A failed thumbnail is retried by not acknowledging (`XAUTOCLAIM` after an idle time) and counted by delivery count; after N deliveries it goes to a dead-letter stream. Idempotent by attachment id.

## Event envelope and outbox row

Every event carries: `event_id` (unique, from the producer, used for dedupe), `topic` (for example `todo.created`), `payload` (JSON), `occurred_at`, and **`traceparent`** (W3C trace context, reserved at the request of the observability spike so traces continue across Streams consumers). The outbox table has the same fields plus `id BIGSERIAL` (order) and `published_at`. The PoC outbox already stores and forwards `traceparent`. River job args should also carry the `traceparent` so a job's span links to the request that caused it.

Stream rules: one stream per producing service (`events:todo`), one consumer group per consuming service, approximate `MAXLEN` trim, `XAUTOCLAIM` for stuck messages, consumers dedupe on `event_id`.

### Relay with 2+ replicas

- **Order matters per todo** (an update must not overtake its create). With `FOR UPDATE SKIP LOCKED`, two relays take different batches and can publish them out of order. The PoC proved that SKIP LOCKED never double-claims, not that it keeps order.
- **Recommended: one active relay at a time, chosen with a Postgres advisory lock** (`pg_try_advisory_lock(key)` on a dedicated session connection, held while publishing; the other replicas retry every few seconds). The lock is released when the connection or pod dies, so failover is automatic. Order is by outbox `id`. At-least-once still holds: the relay may crash after XADD and before marking, so the consumer's inbox dedupe stays required.
- **Alternative if one relay becomes the bottleneck:** SKIP LOCKED with several relays, plus a consumer that tolerates reordering (version number or `occurred_at` check per todo). More complex; only if measured.
- Wake-up: poll every 200–500 ms, or `LISTEN/NOTIFY` from a trigger on the outbox table with polling as the fallback.

## Provisional calls (to be confirmed with the user)

- Thumbnail worker: separate stateless deployment, fed by a media event on Valkey Streams.
- Valkey: AOF on with `appendfsync everysec` (can lose about one second of writes on a crash), with the outbox as the replay path. The relay marks `published_at` once XADD succeeds, so replay means re-publishing outbox rows (keep them for N days and allow a re-publish from a checkpoint); consumers already dedupe on `event_id`. Without AOF or a replay path, a Valkey restart or `MAXLEN` trim of unread entries would lose events.
- River rescue: set `RescueStuckJobsAfter` and a `JobTimeout` per queue in the reminders and webhooks slice (short, for example 5 minutes); the default is 1 hour. A hard-kill test is part of that slice.

## Risks

- **River workers and the pooler.** `LISTEN/NOTIFY` needs session connections; test against the CloudNativePG pooler setting we choose.
- **Table growth.** `river_job` and the outbox need retention (River's cleaner, and a job that deletes published outbox rows after N days).
- **Out-of-order events** if the relay is ever run with SKIP LOCKED (see above).
- **Conventions docs are missing** for asynq, go-redis, goqite, pgx, River (`riverpgxv5`, `riversqlite`), `modernc.org/sqlite`. The spike uses them; real slices need docs for River, pgx and go-redis first.

## Open questions

- Confirm the provisional calls above with the user.
- Thumbnail result path: worker publishes `attachment.thumbnail_ready` or calls the media service?
- Settled: River and the relay connect straight to the CloudNativePG `rw` service, not PgBouncer, so `LISTEN/NOTIFY` works. Relay choice settled: one active relay per service via a Postgres advisory lock. Unmeasured items go to the S01b and S15 slices.
