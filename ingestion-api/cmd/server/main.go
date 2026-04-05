package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/finspark/ingestion-api/internal/cache"
	"github.com/finspark/ingestion-api/internal/config"
	"github.com/finspark/ingestion-api/internal/handler"
	kafkaprod "github.com/finspark/ingestion-api/internal/kafka"
	"github.com/finspark/ingestion-api/internal/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	defer func() { _ = rdb.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis: %v", err)
	}

	if cfg.PostgresDSN != "" && cfg.SyncRedisOnStart {
		pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
		if err != nil {
			log.Fatalf("postgres: %v", err)
		}
		if err := cache.SyncAPIKeysFromPostgres(ctx, pool, rdb); err != nil {
			pool.Close()
			log.Fatalf("redis sync: %v", err)
		}
		pool.Close()
	}

	prod := kafkaprod.NewProducer(cfg.KafkaBrokers, cfg.KafkaTopic)
	defer func() { _ = prod.Close() }()

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ReadTimeout:           time.Duration(cfg.IngestHTTPTimeoutSec) * time.Second,
		WriteTimeout:          time.Duration(cfg.IngestHTTPTimeoutSec) * time.Second,
	})

	app.Use(recover.New())

	app.Get("/healthz", func(c *fiber.Ctx) error {
		if err := rdb.Ping(c.UserContext()).Err(); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "degraded", "redis": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})

	tel := handler.NewTelemetry(prod)
	v1 := app.Group("/v1", middleware.APIKeyConsent(rdb))
	v1.Post("/events", tel.PostEvent)

	go func() {
		log.Printf("ingestion listening on %s", cfg.HTTPAddr)
		if err := app.Listen(cfg.HTTPAddr); err != nil {
			log.Fatalf("listen: %v", err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	_ = app.ShutdownWithContext(shutdownCtx)
}
