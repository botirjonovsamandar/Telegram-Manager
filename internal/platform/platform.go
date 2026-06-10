// Package platform isolates OS-specific behaviour (process launch details,
// shell integration, secret protection) so that Linux/macOS support can be
// added later by providing alternative implementations.
package platform

// LaunchedProcess describes a started Telegram Desktop instance.
type LaunchedProcess struct {
	PID int
	// Wait blocks until the process exits. It must be called from a
	// goroutine; it releases process resources.
	Wait func() error
	// Kill terminates the process (used only on explicit user request).
	Kill func() error
}
