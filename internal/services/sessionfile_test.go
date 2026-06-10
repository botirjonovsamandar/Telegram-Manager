package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tgmanager/internal/models"
)

func TestImportSessionFileUnsupportedFormat(t *testing.T) {
	env := newTestEnv(t)

	// A random binary file with .session extension: unknown contents.
	src := filepath.Join(t.TempDir(), "mine.session")
	if err := os.WriteFile(src, []byte{0xde, 0xad, 0xbe, 0xef, 0x01, 0x02}, 0o600); err != nil {
		t.Fatal(err)
	}

	info, err := env.SessionFile.ValidateKnownSessionFormat(src)
	if err != nil {
		t.Fatal(err)
	}
	if info.Launchable {
		t.Error("no session file is launchable via Telegram Desktop")
	}
	if info.Format != "unknown_session" {
		t.Errorf("format = %q, want unknown_session", info.Format)
	}

	p, err := env.SessionFile.ImportSessionFileMetadata(ImportSessionFileInput{
		SourcePath: src,
		Title:      "My session",
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.ProviderType != models.ProviderSessionFile {
		t.Errorf("provider = %s", p.ProviderType)
	}
	if p.Launchability != models.LaunchabilityNotSupported {
		t.Errorf("launchability = %s, want not_supported", p.Launchability)
	}
	// File must be copied into managed storage, source left in place.
	if _, err := os.Stat(p.SessionFilePath); err != nil {
		t.Error("managed copy missing")
	}
	if _, err := os.Stat(src); err != nil {
		t.Error("source file must not be moved or deleted")
	}

	// Launching it must be refused with a clear message.
	if _, err := env.Launch.LaunchProfile(p.ID, false); err == nil ||
		!strings.Contains(err.Error(), "session-file") {
		t.Errorf("launching a session artifact must be refused, got %v", err)
	}
}

func TestValidateKnownSessionFormatSQLite(t *testing.T) {
	env := newTestEnv(t)

	// SQLite header → telethon/pyrogram style. Only the header is read.
	src := filepath.Join(t.TempDir(), "acc1.session")
	content := append([]byte("SQLite format 3\x00"), make([]byte, 64)...)
	if err := os.WriteFile(src, content, 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := env.SessionFile.ValidateKnownSessionFormat(src)
	if err != nil {
		t.Fatal(err)
	}
	if info.Format != "telethon_pyrogram_sqlite" {
		t.Errorf("format = %q, want telethon_pyrogram_sqlite", info.Format)
	}
	if info.Launchable {
		t.Error("sqlite sessions are not launchable via Telegram Desktop")
	}

	// Folders are rejected (that's the TData import path).
	if _, err := env.SessionFile.ValidateKnownSessionFormat(t.TempDir()); err == nil {
		t.Error("folders must be rejected")
	}
}
