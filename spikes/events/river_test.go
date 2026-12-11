package events

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riversqlite"
	"github.com/riverqueue/river/rivermigrate"
)

type reminderArgs struct {
	TodoID string `json:"todoId"`
}

func (reminderArgs) Kind() string { return "reminder" }

type reminderWorker struct {
	river.WorkerDefaults[reminderArgs]
	rec      *recorder
	failures int
}

func (w *reminderWorker) Work(ctx context.Context, job *river.Job[reminderArgs]) error {
	attempt := w.rec.add(job.Args.TodoID)
	if attempt <= w.failures {
		return errors.New("receiver returned 503")
	}
	return nil
}

func (w *reminderWorker) NextRetry(job *river.Job[reminderArgs]) time.Time {
	return time.Now().Add(time.Duration(job.Attempt) * time.Second)
}

func newRiver(t *testing.T, db *sql.DB, worker *reminderWorker) *river.Client[*sql.Tx] {
	t.Helper()
	ctx := context.Background()
	driver := riversqlite.New(db)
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
		Queues:            map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 4}},
		Workers:           workers,
		FetchPollInterval: 200 * time.Millisecond,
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

func scheduleReminder(ctx context.Context, db *sql.DB, client *river.Client[*sql.Tx], todoID string, delay time.Duration) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO todos(id,title) VALUES(?,?)`, todoID, "t"); err != nil {
		return 0, err
	}
	result, err := client.InsertTx(ctx, tx, reminderArgs{TodoID: todoID}, &river.InsertOpts{ScheduledAt: time.Now().Add(delay)})
	if err != nil {
		return 0, err
	}
	return result.Job.ID, tx.Commit()
}

func TestRiverSQLiteDelayedCancelRescheduleRetry(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)
	rec := newRecorder()
	client := newRiver(t, db, &reminderWorker{rec: rec, failures: 2})
	start := time.Now()
	first, err := scheduleReminder(ctx, db, client, "keep", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	cancelled, err := scheduleReminder(ctx, db, client, "cancel", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.JobCancel(ctx, cancelled); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if _, err := client.JobCancel(ctx, first); err != nil {
		t.Fatalf("cancel for reschedule: %v", err)
	}
	if _, err := scheduleReminder(ctx, db, client, "keep", 3*time.Second); err != nil {
		t.Fatalf("reschedule: %v", err)
	}
	if !waitFor(t, 25*time.Second, func() bool { return rec.count("keep") == 3 }) {
		t.Fatalf("expected 3 attempts (2 failures + success), got %d", rec.count("keep"))
	}
	calls := rec.calls["keep"]
	t.Logf("first run after %s (asked 3s); retry gaps %s, %s", calls[0].Sub(start).Round(100*time.Millisecond),
		calls[1].Sub(calls[0]).Round(100*time.Millisecond), calls[2].Sub(calls[1]).Round(100*time.Millisecond))
	if rec.count("cancel") != 0 {
		t.Fatal("cancelled job ran")
	}
}

func TestRiverRollbackDropsJobWithTodoWrite(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)
	rec := newRecorder()
	client := newRiver(t, db, &reminderWorker{rec: rec})
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.InsertTx(ctx, tx, reminderArgs{TodoID: "ghost"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	if rec.count("ghost") != 0 {
		t.Fatal("job from rolled-back transaction ran")
	}
	t.Log("job insert shares the todo write's SQLite transaction: no outbox needed for job enqueue")
}
