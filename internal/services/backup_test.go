package services

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestBackupNameGeneration(t *testing.T) {
	at := time.Date(2026, 6, 10, 18, 30, 0, 0, time.Local)
	got := BackupName("TG_001", at)
	want := "TG_001_2026-06-10_18-30-00"
	if got != want {
		t.Errorf("BackupName = %q, want %q", got, want)
	}
	if !regexp.MustCompile(`^TG_\d+_\d{4}-\d{2}-\d{2}_\d{2}-\d{2}-\d{2}$`).MatchString(got) {
		t.Errorf("BackupName format invalid: %q", got)
	}
}

// fillProfileData simulates a logged-in profile by adding files to its tdata.
func fillProfileData(t *testing.T, profilePath string) {
	t.Helper()
	td := filepath.Join(profilePath, "tdata")
	if err := os.MkdirAll(filepath.Join(td, "D877F783D5D3EF8C"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(td, "key_datas"), []byte("fake-key-data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(td, "D877F783D5D3EF8C", "maps"), []byte("fake-maps"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestBackupProfileAndArtifacts(t *testing.T) {
	env := newTestEnv(t)
	p := mustCreateProfile(t, env, "Backup me")
	fillProfileData(t, p.ProfilePath)

	b, err := env.Backup.BackupProfile(p.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if b.Encrypted {
		t.Error("backup must be unencrypted by default")
	}
	if !strings.HasSuffix(b.BackupPath, ".zip") {
		t.Errorf("backup path = %q", b.BackupPath)
	}
	if _, err := os.Stat(b.BackupPath); err != nil {
		t.Error("zip file missing")
	}
	if _, err := os.Stat(b.ManifestPath); err != nil {
		t.Error("manifest missing")
	}
	metaPath := strings.TrimSuffix(b.ManifestPath, ".manifest.json") + ".meta.json"
	meta, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatal("metadata json missing")
	}
	for _, want := range []string{p.Code, "sensitive", "appVersion"} {
		if !strings.Contains(strings.ToLower(string(meta)), strings.ToLower(want)) {
			t.Errorf("metadata must mention %q", want)
		}
	}

	// last_backup_at must be updated.
	p2, _ := env.Profile.GetProfile(p.ID)
	if p2.LastBackupAt == nil {
		t.Error("lastBackupAt not set after backup")
	}
}

func TestPreventBackupWhileRunning(t *testing.T) {
	env := newTestEnv(t)
	p := mustCreateProfile(t, env, "Running acc")
	fillProfileData(t, p.ProfilePath)

	// A backup taken while the profile is NOT running, for the restore check below.
	b, err := env.Backup.BackupProfile(p.ID, "")
	if err != nil {
		t.Fatal(err)
	}

	// Simulate a running profile: register the current test process PID,
	// which is certainly alive.
	env.Launch.mu.Lock()
	env.Launch.running[p.ID] = &runningProfile{PID: os.Getpid(), HistoryID: 0, StartedAt: time.Now()}
	env.Launch.mu.Unlock()

	if _, err := env.Backup.BackupProfile(p.ID, ""); err == nil ||
		!strings.Contains(err.Error(), "running") {
		t.Errorf("backup of a running profile must be refused, got %v", err)
	}

	// Restore-over must also be refused while running.
	if err := env.Backup.RestoreOverExistingWithSafetyBackup(b.ID, p.ID, "RESTORE", ""); err == nil ||
		!strings.Contains(err.Error(), "running") {
		t.Errorf("restore over a running profile must be refused, got %v", err)
	}
}

func TestRestoreToNewProfile(t *testing.T) {
	env := newTestEnv(t)
	p := mustCreateProfile(t, env, "Original")
	fillProfileData(t, p.ProfilePath)

	b, err := env.Backup.BackupProfile(p.ID, "")
	if err != nil {
		t.Fatal(err)
	}

	restored, err := env.Backup.RestoreToNewProfile(b.ID, "Restored copy", "")
	if err != nil {
		t.Fatal(err)
	}
	if restored.ID == p.ID || restored.Code == p.Code {
		t.Error("restore-to-new must create a NEW profile")
	}
	if _, err := os.Stat(filepath.Join(restored.TDataPath, "key_datas")); err != nil {
		t.Error("restored profile missing tdata contents")
	}
	// Original untouched.
	if _, err := os.Stat(filepath.Join(p.ProfilePath, "tdata", "key_datas")); err != nil {
		t.Error("original profile must be untouched")
	}
}

func TestRestoreOverRequiresConfirmationAndMakesSafetyBackup(t *testing.T) {
	env := newTestEnv(t)
	p := mustCreateProfile(t, env, "Target")
	fillProfileData(t, p.ProfilePath)

	b, err := env.Backup.BackupProfile(p.ID, "")
	if err != nil {
		t.Fatal(err)
	}

	// Change current state so we can verify the restore actually ran.
	marker := filepath.Join(p.ProfilePath, "tdata", "added-later.bin")
	if err := os.WriteFile(marker, []byte("new data"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Wrong confirmation phrase must be rejected.
	if err := env.Backup.RestoreOverExistingWithSafetyBackup(b.ID, p.ID, "yes", ""); err == nil {
		t.Fatal("restore without RESTORE phrase must fail")
	}

	zipsBefore := countZips(t, env.BackupsRoot)
	if err := env.Backup.RestoreOverExistingWithSafetyBackup(b.ID, p.ID, "RESTORE", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Error("restore must replace current data (marker should be gone)")
	}
	if _, err := os.Stat(filepath.Join(p.ProfilePath, "tdata", "key_datas")); err != nil {
		t.Error("restored data missing")
	}
	if countZips(t, env.BackupsRoot) <= zipsBefore {
		t.Error("a pre-restore safety backup must be created")
	}
}

func TestEncryptedBackupRoundtrip(t *testing.T) {
	env := newTestEnv(t)
	st, _ := env.Settings.GetSettings()
	st.EncryptBackups = true
	if _, err := env.Settings.UpdateSettings(st); err != nil {
		t.Fatal(err)
	}

	p := mustCreateProfile(t, env, "Encrypted acc")
	fillProfileData(t, p.ProfilePath)

	// Password required when encryption is on.
	if _, err := env.Backup.BackupProfile(p.ID, ""); err == nil {
		t.Fatal("encrypted backup without password must fail")
	}

	b, err := env.Backup.BackupProfile(p.ID, "hunter2!")
	if err != nil {
		t.Fatal(err)
	}
	if !b.Encrypted || !strings.HasSuffix(b.BackupPath, ".enc") {
		t.Errorf("backup should be encrypted .enc, got %q", b.BackupPath)
	}

	// Wrong password fails, right password restores.
	if _, err := env.Backup.RestoreToNewProfile(b.ID, "x", "wrong"); err == nil {
		t.Fatal("restore with wrong password must fail")
	}
	restored, err := env.Backup.RestoreToNewProfile(b.ID, "Decrypted", "hunter2!")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(restored.TDataPath, "key_datas")); err != nil {
		t.Error("decrypted restore missing files")
	}
}

func countZips(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".zip") || strings.HasSuffix(e.Name(), ".enc") {
			n++
		}
	}
	return n
}
