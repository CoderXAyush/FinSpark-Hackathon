package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPAddr string

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	PostgresDSN       string
	SyncRedisOnStart  bool

	KafkaBrokers []string
	KafkaTopic   string

	// IngestHTTPTimeoutSec bounds request body read + handler work excluding Kafka await (Async).
	IngestHTTPTimeoutSec int
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func Load() Config {
	redisDB, _ := strconv.Atoi(getenv("REDIS_DB", "0"))
	timeout, _ := strconv.Atoi(getenv("INGEST_HTTP_TIMEOUT_SEC", "5"))
	syncRedis := strings.EqualFold(getenv("SYNC_REDIS_ON_START", "true"), "true")

	brokers := strings.Split(getenv("KAFKA_BROKERS", "localhost:9092"), ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}

	return Config{
		HTTPAddr:             getenv("HTTP_ADDR", ":8080"),
		RedisAddr:            getenv("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:        getenv("REDIS_PASSWORD", ""),
		RedisDB:              redisDB,
		PostgresDSN:          getenv("POSTGRES_DSN", ""),
		SyncRedisOnStart:     syncRedis,
		KafkaBrokers:         brokers,
		KafkaTopic:           getenv("KAFKA_TOPIC", "events"),
		IngestHTTPTimeoutSec: timeout,
	}
}
