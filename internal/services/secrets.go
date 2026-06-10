package services

import (
	"encoding/base64"
	"fmt"
	"strings"

	"tgmanager/internal/platform"
)

// Secrets at rest are stored with a scheme prefix:
//
//	dpapi:<base64>  — protected with Windows DPAPI (current user scope)
//	plain:<base64>  — fallback when no OS protection is available
//
// The UI never receives stored secrets back; it only gets presence flags.

func encryptSecret(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if platform.SecretProtectionAvailable() {
		enc, err := platform.ProtectSecret([]byte(value))
		if err != nil {
			return "", fmt.Errorf("failed to protect secret: %w", err)
		}
		return "dpapi:" + base64.StdEncoding.EncodeToString(enc), nil
	}
	return "plain:" + base64.StdEncoding.EncodeToString([]byte(value)), nil
}

func decryptSecret(stored string) (string, error) {
	if stored == "" {
		return "", nil
	}
	switch {
	case strings.HasPrefix(stored, "dpapi:"):
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, "dpapi:"))
		if err != nil {
			return "", fmt.Errorf("corrupted stored secret: %w", err)
		}
		dec, err := platform.UnprotectSecret(raw)
		if err != nil {
			return "", fmt.Errorf("failed to unprotect secret (different Windows user?): %w", err)
		}
		return string(dec), nil
	case strings.HasPrefix(stored, "plain:"):
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, "plain:"))
		if err != nil {
			return "", fmt.Errorf("corrupted stored secret: %w", err)
		}
		return string(raw), nil
	default:
		// Legacy/unknown — treat as literal value.
		return stored, nil
	}
}
