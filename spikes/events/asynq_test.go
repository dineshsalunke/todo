package events

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/hibiken/asynq"
)

const (
	valkeyAddr           = "127.0.0.1:26379"
	delayedCheckInterval = 500 * time.Millisecond
)

func uniqueQueue(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

type recorder struct {
	mu    sync.Mutex
	calls map[string][]time.Time
}

func newRecorder() *recorder {
	return &recorder{calls: map[string][]time.Time{}}
}

func (r *recorder) add(key string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls[key] = append(r.calls[key], time.Now())
	return len(r.calls[key])
}

func (r *recorder) count(key string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.calls[key])
}

func startServer(t *testing.T, queue string, config asynq.Config, mux *asynq.ServeMux) {
	t.Helper()
	config.Queues = map[string]int{queue: 1}
	config.TaskCheckInterval = 500 * time.Millisecond
	config.DelayedTaskCheckInterval = delayedCheckInterval
	server := asynq.NewServer(asynq.RedisClientOpt{Addr: valkeyAddr}, config)
	if err := server.Start(mux); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Shutdown)
}

func newClient(t *testing.T) *asynq.Client {
	t.Helper()
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: valkeyAddr})
	t.Cleanup(func() { client.Close() })
	return client
}

func newInspector(t *testing.T) *asynq.Inspector {
	t.Helper()
	inspector := asynq.NewInspector(asynq.RedisClientOpt{Addr: valkeyAddr})
	t.Cleanup(func() { inspector.Close() })
	return inspector
}

func waitFor(t *testing.T, timeout time.Duration, condition func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

func TestAsynqDelayedJobFiresOnTime(t *testing.T) {
	queue := uniqueQueue("delayed")
	rec := newRecorder()
	mux := asynq.NewServeMux()
	mux.HandleFunc("reminder", func(ctx context.Context, task *asynq.Task) error {
		rec.add("reminder")
		return nil
	})
	startServer(t, queue, asynq.Config{}, mux)
	start := time.Now()
	_, err := newClient(t).Enqueue(asynq.NewTask("reminder", nil), asynq.Queue(queue), asynq.ProcessIn(3*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if !waitFor(t, 8*time.Second, func() bool { return rec.count("reminder") == 1 }) {
		t.Fatal("reminder never fired")
	}
	elapsed := rec.calls["reminder"][0].Sub(start)
	t.Logf("fired after %s (asked for 3s)", elapsed)
	if elapsed < 3*time.Second {
		t.Fatalf("fired early: %s", elapsed)
	}
}

func TestAsynqCancelAndReschedule(t *testing.T) {
	queue := uniqueQueue("resched")
	rec := newRecorder()
	mux := asynq.NewServeMux()
	mux.HandleFunc("reminder", func(ctx context.Context, task *asynq.Task) error {
		rec.add(string(task.Payload()))
		return nil
	})
	startServer(t, queue, asynq.Config{}, mux)
	client, inspector := newClient(t), newInspector(t)
	opts := func(delay time.Duration) []asynq.Option {
		return []asynq.Option{asynq.Queue(queue), asynq.TaskID("todo-1"), asynq.ProcessIn(delay)}
	}
	if _, err := client.Enqueue(asynq.NewTask("reminder", []byte("v1")), opts(2*time.Second)...); err != nil {
		t.Fatal(err)
	}
	_, err := client.Enqueue(asynq.NewTask("reminder", []byte("v2")), opts(2*time.Second)...)
	if !errors.Is(err, asynq.ErrTaskIDConflict) {
		t.Fatalf("expected ErrTaskIDConflict on duplicate id, got %v", err)
	}
	if err := inspector.DeleteTask(queue, "todo-1"); err != nil {
		t.Fatalf("delete (reschedule step 1): %v", err)
	}
	if _, err := client.Enqueue(asynq.NewTask("reminder", []byte("v2")), opts(4*time.Second)...); err != nil {
		t.Fatalf("re-enqueue (reschedule step 2): %v", err)
	}
	time.Sleep(3 * time.Second)
	if rec.count("v1") != 0 {
		t.Fatal("cancelled job v1 still fired")
	}
	if !waitFor(t, 6*time.Second, func() bool { return rec.count("v2") == 1 }) {
		t.Fatal("rescheduled job v2 never fired")
	}
	if err := inspector.DeleteTask(queue, "todo-1"); !errors.Is(err, asynq.ErrTaskNotFound) {
		t.Logf("delete after completion: %v", err)
	}
}

func TestAsynqRetriesWithBackoff(t *testing.T) {
	queue := uniqueQueue("retry")
	rec := newRecorder()
	mux := asynq.NewServeMux()
	mux.HandleFunc("webhook", func(ctx context.Context, task *asynq.Task) error {
		if rec.add("webhook") < 3 {
			return errors.New("receiver returned 503")
		}
		return nil
	})
	config := asynq.Config{RetryDelayFunc: func(n int, err error, task *asynq.Task) time.Duration {
		return time.Duration(n) * time.Second
	}}
	startServer(t, queue, config, mux)
	_, err := newClient(t).Enqueue(asynq.NewTask("webhook", nil), asynq.Queue(queue), asynq.MaxRetry(5))
	if err != nil {
		t.Fatal(err)
	}
	if !waitFor(t, 12*time.Second, func() bool { return rec.count("webhook") == 3 }) {
		t.Fatalf("expected 3 attempts, got %d", rec.count("webhook"))
	}
	calls := rec.calls["webhook"]
	t.Logf("attempt gaps: %s, %s", calls[1].Sub(calls[0]).Round(100*time.Millisecond), calls[2].Sub(calls[1]).Round(100*time.Millisecond))
}

func TestAsynqDeadAfterMaxRetryIsInspectable(t *testing.T) {
	queue := uniqueQueue("dead")
	mux := asynq.NewServeMux()
	mux.HandleFunc("webhook", func(ctx context.Context, task *asynq.Task) error {
		return errors.New("always fails")
	})
	config := asynq.Config{RetryDelayFunc: func(int, error, *asynq.Task) time.Duration { return 200 * time.Millisecond }}
	startServer(t, queue, config, mux)
	inspector := newInspector(t)
	_, err := newClient(t).Enqueue(asynq.NewTask("webhook", nil), asynq.Queue(queue), asynq.MaxRetry(2))
	if err != nil {
		t.Fatal(err)
	}
	archived := func() bool {
		info, err := inspector.GetQueueInfo(queue)
		return err == nil && info.Archived == 1
	}
	if !waitFor(t, 30*time.Second, archived) {
		t.Fatal("task never reached the archive (dead set)")
	}
	t.Log("exhausted job is in the archived set, visible via Inspector")
}

func TestAsynqRequeuesJobOnWorkerShutdown(t *testing.T) {
	queue := uniqueQueue("crash")
	rec := newRecorder()
	block := make(chan struct{})
	first := asynq.NewServeMux()
	first.HandleFunc("thumb", func(ctx context.Context, task *asynq.Task) error {
		rec.add("thumb")
		<-block
		return nil
	})
	server := asynq.NewServer(asynq.RedisClientOpt{Addr: valkeyAddr}, asynq.Config{
		Queues: map[string]int{queue: 1}, ShutdownTimeout: time.Millisecond, TaskCheckInterval: 500 * time.Millisecond, DelayedTaskCheckInterval: delayedCheckInterval,
	})
	if err := server.Start(first); err != nil {
		t.Fatal(err)
	}
	_, err := newClient(t).Enqueue(asynq.NewTask("thumb", nil), asynq.Queue(queue), asynq.Timeout(2*time.Second), asynq.MaxRetry(3))
	if err != nil {
		t.Fatal(err)
	}
	if !waitFor(t, 3*time.Second, func() bool { return rec.count("thumb") == 1 }) {
		t.Fatal("job never started")
	}
	server.Shutdown()
	close(block)
	second := asynq.NewServeMux()
	second.HandleFunc("thumb", func(ctx context.Context, task *asynq.Task) error {
		rec.add("thumb")
		return nil
	})
	startServer(t, queue, asynq.Config{}, second)
	if !waitFor(t, 30*time.Second, func() bool { return rec.count("thumb") >= 2 }) {
		t.Fatal("unfinished job was not redelivered")
	}
	t.Logf("requeued by graceful shutdown, then rerun, total runs %d (at-least-once)", rec.count("thumb"))
}
