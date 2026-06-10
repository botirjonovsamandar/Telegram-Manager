//go:build windows

package platform

import (
	"fmt"
	"os/exec"
	"path/filepath"
)

// StartProcess launches an executable with arguments. exec.Command on
// Windows quotes each argument with EscapeArg, so paths with spaces are safe
// without manual quoting.
func StartProcess(exePath string, args ...string) (*LaunchedProcess, error) {
	cmd := exec.Command(exePath, args...)
	cmd.Dir = filepath.Dir(exePath)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start %s: %w", exePath, err)
	}
	return &LaunchedProcess{
		PID:  cmd.Process.Pid,
		Wait: cmd.Wait,
		Kill: cmd.Process.Kill,
	}, nil
}

// OpenFolder opens a directory in Windows Explorer.
func OpenFolder(path string) error {
	// explorer.exe returns a nonzero exit code even on success, so Start
	// without Wait and ignore the eventual exit status.
	cmd := exec.Command("explorer.exe", path)
	return cmd.Start()
}

// OpenURL opens a URL (e.g. a tg:// deep link) via the shell so the default
// handler — Telegram Desktop — picks it up.
func OpenURL(url string) error {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	return cmd.Start()
}

// ProcessAlive reports whether a previously launched PID is still running.
func ProcessAlive(pid int) bool {
	// On Windows os.FindProcess always succeeds; query via tasklist-free
	// approach: OpenProcess through exec is heavy, so use the kernel call.
	return processAlive(pid)
}
