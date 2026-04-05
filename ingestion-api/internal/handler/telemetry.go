package handler

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/finspark/ingestion-api/internal/kafka"
	"github.com/finspark/ingestion-api/internal/middleware"
	"github.com/finspark/ingestion-api/internal/models"
	"github.com/finspark/ingestion-api/internal/pii"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Telemetry struct {
	prod *kafka.Producer
}

func NewTelemetry(prod *kafka.Producer) *Telemetry {
	return &Telemetry{prod: prod}
}

type ingestBody struct {
	TenantID       string         `json:"tenant_id"`
	UserHash       string         `json:"user_hash"`
	FeatureID      string         `json:"feature_id"`
	Timestamp      string         `json:"timestamp"`
	EventType      string         `json:"event_type"`
	SessionID      string         `json:"session_id"`
	JourneyID      string         `json:"journey_id"`
	Channel        string         `json:"channel"`
	DeploymentMode string         `json:"deployment_mode"`
	Metadata       map[string]any `json:"metadata"`
}

func (h *Telemetry) PostEvent(c *fiber.Ctx) error {
	tenant := middleware.TenantFromContext(c)
	if tenant == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "tenant context missing"})
	}

	var body ingestBody
	if err := json.Unmarshal(c.Body(), &body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}

	if strings.TrimSpace(body.TenantID) == "" || body.TenantID != tenant {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "tenant_id must match authenticated tenant"})
	}
	if len(strings.TrimSpace(body.UserHash)) < 8 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_hash must be at least 8 characters"})
	}
	if strings.TrimSpace(body.FeatureID) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "feature_id is required"})
	}
	if strings.TrimSpace(body.Timestamp) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "timestamp is required"})
	}

	ts, err := parseTimestamp(body.Timestamp)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "timestamp must be RFC3339 / ISO8601"})
	}

	ev := &models.TelemetryEvent{
		TenantID:       body.TenantID,
		UserHash:       body.UserHash,
		FeatureID:      body.FeatureID,
		Timestamp:      ts,
		TimestampRaw:   body.Timestamp,
		EventType:      body.EventType,
		SessionID:      body.SessionID,
		JourneyID:      body.JourneyID,
		Channel:        body.Channel,
		DeploymentMode: body.DeploymentMode,
		Metadata:       body.Metadata,
		IngestionTraceID: uuid.NewString(),
	}
	ev.NormalizeDefaults()
	pii.MaskMetadata(ev.Metadata)

	payload, err := ev.MarshalForKafka()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "serialization failed"})
	}

	if err := h.prod.Publish(c.UserContext(), ev.TenantID, payload); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "event pipeline unavailable"})
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"status":             "accepted",
		"ingestion_trace_id": ev.IngestionTraceID,
	})
}

func parseTimestamp(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}
