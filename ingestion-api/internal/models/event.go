package models

import (
	"encoding/json"
	"time"
)

// TelemetryEvent matches docs/schemas/telemetry-event.schema.json (PII scrubbed before Kafka).
type TelemetryEvent struct {
	TenantID         string         `json:"tenant_id"`
	UserHash         string         `json:"user_hash"`
	FeatureID        string         `json:"feature_id"`
	Timestamp        time.Time      `json:"-"`
	TimestampRaw     string         `json:"timestamp"`
	EventType        string         `json:"event_type,omitempty"`
	SessionID        string         `json:"session_id,omitempty"`
	JourneyID        string         `json:"journey_id,omitempty"`
	Channel          string         `json:"channel,omitempty"`
	DeploymentMode   string         `json:"deployment_mode,omitempty"`
	Metadata         map[string]any `json:"metadata,omitempty"`
	IngestionTraceID string         `json:"ingestion_trace_id,omitempty"`
}

func (e *TelemetryEvent) NormalizeDefaults() {
	if e.EventType == "" {
		e.EventType = "feature_invocation"
	}
	if e.Channel == "" {
		e.Channel = "unknown"
	}
	if e.DeploymentMode == "" {
		e.DeploymentMode = "cloud"
	}
	if e.Metadata == nil {
		e.Metadata = map[string]any{}
	}
}

// MarshalForKafka serializes the event for the pipeline (timestamp as RFC3339).
func (e *TelemetryEvent) MarshalForKafka() ([]byte, error) {
	type out struct {
		TenantID         string         `json:"tenant_id"`
		UserHash         string         `json:"user_hash"`
		FeatureID        string         `json:"feature_id"`
		Timestamp        string         `json:"timestamp"`
		EventType        string         `json:"event_type,omitempty"`
		SessionID        string         `json:"session_id,omitempty"`
		JourneyID        string         `json:"journey_id,omitempty"`
		Channel          string         `json:"channel,omitempty"`
		DeploymentMode   string         `json:"deployment_mode,omitempty"`
		Metadata         map[string]any `json:"metadata,omitempty"`
		IngestionTraceID string         `json:"ingestion_trace_id,omitempty"`
	}
	ts := e.Timestamp.UTC().Format(time.RFC3339Nano)
	return json.Marshal(out{
		TenantID:         e.TenantID,
		UserHash:         e.UserHash,
		FeatureID:        e.FeatureID,
		Timestamp:        ts,
		EventType:        e.EventType,
		SessionID:        e.SessionID,
		JourneyID:        e.JourneyID,
		Channel:          e.Channel,
		DeploymentMode:   e.DeploymentMode,
		Metadata:         e.Metadata,
		IngestionTraceID: e.IngestionTraceID,
	})
}
