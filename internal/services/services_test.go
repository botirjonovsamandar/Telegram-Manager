package services

import (
	"path/filepath"
	"testing"

	"tgmanager/internal/db"
	"tgmanager/internal/models"
)

// testEnv wires all services against an in-memory SQLite DB and temp folders.
type testEnv struct {
	Audit       *AuditLogService
	Settings    *SettingsService
	TData       *TDataService
	Proxy       *ProxyService
	Launch      *LaunchService
	Backup      *BackupService
	Profile     *ProfileService
	SessionFile *SessionFileService

	ProfilesRoot string
	BackupsRoot  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	conn, err := db.OpenInMemory()
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	emit := func(string, ...any) {}
	env := &testEnv{
		ProfilesRoot: filepath.Join(t.TempDir(), "profiles"),
		BackupsRoot:  filepath.Join(t.TempDir(), "backups"),
	}
	env.Audit = NewAuditLogService(conn)
	env.Settings = NewSettingsService(conn, env.Audit, filepath.Join(t.TempDir(), "test.db"))
	env.TData = NewTDataService(conn, env.Audit)
	env.Proxy = NewProxyService(conn, env.Audit, emit)
	env.Launch = NewLaunchService(conn, env.Settings, env.Audit, emit)
	env.Backup = NewBackupService(conn, env.Settings, env.Launch, env.TData, env.Audit, emit)
	env.Profile = NewProfileService(conn, env.Settings, env.TData, env.Launch, env.Audit, emit)
	env.Profile.SetBackupService(env.Backup)
	env.SessionFile = NewSessionFileService(conn, env.Settings, env.TData, env.Audit, emit)

	st, err := env.Settings.GetSettings()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	st.TelegramExePath = "" // no Telegram in tests
	st.ProfilesRoot = env.ProfilesRoot
	st.BackupsRoot = env.BackupsRoot
	if _, err := env.Settings.UpdateSettings(st); err != nil {
		t.Fatalf("update settings: %v", err)
	}
	return env
}

func mustCreateProfile(t *testing.T, env *testEnv, title string) models.Profile {
	t.Helper()
	p, err := env.Profile.CreateProfileByPhoneDraft(CreateProfileByPhoneInput{
		Phone: "+1 555 123 4567",
		Title: title,
	})
	if err != nil {
		t.Fatalf("create profile: %v", err)
	}
	return p
}
