package pii

import (
	"testing"
)

func TestMaskMetadata_keys(t *testing.T) {
	m := map[string]any{
		"safe_dim":     "ok",
		"user_email":   "a@b.com",
		"contactPhone": "+1 555 0100",
	}
	MaskMetadata(m)
	if m["safe_dim"] != "ok" {
		t.Fatalf("safe_dim: %v", m["safe_dim"])
	}
	if m["user_email"] != "[REDACTED]" {
		t.Fatalf("user_email got %v", m["user_email"])
	}
	if m["contactPhone"] != "[REDACTED]" {
		t.Fatalf("contactPhone got %v", m["contactPhone"])
	}
}

func TestMaskMetadata_stringPatterns(t *testing.T) {
	m := map[string]any{"note": "reach me at test.user@example.com please"}
	MaskMetadata(m)
	if s, ok := m["note"].(string); !ok || s == "reach me at test.user@example.com please" {
		t.Fatalf("expected hashed email in note, got %v", m["note"])
	}
}
