# Notes R01 — events
- Valkey 8.1.9 container on 26379, asynq v0.26.0 all tests pass. Delayed/retry timing is ~5 s granularity (forwarder tick): 3 s ask fired at 5.3 s.
- Graceful-shutdown test is not a crash test; hard-kill recovery not run.
- Outbox → Streams PoC passes; duplicate from relay crash deduped by inbox.
- River v0.51.2 + riversqlite + modernc sqlite works; InsertTx shares tx; retries 1 s granularity. Needs db.SetMaxOpenConns(1).
- goqite: no backoff, no key-based cancel; not run. backlite: not evaluated beyond repo stats.
- Dropped sed -i on test file (source-edit rule); used Edit.
- Container todo-events-valkey stopped and removed.
