package events

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

const postgresURL = "postgres://postgres:pw@127.0.0.1:25432/postgres"

func newPostgresPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, postgresURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	return pool
}

func newPostgresRiver(t *testing.T, pool *pgxpool.Pool, worker *reminderWorker) *river.Client[pgx.Tx] {
	t.Helper()
	ctx := context.Background()
	driver := riverpgxv5.New(pool)
	migrator, err := rivermigrate.New(driver, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		t.Fatal(err)
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, worker)
	client, err := river.NewClient(driver, &river.Config{
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 4}},
		Workers: workers,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Stop(ctx) })
	return client
}

func schedulePostgresReminder(ctx context.Context, pool *pgxpool.Pool, client *river.Client[pgx.Tx], todoID string, delay time.Duration) (int64, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	result, err := client.InsertTx(ctx, tx, reminderArgs{TodoID: todoID}, &river.InsertOpts{ScheduledAt: time.Now().Add(delay)})
	if err != nil {
		return 0, err
	}
	return result.Job.ID, tx.Commit(ctx)
}

func TestRiverPostgresDelayedCancelRescheduleRetry(t *testing.T) {
	ctx := context.Background()
	pool := newPostgresPool(t)
	rec := newRecorder()
	client := newPostgresRiver(t, pool, &reminderWorker{rec: rec, failures: 2})
	start := time.Now()
	first, err := schedulePostgresReminder(ctx, pool, client, "keep", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	cancelled, err := schedulePostgresReminder(ctx, pool, client, "cancel", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{cancelled, first} {
		if _, err := client.JobCancel(ctx, id); err != nil {
			t.Fatalf("cancel: %v", err)
		}
	}
	if _, err := schedulePostgresReminder(ctx, pool, client, "keep", 3*time.Second); err != nil {
		t.Fatalf("reschedule: %v", err)
	}
	if !waitFor(t, 25*time.Second, func() bool { return rec.count("keep") == 3 }) {
		t.Fatalf("expected 3 attempts, got %d", rec.count("keep"))
	}
	calls := rec.calls["keep"]
	t.Logf("first run after %s (asked 3s); retry gaps %s, %s", calls[0].Sub(start).Round(100*time.Millisecond),
		calls[1].Sub(calls[0]).Round(100*time.Millisecond), calls[2].Sub(calls[1]).Round(100*time.Millisecond))
	if rec.count("cancel") != 0 {
		t.Fatal("cancelled job ran")
	}
}

func TestOutboxSkipLockedLetsTwoRelaysShareWork(t *testing.T) {
	ctx := context.Background()
	pool := newPostgresPool(t)
	if _, err := pool.Exec(ctx, `CREATE TABLE outbox (id BIGSERIAL PRIMARY KEY, event_id TEXT, published_at TIMESTAMPTZ);
		INSERT INTO outbox(event_id) SELECT 'e'||g FROM generate_series(1,200) g`); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	seen := map[string]int{}
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for claimBatch(ctx, pool, &mu, seen) > 0 {
			}
		}()
	}
	wg.Wait()
	if len(seen) != 200 {
		t.Fatalf("expected 200 distinct events, got %d", len(seen))
	}
	for id, n := range seen {
		if n != 1 {
			t.Fatalf("event %s claimed %d times", id, n)
		}
	}
	t.Log("two relays claimed 200 events with FOR UPDATE SKIP LOCKED: each exactly once")
}

func claimBatch(ctx context.Context, pool *pgxpool.Pool, mu *sync.Mutex, seen map[string]int) int {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id, event_id FROM outbox WHERE published_at IS NULL ORDER BY id LIMIT 10 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0
	}
	ids, events := []int64{}, []string{}
	for rows.Next() {
		var id int64
		var eventID string
		if rows.Scan(&id, &eventID) == nil {
			ids, events = append(ids, id), append(events, eventID)
		}
	}
	rows.Close()
	time.Sleep(5 * time.Millisecond)
	if _, err := tx.Exec(ctx, `UPDATE outbox SET published_at = now() WHERE id = ANY($1)`, ids); err != nil {
		return 0
	}
	if tx.Commit(ctx) != nil {
		return 0
	}
	mu.Lock()
	defer mu.Unlock()
	for _, eventID := range events {
		seen[eventID]++
	}
	return len(ids)
}
