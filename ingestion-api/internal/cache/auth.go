package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// TenantAuth is cached per API key hash for sub-ms lookups.
type TenantAuth struct {
	TenantExternalID string `json:"tenant_id"`
	Consent          bool   `json:"consent"`
}

func APIKeyRedisKey(hashHex string) string {
	return fmt.Sprintf("finspark:apikey:%s", hashHex)
}

func HashAPIKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func GetAuth(ctx context.Context, rdb *redis.Client, rawAPIKey string) (*TenantAuth, error) {
	if rawAPIKey == "" {
		return nil, redis.Nil
	}
	key := APIKeyRedisKey(HashAPIKey(rawAPIKey))
	s, err := rdb.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	var out TenantAuth
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, err
	}
	return &out, nil
}
