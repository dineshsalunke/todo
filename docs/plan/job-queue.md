# Events and background jobs — research spike

Answers the research spike "lightweight job queue for side effects" (#4). Proof of concept: `spikes/events/` (run with `go test -v ./...`). Constraint: nothing new beyond Valkey and SQLite (one SQLite per service, one pod per service, decided on the board).

## Recommendation

Two separate problems, two small tools:

1. **Background jobs inside a service** (reminders, webhook delivery, thumbnails): **River on SQLite**. The job row is written in the same SQLite transaction as the business write, so a job exists if and only if the todo write committed. No outbox is needed for jobs.
2. **Events between services** (todo → notification, todo → media): a **transactional outbox in the producer's SQLite, a relay, and a Valkey Stream with one consumer group per consuming service**. The consumer writes an inbox row (event id) and its own River job in one transaction, then acknowledges. About 150 lines of our own code; no library.

**Runner-up: asynq on Valkey** for jobs. It works on Valkey 8.1, but it needs its own outbox to enqueue safely (a dual write, SQLite + Valkey) and its timers tick every 5 s. Pick it only if we later want job state to live outside the service volumes.

## What was run, and what was only read

Valkey 8.1.9 container (reports as Redis 7.2.4), Go 1.27.3, River v0.51.2 + `riversqlite`, asynq v0.26.0, `modernc.org/sqlite` (pure Go, no cgo).

| Check | Result | Status |
|---|---|---|
| asynq runs on Valkey: delayed job, retry with backoff, dead set, duplicate task id, delete, requeue on shutdown | all pass | measured |
| asynq delayed job asked for 3 s | fired at 5.3 s | measured |
| asynq retry with delay function of 1 s then 2 s | gaps were 4.3 s and 5.3 s | measured |
| River on SQLite: delayed, cancel, reschedule, retry with custom backoff | first run 3.2 s (asked 3 s); retry gaps 1.0 s and 2.1 s | measured |
| River job insert and todo write in one SQLite transaction; rollback drops the job | pass | measured |
| Outbox → relay → Stream → consumer group; relay crash after XADD before marking | 1 duplicate in the stream, dropped by inbox table | measured |
| `XAUTOCLAIM` moves an unacked message to another consumer | pass | measured |
| asynq recovery after a **hard** kill (lease expiry) | not tested; the shutdown test is graceful | [unmeasured] |
| River recovery after a hard kill (rescuer) | not tested | [unmeasured] |
| Throughput, SQLite write contention between app and River | not tested | [unmeasured] |
| goqite, backlite | read from source and docs only, not run | [unmeasured] |

## Comparison

| | River + SQLite | asynq + Valkey | Streams, hand-rolled | goqite (SQLite) | backlite (SQLite) |
|---|---|---|---|---|---|
| Delayed jobs | yes, `ScheduledAt` | yes, `ProcessIn`; 5 s tick | no: needs our own sorted set and Lua | yes, per-message delay | yes |
| Retries and backoff | yes, per-worker `NextRetry`, 1 s granularity | yes, `RetryDelayFunc`, effective 5 s granularity | all ours | fixed re-receive timeout, no backoff | basic |
| At-least-once | yes | yes | yes (consumer group, `XAUTOCLAIM`) | yes (visibility timeout) | yes |
| Idempotency | worker's job; unique-job options exist | worker's job; `TaskID` and `Unique` | inbox table | worker's job | worker's job |
| Outbox fit | job insert joins the business transaction: no outbox for jobs | needs an outbox (dual write) | is the event transport | job insert joins the transaction | joins the transaction |
| Cancel and reschedule | cancel by job id, then insert (store the id on the reminder row) | `TaskID` plus `Inspector.DeleteTask`; duplicate id returns `ErrTaskIDConflict`, so delete then enqueue | all ours | delete by id only | delete by id only |
| Dead jobs | `discarded` state, queryable with SQL | archived set, `Inspector` | all ours | stays in table, not received again | partial |
| Observability | SQL on `river_job`; River UI exists [unmeasured on SQLite] | `Inspector`, asynqmon, Prometheus exporter | ours | SQL | SQL |
| go-kit fit | plain `Work(ctx, job)`; wrap in our middleware | plain handler | plain | plain | ties to web framework [unmeasured] |
| Maintenance | releases through Nov 2026; SQLite driver in the main repo and changelog | last tag Feb 2026, commits to Nov 2026; Valkey not documented as supported | n/a | v0.4.0 Feb 2026, 544 stars | v0.8.0 Oct 2026, 157 stars |
| Extra infra | none | Valkey with persistence | Valkey | none | none |

Not recommended: goqite and backlite (no backoff or no cancel by key, small projects, more to build on top). A hand-rolled Streams job queue is more code than any library and is only worth it for events.

## Fit to our jobs

- **Reminders** (notification service). Fire at `due − lead time`. On todo created or due date changed or todo done or deleted, the todo service writes an event to its outbox. The notification service consumes it and, in one transaction, writes the inbox row, cancels the old job (id kept in a `reminders` table keyed by todo id) and inserts the new one. Lead-time change comes from an identity event and needs the notification service to keep the due dates it has seen. The `reminders` table is also the answer to "is this reminder still wanted" if a stale job runs.
- **Webhook delivery** (notification service). One job per delivery, custom `NextRetry` with exponential backoff and jitter, a max attempt count, `discarded` jobs kept for inspection. Receivers must tolerate duplicates: send the job id as an idempotency header.
- **Thumbnails** (media service). The media service enqueues its own job when an upload is confirmed. The worker must run **in the media pod**, because River's queue is in the media SQLite file, and SQLite cannot be shared across pods. If the thumbnail worker must scale as a separate deployment, thumbnails need a Valkey Stream instead (media publishes `attachment.uploaded` to its own stream, the worker consumes it). Brought to the supervisor: see the open questions.

## Event envelope and outbox row

Every event carries: `event_id` (unique, from the producer, used for dedupe), `topic` (for example `todo.created`), `payload` (JSON), `occurred_at`, and **`traceparent`** (W3C trace context, reserved here at the request of the observability spike so traces continue across Streams consumers). The outbox table has the same fields plus `published_at`. The PoC outbox already stores and forwards `traceparent`. River jobs should copy the `traceparent` into their args so a job's span links to the request that caused it.

Stream rules from the PoC: one stream per producing service (`events:todo`), one consumer group per consuming service, approximate `MAXLEN` trim, `XAUTOCLAIM` for stuck messages, consumers dedupe on `event_id`.

## Risks

- **SQLite single writer.** River's fetch, heartbeat and cleanup writes share the file with app writes. Fine at todo-app scale; under load it needs `busy_timeout`, WAL and short transactions. Not load tested.
- **River's SQLite driver is the younger of its two drivers.** The changelog shows steady SQLite fixes through Nov 2026 (e.g. metadata merge, list pagination, cleanup). Pin the version and read the changelog on upgrades.
- **Valkey durability.** The test container ran with `appendonly no`. If events must survive a Valkey restart, the deployment needs AOF. The outbox keeps the source of truth, so the relay can re-send; consumers dedupe, so replays are safe.
- **Conventions docs are missing** for asynq, go-redis, goqite, `modernc.org/sqlite`, River. Only the spike uses them so far; River and go-redis need docs before slice code uses them.
