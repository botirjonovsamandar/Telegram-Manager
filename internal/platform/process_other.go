//go:build !windows

package platform

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

// Non-Windows implementations exist so the codebase stays portable for the
// planned Linux/macOS support; the MVP targets Windows.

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

func OpenFolder(path string) error {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	return exec.Command(opener, path).Start()
}

func OpenURL(url string) error {
	return OpenFolder(url)
}

func ProcessAlive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}
