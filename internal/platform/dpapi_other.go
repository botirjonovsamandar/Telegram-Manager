//go:build !windows

package platform

// On non-Windows platforms there is no DPAPI; secrets fall back to plain
// (base64-marked) storage and the UI shows an "unencrypted" warning.

func ProtectSecret(data []byte) ([]byte, error)   { return data, nil }
func UnprotectSecret(data []byte) ([]byte, error) { return data, nil }
func SecretProtectionAvailable() bool             { return false }
