package middleware

import (
	"strings"

	"github.com/finspark/ingestion-api/internal/cache"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

const (
	localsTenantExternalID = "tenant_external_id"
)

func TenantFromContext(c *fiber.Ctx) string {
	v := c.Locals(localsTenantExternalID)
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// APIKeyConsent validates the API key against Redis and requires tenant_consent == true.
func APIKeyConsent(rdb *redis.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := strings.TrimSpace(c.Get("X-API-Key"))
		if raw == "" {
			auth := c.Get("Authorization")
			if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
				raw = strings.TrimSpace(auth[7:])
			}
		}
		auth, err := cache.GetAuth(c.UserContext(), rdb, raw)
		if err == redis.Nil || auth == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid or missing API key"})
		}
		if err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "authorization cache unavailable"})
		}
		if !auth.Consent {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "telemetry consent not granted for this tenant"})
		}
		c.Locals(localsTenantExternalID, auth.TenantExternalID)
		return c.Next()
	}
}
