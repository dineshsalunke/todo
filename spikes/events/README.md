# spikes/events

Throwaway proof of concept for the job queue spike (docs/plan/job-queue.md). Not production code.

Needs Valkey on 127.0.0.1:26379 for the asynq and Streams tests:

    docker run -d --name todo-events-valkey -p 127.0.0.1:26379:6379 valkey/valkey:8
    go test -count=1 -v ./...
    docker rm -f todo-events-valkey

River tests use a temporary SQLite file and need no container.
