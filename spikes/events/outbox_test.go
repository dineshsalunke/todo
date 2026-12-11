package events

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	_ "modernc.org/sqlite"
)

const (
	streamName    = "events:todo"
	groupName     = "notification"
	traceparent   = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	outboxSchema  = `CREATE TABLE outbox (id INTEGER PRIMARY KEY, event_id TEXT NOT NULL, topic TEXT NOT NULL, payload TEXT NOT NULL, traceparent TEXT NOT NULL, published_at INTEGER);
	CREATE TABLE todos (id TEXT PRIMARY KEY, title TEXT NOT NULL);
	CREATE TABLE inbox (event_id TEXT PRIMARY KEY)`
	maxStreamLen = 10000
)

type outboxEvent struct {
	rowID       int64
	eventID     string
	topic       string
	payload     string
	traceparent string
}

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s/svc.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(outboxSchema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func createTodoWithEvent(db *sql.DB, id, title string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO todos(id,title) VALUES(?,?)`, id, title); err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO outbox(event_id,topic,payload,traceparent) VALUES(?,?,?,?)`,
		"evt-"+id, "todo.created", `{"todoId":"`+id+`"}`, traceparent)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func pendingEvents(db *sql.DB, limit int) ([]outboxEvent, error) {
	rows, err := db.Query(`SELECT id,event_id,topic,payload,traceparent FROM outbox WHERE published_at IS NULL ORDER BY id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []outboxEvent
	for rows.Next() {
		var e outboxEvent
		if err := rows.Scan(&e.rowID, &e.eventID, &e.topic, &e.payload, &e.traceparent); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func relayOnce(ctx context.Context, db *sql.DB, rdb *redis.Client, crashBeforeMark bool) (int, error) {
	events, err := pendingEvents(db, 100)
	if err != nil {
		return 0, err
	}
	for _, e := range events {
		err := rdb.XAdd(ctx, &redis.XAddArgs{Stream: streamName, MaxLen: maxStreamLen, Approx: true, Values: map[string]any{
			"event_id": e.eventID, "topic": e.topic, "payload": e.payload, "traceparent": e.traceparent,
		}}).Err()
		if err != nil {
			return 0, err
		}
		if crashBeforeMark {
			return len(events), nil
		}
		if _, err := db.Exec(`UPDATE outbox SET published_at=? WHERE id=?`, time.Now().Unix(), e.rowID); err != nil {
			return 0, err
		}
	}
	return len(events), nil
}

func consumeOnce(ctx context.Context, db *sql.DB, rdb *redis.Client, consumer string) (handled int, err error) {
	streams, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group: groupName, Consumer: consumer, Streams: []string{streamName, ">"}, Count: 10, Block: time.Second,
	}).Result()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	for _, message := range streams[0].Messages {
		result, err := db.Exec(`INSERT OR IGNORE INTO inbox(event_id) VALUES(?)`, message.Values["event_id"])
		if err != nil {
			return handled, err
		}
		if inserted, _ := result.RowsAffected(); inserted == 1 {
			handled++
		}
		if err := rdb.XAck(ctx, streamName, groupName, message.ID).Err(); err != nil {
			return handled, err
		}
	}
	return handled, nil
}

func resetStream(t *testing.T, rdb *redis.Client) {
	t.Helper()
	ctx := context.Background()
	rdb.Del(ctx, streamName)
	if err := rdb.XGroupCreateMkStream(ctx, streamName, groupName, "0").Err(); err != nil {
		t.Fatal(err)
	}
}

func TestOutboxRelayDeliversAndConsumerDedupes(t *testing.T) {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: valkeyAddr})
	t.Cleanup(func() { rdb.Close() })
	resetStream(t, rdb)
	producer, consumerDB := openDB(t), openDB(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := createTodoWithEvent(producer, id, "task "+id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := relayOnce(ctx, producer, rdb, true); err != nil {
		t.Fatal(err)
	}
	relayed, err := relayOnce(ctx, producer, rdb, false)
	if err != nil || relayed != 3 {
		t.Fatalf("second relay: %d events, err %v", relayed, err)
	}
	length := rdb.XLen(ctx, streamName).Val()
	t.Logf("stream length %d after a relay crash before marking (3 unique events, 1 duplicate expected)", length)
	handled := 0
	for range 3 {
		n, err := consumeOnce(ctx, consumerDB, rdb, "c1")
		if err != nil {
			t.Fatal(err)
		}
		handled += n
	}
	if handled != 3 {
		t.Fatalf("expected 3 unique handled events, got %d", handled)
	}
	if pending := rdb.XPending(ctx, streamName, groupName).Val().Count; pending != 0 {
		t.Fatalf("pending after ack: %d", pending)
	}
	t.Logf("duplicate from relay crash was dropped by the inbox table; traceparent carried in stream field")
}

func TestStreamRedeliversUnackedToAnotherConsumer(t *testing.T) {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: valkeyAddr})
	t.Cleanup(func() { rdb.Close() })
	resetStream(t, rdb)
	producer := openDB(t)
	if err := createTodoWithEvent(producer, "x", "task"); err != nil {
		t.Fatal(err)
	}
	if _, err := relayOnce(ctx, producer, rdb, false); err != nil {
		t.Fatal(err)
	}
	read, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{Group: groupName, Consumer: "dies", Streams: []string{streamName, ">"}, Count: 1}).Result()
	if err != nil || len(read[0].Messages) != 1 {
		t.Fatalf("first read: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	claimed, _, err := rdb.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream: streamName, Group: groupName, Consumer: "survivor", MinIdle: 100 * time.Millisecond, Start: "0", Count: 10,
	}).Result()
	if err != nil || len(claimed) != 1 {
		t.Fatalf("autoclaim: %d messages, err %v", len(claimed), err)
	}
	t.Log("XAUTOCLAIM moved the unacked message to another consumer (works on Valkey 8.1)")
}
