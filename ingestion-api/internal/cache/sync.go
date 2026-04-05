package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// SyncAPIKeysFromPostgres loads active API key hashes and tenant consent into Redis.
func SyncAPIKeysFromPostgres(ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client) error {
	rows, err := pool.Query(ctx, `
		SELECT k.key_hash, t.external_id, t.tenant_consent
		FROM tenant_api_keys k
		INNER JOIN tenants t ON t.id = k.tenant_id
		WHERE k.is_active = TRUE
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var n int
	for rows.Next() {
		var keyHash, externalID string
		var consent bool
		if err := rows.Scan(&keyHash, &externalID, &consent); err != nil {
			return err
		}
		auth := TenantAuth{TenantExternalID: externalID, Consent: consent}
		b, err := json.Marshal(auth)
		if err != nil {
			return err
		}
		rkey := APIKeyRedisKey(keyHash)
		if err := rdb.Set(ctx, rkey, b, 0).Err(); err != nil {
			return fmt.Errorf("redis set %s: %w", rkey, err)
		}
		n++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	log.Printf("redis sync: cached %d API key(s) from postgres", n)
	return nil
}
