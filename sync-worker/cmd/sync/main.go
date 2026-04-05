package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type rollupRow struct {
	TenantID     string `json:"tenant_id"`
	Day          string `json:"day"`
	FeatureID    string `json:"feature_id"`
	UniqueUsers  uint64 `json:"unique_users"`
	EventCount   uint64 `json:"event_count"`
}

type federationPayload struct {
	Source      string       `json:"source"`
	GeneratedAt time.Time    `json:"generated_at"`
	WindowHours int          `json:"window_hours"`
	Rows        []rollupRow  `json:"rows"`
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
	chAddr := getenv("CLICKHOUSE_ADDR", "127.0.0.1:9000")
	chUser := getenv("CLICKHOUSE_USER", "default")
	chPass := getenv("CLICKHOUSE_PASSWORD", "")
	chDB := getenv("CLICKHOUSE_DATABASE", "finspark")
	cloudURL := getenv("CLOUD_SYNC_URL", "http://localhost:3000/api/federation/sync")
	secret := getenv("FEDERATION_SECRET", "")
	interval := time.Duration(atoiDef(getenv("SYNC_INTERVAL_SEC", "60"), 60)) * time.Second
	windowH := atoiDef(getenv("SYNC_WINDOW_HOURS", "24"), 24)
	source := getenv("DEPLOYMENT_LABEL", "on_prem_edge")

	ctx := context.Background()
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

	client := &http.Client{Timeout: 30 * time.Second}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	run := func() {
		rows, err := queryRollups(ctx, conn, windowH)
		if err != nil {
			log.Printf("query: %v", err)
			return
		}
		body := federationPayload{
			Source:      source,
			GeneratedAt: time.Now().UTC(),
			WindowHours: windowH,
			Rows:        rows,
		}
		b, err := json.Marshal(body)
		if err != nil {
			log.Printf("marshal: %v", err)
			return
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, cloudURL, bytes.NewReader(b))
		if err != nil {
			log.Printf("request: %v", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		if secret != "" {
			req.Header.Set("X-Federation-Secret", secret)
		}
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("post cloud: %v", err)
			return
		}
		defer resp.Body.Close()
		slurp, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if resp.StatusCode >= 300 {
			log.Printf("cloud response %d: %s", resp.StatusCode, string(slurp))
			return
		}
		log.Printf("federation sync ok: %d rollup row(s)", len(rows))
	}

	run()
	for range ticker.C {
		run()
	}
}

func queryRollups(ctx context.Context, conn clickhouse.Conn, windowH int) ([]rollupRow, error) {
	q := `
SELECT
  tenant_id,
  toString(toDate(event_ts)) AS day,
  feature_id,
  toUInt64(uniqExact(user_hash)) AS unique_users,
  toUInt64(count()) AS event_count
FROM finspark.telemetry_events
WHERE event_ts >= now() - toIntervalHour(?)
GROUP BY tenant_id, day, feature_id
`
	rows, err := conn.Query(ctx, q, windowH)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []rollupRow
	for rows.Next() {
		var r rollupRow
		if err := rows.Scan(&r.TenantID, &r.Day, &r.FeatureID, &r.UniqueUsers, &r.EventCount); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
