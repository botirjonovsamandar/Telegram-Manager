// Package config resolves application directories and built-in defaults.
package config

import (
	"os"
	"path/filepath"
)

const AppName = "TgManager"
const AppVersion = "0.1.0"

// BaseDir returns the root folder for app data:
// %LOCALAPPDATA%\TgManager on Windows, ~/.config/TgManager elsewhere.
func BaseDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = home
	}
	return filepath.Join(base, AppName)
}

func DefaultDatabasePath() string { return filepath.Join(BaseDir(), "tgmanager.db") }
func DefaultProfilesRoot() string { return filepath.Join(BaseDir(), "profiles") }
func DefaultBackupsRoot() string  { return filepath.Join(BaseDir(), "backups") }

// DetectTelegramExe looks for Telegram.exe in the usual install locations.
// Returns "" if not found; the user can set the path in Settings.
func DetectTelegramExe() string {
	var candidates []string
	if appData := os.Getenv("APPDATA"); appData != "" {
		candidates = append(candidates, filepath.Join(appData, "Telegram Desktop", "Telegram.exe"))
	}
	if pf := os.Getenv("ProgramFiles"); pf != "" {
		candidates = append(candidates, filepath.Join(pf, "Telegram Desktop", "Telegram.exe"))
	}
	if pf86 := os.Getenv("ProgramFiles(x86)"); pf86 != "" {
		candidates = append(candidates, filepath.Join(pf86, "Telegram Desktop", "Telegram.exe"))
	}
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		candidates = append(candidates, filepath.Join(localAppData, "Programs", "Telegram Desktop", "Telegram.exe"))
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.Mode().IsRegular() {
			return c
		}
	}
	return ""
}
