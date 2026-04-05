package pii

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

var (
	emailLike = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)
	phoneLike = regexp.MustCompile(`(?i)\+?\d[\d\s\-().]{7,}\d`)
)

// Sensitive key substrings (lowercase). Metadata keys matching these are redacted.
var sensitiveKeyFragments = []string{
	"email", "mail",
	"phone", "mobile", "tel",
	"ssn", "social",
	"name", "firstname", "last_name", "lastname", "full_name",
	"address", "street", "zip", "postal",
	"passport", "license", "drivers",
	"credit", "card", "pan",
	"birth", "dob",
	"ip_address", "ipv4", "ipv6",
	"national", "iban", "account_number",
}

// MaskMetadata scrubs PII-like keys and obvious PII patterns in string values.
func MaskMetadata(meta map[string]any) {
	if meta == nil {
		return
	}
	for k, v := range meta {
		lk := strings.ToLower(strings.TrimSpace(k))
		if keyLooksSensitive(lk) {
			meta[k] = "[REDACTED]"
			continue
		}
		switch t := v.(type) {
		case string:
			meta[k] = maskStringValue(t)
		default:
			// numbers/bools left as-is unless key was sensitive
		}
	}
}

func keyLooksSensitive(lowerKey string) bool {
	for _, frag := range sensitiveKeyFragments {
		if strings.Contains(lowerKey, frag) {
			return true
		}
	}
	return false
}

func maskStringValue(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	if emailLike.MatchString(s) {
		return hashPreview(s)
	}
	if phoneLike.MatchString(s) && len(s) >= 10 {
		return hashPreview(s)
	}
	return s
}

func hashPreview(s string) string {
	h := sha256.Sum256([]byte(s))
	return "sha256:" + hex.EncodeToString(h[:8])
}
