package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/segmentio/kafka-go"
)

type eventMsg struct {
	TenantID         string         `json:"tenant_id"`
	UserHash         string         `json:"user_hash"`
	FeatureID        string         `json:"feature_id"`
	Timestamp        string         `json:"timestamp"`
	EventType        string         `json:"event_type"`
	SessionID        string         `json:"session_id"`
	JourneyID        string         `json:"journey_id"`
	Channel          string         `json:"channel"`
	DeploymentMode   string         `json:"deployment_mode"`
	Metadata         map[string]any `json:"metadata"`
	IngestionTraceID string         `json:"ingestion_trace_id"`
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func atoiDef(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func main() {
	brokers := strings.Split(getenv("KAFKA_BROKERS", "localhost:9092"), ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}
	topic := getenv("KAFKA_TOPIC", "events")
	group := getenv("KAFKA_GROUP_ID", "finspark-clickhouse-writer")
	chAddr := getenv("CLICKHOUSE_ADDR", "127.0.0.1:9000")
	chUser := getenv("CLICKHOUSE_USER", "default")
	chPass := getenv("CLICKHOUSE_PASSWORD", "")
	chDB := getenv("CLICKHOUSE_DATABASE", "finspark")
	batchMax := atoiDef(getenv("BATCH_MAX_MESSAGES", "500"), 500)
	batchWait := time.Duration(atoiDef(getenv("BATCH_FLUSH_MS", "1000"), 1000)) * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{chAddr},
		Auth: clickhouse.Auth{Database: chDB, Username: chUser, Password: chPass},
	})
	if err != nil {
		log.Fatalf("clickhouse: %v", err)
	}
	defer conn.Close()
	if err := conn.Ping(ctx); err != nil {
		log.Fatalf("clickhouse ping: %v", err)
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  group,
		MinBytes: 1e3,
		MaxBytes: 10e6,
	})
	defer func() { _ = r.Close() }()

	log.Printf("consumer started topic=%s group=%s clickhouse=%s batch=%d wait=%s", topic, group, chAddr, batchMax, batchWait)

	var mu sync.Mutex
	buf := make([]kafka.Message, 0, batchMax)
	flush := func() {
		mu.Lock()
		msgs := buf
		buf = make([]kafka.Message, 0, batchMax)
		mu.Unlock()
		if len(msgs) == 0 {
			return
		}
		if err := insertBatch(ctx, conn, msgs); err != nil {
			log.Printf("insert batch failed (n=%d): %v", len(msgs), err)
			return
		}
		if err := r.CommitMessages(context.Background(), msgs...); err != nil {
			log.Printf("commit: %v", err)
		}
	}

	ticker := time.NewTicker(batchWait)
	defer ticker.Stop()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	msgCh := make(chan kafka.Message, batchMax)
	readCtx, readCancel := context.WithCancel(ctx)
	defer readCancel()
	go func() {
		for {
			m, err := r.FetchMessage(readCtx)
			if err != nil {
				return
			}
			msgCh <- m
		}
	}()

	for {
		select {
		case <-sig:
			readCancel()
			flush()
			return
		case <-ctx.Done():
			readCancel()
			flush()
			return
		case <-ticker.C:
			flush()
		case m := <-msgCh:
			mu.Lock()
			buf = append(buf, m)
			n := len(buf)
			mu.Unlock()
			if n >= batchMax {
				flush()
			}
		}
	}
}

func insertBatch(ctx context.Context, conn driver.Conn, msgs []kafka.Message) error {
	rows := make([]eventMsg, 0, len(msgs))
	for _, m := range msgs {
		var e eventMsg
		if err := json.Unmarshal(m.Value, &e); err != nil {
			log.Printf("skip bad json: %v", err)
			continue
		}
		if e.TenantID == "" || e.FeatureID == "" || e.UserHash == "" {
			continue
		}
		rows = append(rows, e)
	}
	if len(rows) == 0 {
		return nil
	}

	batch, err := conn.PrepareBatch(ctx, `
		INSERT INTO finspark.telemetry_events
		(tenant_id, user_hash, feature_id, event_ts, event_type, session_id, journey_id, channel, deployment_mode, metadata)
	`)
	if err != nil {
		return err
	}

	for _, e := range rows {
		ts, err := parseTime(e.Timestamp)
		if err != nil {
			ts = time.Now().UTC()
		}
		et := e.EventType
		if et == "" {
			et = "feature_invocation"
		}
		ch := e.Channel
		if ch == "" {
			ch = "unknown"
		}
		dm := e.DeploymentMode
		if dm == "" {
			dm = "cloud"
		}
		meta := metadataToMap(e.Metadata)
		if err := batch.Append(
			e.TenantID,
			e.UserHash,
			e.FeatureID,
			ts,
			et,
			e.SessionID,
			e.JourneyID,
			ch,
			dm,
			meta,
		); err != nil {
			_ = batch.Abort()
			return err
		}
	}
	return batch.Send()
}

func parseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UTC(), nil
	}
	return time.Parse(time.RFC3339, s)
}

func metadataToMap(m map[string]any) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		switch t := v.(type) {
		case string:
			out[k] = t
		case float64:
			out[k] = strconv.FormatFloat(t, 'f', -1, 64)
		case bool:
			out[k] = strconv.FormatBool(t)
		case nil:
			out[k] = ""
		default:
			b, _ := json.Marshal(t)
			out[k] = string(b)
		}
	}
	return out
}
