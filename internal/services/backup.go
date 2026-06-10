package services

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tgmanager/internal/config"
	"tgmanager/internal/models"
	"tgmanager/internal/utils"
)

// BackupService creates and restores whole-folder backups of profile data.
// Backups are zip archives with a sidecar metadata JSON and a checksum
// manifest. A profile is never backed up while it is running, and restores
// over an existing profile always create a safety backup first.
type BackupService struct {
	db       *sql.DB
	settings *SettingsService
	launch   *LaunchService
	tdata    *TDataService
	audit    *AuditLogService
	emit     func(event string, data ...any)
}

func NewBackupService(db *sql.DB, settings *SettingsService, launch *LaunchService,
	tdata *TDataService, audit *AuditLogService, emit func(string, ...any)) *BackupService {
	return &BackupService{db: db, settings: settings, launch: launch, tdata: tdata, audit: audit, emit: emit}
}

const backupSensitiveWarning = "This archive contains sensitive Telegram session data. Anyone with these files can access the account. Store encrypted (BitLocker/VeraCrypt) and never share."

// BackupName builds the archive base name: TG_001_2026-06-10_18-30-00
func BackupName(code string, at time.Time) string {
	return fmt.Sprintf("%s_%s", code, at.Format("2006-01-02_15-04-05"))
}

// backupSourceDir picks what to archive for a profile.
func backupSourceDir(p models.Profile) (string, error) {
	switch p.ProviderType {
	case models.ProviderDesktopWorkdir, models.ProviderImportedTData:
		if p.ProfilePath == "" || !utils.DirExists(p.ProfilePath) {
			return "", fmt.Errorf("profile folder not found: %q", p.ProfilePath)
		}
		return p.ProfilePath, nil
	case models.ProviderExternalTData:
		if p.TDataPath == "" || !utils.DirExists(p.TDataPath) {
			return "", fmt.Errorf("external tdata folder not found: %q", p.TDataPath)
		}
		return p.TDataPath, nil
	case models.ProviderSessionFile:
		dir := filepath.Dir(p.SessionFilePath)
		if p.SessionFilePath == "" || !utils.DirExists(dir) {
			return "", fmt.Errorf("session file folder not found")
		}
		return dir, nil
	default:
		return "", fmt.Errorf("provider %q does not support backups", p.ProviderType)
	}
}

// BackupProfile archives one profile. password is required only when backup
// encryption is enabled in Settings.
func (s *BackupService) BackupProfile(profileID int64, password string) (models.Backup, error) {
	p, err := getProfileRow(s.db, profileID)
	if err != nil {
		return models.Backup{}, err
	}
	if s.launch.IsProfileRunning(profileID) {
		return models.Backup{}, fmt.Errorf("profile %s is running — close Telegram before backing up (files would be inconsistent)", p.Code)
	}
	src, err := backupSourceDir(p)
	if err != nil {
		return models.Backup{}, err
	}
	st, err := s.settings.GetSettings()
	if err != nil {
		return models.Backup{}, err
	}
	if st.EncryptBackups && password == "" {
		return models.Backup{}, fmt.Errorf("backup encryption is enabled in Settings — a password is required")
	}

	b, err := s.createBackup(p.Code, p.Title, src, st.BackupsRoot, st.EncryptBackups, password)
	if err != nil {
		s.recordBackup(profileID, b, "failed", err.Error())
		return models.Backup{}, err
	}
	rec := s.recordBackup(profileID, b, "ok", "")
	now := nowstr()
	_, _ = s.db.Exec(`UPDATE profiles SET last_backup_at = ?, updated_at = ? WHERE id = ?`, now, now, profileID)
	s.audit.LogAction("backup.create", "profile", profileID, b.BackupPath)
	s.emit("backups:changed")
	s.emit("profiles:changed")
	return rec, nil
}

// backupFolder is used internally (pre-move/pre-restore safety backups);
// it archives an arbitrary folder under the backups root without requiring
// a profile row.
func (s *BackupService) backupFolder(code, title, src, reason string) (models.Backup, error) {
	st, err := s.settings.GetSettings()
	if err != nil {
		return models.Backup{}, err
	}
	b, err := s.createBackup(code, title+" ("+reason+")", src, st.BackupsRoot, false, "")
	if err != nil {
		return models.Backup{}, err
	}
	s.audit.LogAction("backup.safety", "profile", 0, reason+": "+b.BackupPath)
	return b, nil
}

// createBackup performs the actual zip + manifest + metadata (+ encryption).
func (s *BackupService) createBackup(code, title, srcDir, backupsRoot string, encrypt bool, password string) (models.Backup, error) {
	if err := utils.EnsureDir(backupsRoot); err != nil {
		return models.Backup{}, fmt.Errorf("cannot create backups folder: %w", err)
	}
	base := BackupName(code, time.Now())
	zipPath := filepath.Join(backupsRoot, base+".zip")
	for i := 2; utils.FileExists(zipPath) || utils.FileExists(zipPath+".enc"); i++ {
		zipPath = filepath.Join(backupsRoot, fmt.Sprintf("%s_%d.zip", base, i))
	}

	manifest, err := utils.ZipDir(srcDir, zipPath)
	if err != nil {
		return models.Backup{}, fmt.Errorf("archiving failed: %w", err)
	}

	finalPath := zipPath
	encrypted := false
	if encrypt {
		encPath := zipPath + ".enc"
		if err := utils.EncryptFile(zipPath, encPath, password); err != nil {
			os.Remove(zipPath)
			os.Remove(encPath)
			return models.Backup{}, fmt.Errorf("encryption failed: %w", err)
		}
		os.Remove(zipPath)
		finalPath = encPath
		encrypted = true
	}

	info, err := os.Stat(finalPath)
	if err != nil {
		return models.Backup{}, err
	}

	manifestPath := strings.TrimSuffix(finalPath, ".enc")
	manifestPath = strings.TrimSuffix(manifestPath, ".zip") + ".manifest.json"
	if err := utils.WriteJSONFile(manifestPath, manifest); err != nil {
		return models.Backup{}, fmt.Errorf("manifest write failed: %w", err)
	}

	meta := models.BackupMetadata{
		ProfileCode: code,
		Title:       title,
		SourcePath:  srcDir,
		CreatedAt:   time.Now().UTC(),
		SizeBytes:   info.Size(),
		FilesCount:  manifest.TotalFiles,
		AppVersion:  config.AppVersion,
		Encrypted:   encrypted,
		Warning:     backupSensitiveWarning,
	}
	metaPath := strings.TrimSuffix(manifestPath, ".manifest.json") + ".meta.json"
	if err := utils.WriteJSONFile(metaPath, meta); err != nil {
		return models.Backup{}, fmt.Errorf("metadata write failed: %w", err)
	}

	return models.Backup{
		BackupPath:   finalPath,
		ManifestPath: manifestPath,
		SizeBytes:    info.Size(),
		FilesCount:   manifest.TotalFiles,
		Encrypted:    encrypted,
		CreatedAt:    meta.CreatedAt,
		Status:       "ok",
	}, nil
}

func (s *BackupService) recordBackup(profileID int64, b models.Backup, status, errMsg string) models.Backup {
	res, err := s.db.Exec(
		`INSERT INTO backups (profile_id, backup_path, manifest_path, size_bytes, files_count, encrypted, created_at, status, error_message)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		profileID, b.BackupPath, b.ManifestPath, b.SizeBytes, b.FilesCount, boolToInt(b.Encrypted),
		nowstr(), status, errMsg)
	if err != nil {
		return b
	}
	b.ID, _ = res.LastInsertId()
	b.ProfileID = profileID
	b.Status = status
	b.ErrorMessage = errMsg
	return b
}

// BatchBackupProgress is emitted as the "backup:progress" event.
type BatchBackupProgress struct {
	Index   int    `json:"index"`
	Total   int    `json:"total"`
	Code    string `json:"code"`
	OK      bool   `json:"ok"`
	Error   string `json:"error"`
	Done    bool   `json:"done"`
}

// BackupProfilesBatch backs up several profiles sequentially, emitting
// progress events. Returns the number of accepted profiles immediately.
func (s *BackupService) BackupProfilesBatch(profileIDs []int64, password string) (int, error) {
	if len(profileIDs) == 0 {
		return 0, fmt.Errorf("no profiles selected")
	}
	ids := append([]int64(nil), profileIDs...)
	go func() {
		total := len(ids)
		for i, id := range ids {
			code := fmt.Sprintf("#%d", id)
			if p, err := getProfileRow(s.db, id); err == nil {
				code = p.Code
			}
			_, err := s.BackupProfile(id, password)
			prog := BatchBackupProgress{Index: i + 1, Total: total, Code: code, OK: err == nil}
			if err != nil {
				prog.Error = err.Error()
			}
			s.emit("backup:progress", prog)
		}
		s.emit("backup:progress", BatchBackupProgress{Index: total, Total: total, Done: true})
	}()
	return len(ids), nil
}

// ListBackups returns all backups (newest first).
func (s *BackupService) ListBackups() ([]models.Backup, error) {
	rows, err := s.db.Query(
		`SELECT b.id, b.profile_id, p.code, p.title, b.backup_path, b.manifest_path, b.size_bytes,
		        b.files_count, b.encrypted, b.created_at, b.status, b.error_message
		 FROM backups b JOIN profiles p ON p.id = b.profile_id
		 ORDER BY b.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	backups := []models.Backup{}
	for rows.Next() {
		var b models.Backup
		var enc int
		var created string
		if err := rows.Scan(&b.ID, &b.ProfileID, &b.ProfileCode, &b.ProfileTitle, &b.BackupPath,
			&b.ManifestPath, &b.SizeBytes, &b.FilesCount, &enc, &created, &b.Status, &b.ErrorMessage); err != nil {
			return nil, err
		}
		b.Encrypted = enc != 0
		b.CreatedAt = parseTime(created)
		backups = append(backups, b)
	}
	return backups, rows.Err()
}

// DeleteBackup removes the backup record and its files from disk.
func (s *BackupService) DeleteBackup(backupID int64) error {
	var path, manifestPath string
	err := s.db.QueryRow(`SELECT backup_path, manifest_path FROM backups WHERE id = ?`, backupID).
		Scan(&path, &manifestPath)
	if err == sql.ErrNoRows {
		return fmt.Errorf("backup %d not found", backupID)
	}
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM backups WHERE id = ?`, backupID); err != nil {
		return err
	}
	if path != "" {
		_ = os.Remove(path)
	}
	if manifestPath != "" {
		_ = os.Remove(manifestPath)
		_ = os.Remove(strings.TrimSuffix(manifestPath, ".manifest.json") + ".meta.json")
	}
	s.audit.LogAction("backup.delete", "backup", backupID, path)
	s.emit("backups:changed")
	return nil
}

// prepareArchive decrypts (if needed) and returns a path to a readable zip
// plus a cleanup func for the temp file.
func (s *BackupService) prepareArchive(b models.Backup, password string) (string, func(), error) {
	if !b.Encrypted {
		return b.BackupPath, func() {}, nil
	}
	if password == "" {
		return "", nil, fmt.Errorf("this backup is encrypted — password required")
	}
	tmp, err := os.CreateTemp("", "tgm-restore-*.zip")
	if err != nil {
		return "", nil, err
	}
	tmpPath := tmp.Name()
	tmp.Close()
	os.Remove(tmpPath) // DecryptFile wants to create it exclusively
	if err := utils.DecryptFile(b.BackupPath, tmpPath, password); err != nil {
		os.Remove(tmpPath)
		return "", nil, err
	}
	return tmpPath, func() { os.Remove(tmpPath) }, nil
}

func (s *BackupService) getBackup(backupID int64) (models.Backup, error) {
	row := s.db.QueryRow(
		`SELECT b.id, b.profile_id, p.code, p.title, b.backup_path, b.manifest_path, b.size_bytes,
		        b.files_count, b.encrypted, b.created_at, b.status, b.error_message
		 FROM backups b JOIN profiles p ON p.id = b.profile_id WHERE b.id = ?`, backupID)
	var b models.Backup
	var enc int
	var created string
	err := row.Scan(&b.ID, &b.ProfileID, &b.ProfileCode, &b.ProfileTitle, &b.BackupPath,
		&b.ManifestPath, &b.SizeBytes, &b.FilesCount, &enc, &created, &b.Status, &b.ErrorMessage)
	if err == sql.ErrNoRows {
		return b, fmt.Errorf("backup %d not found", backupID)
	}
	if err != nil {
		return b, err
	}
	b.Encrypted = enc != 0
	b.CreatedAt = parseTime(created)
	return b, nil
}

// RestoreToNewProfile extracts a backup into a brand-new managed profile.
func (s *BackupService) RestoreToNewProfile(backupID int64, title, password string) (models.Profile, error) {
	b, err := s.getBackup(backupID)
	if err != nil {
		return models.Profile{}, err
	}
	if !utils.FileExists(b.BackupPath) {
		return models.Profile{}, fmt.Errorf("backup file missing on disk: %s", b.BackupPath)
	}
	st, err := s.settings.GetSettings()
	if err != nil {
		return models.Profile{}, err
	}

	// Allocate a new code/folder.
	rows, err := s.db.Query(`SELECT code FROM profiles`)
	if err != nil {
		return models.Profile{}, err
	}
	var codes []string
	for rows.Next() {
		var c string
		if rows.Scan(&c) == nil {
			codes = append(codes, c)
		}
	}
	rows.Close()
	code := utils.NextProfileCode(codes)
	if strings.TrimSpace(title) == "" {
		title = fmt.Sprintf("%s (restored from %s)", b.ProfileTitle, b.ProfileCode)
	}
	profilePath := filepath.Join(st.ProfilesRoot, code)
	if err := s.tdata.PreventOverlappingPaths(profilePath, 0); err != nil {
		return models.Profile{}, err
	}
	if utils.DirExists(profilePath) {
		if empty, _ := utils.IsDirEmpty(profilePath); !empty {
			return models.Profile{}, fmt.Errorf("folder %q already exists and is not empty", profilePath)
		}
	}

	archive, cleanup, err := s.prepareArchive(b, password)
	if err != nil {
		return models.Profile{}, err
	}
	defer cleanup()
	if err := utils.Unzip(archive, profilePath); err != nil {
		os.RemoveAll(profilePath)
		return models.Profile{}, fmt.Errorf("restore failed: %w", err)
	}

	// Workdir archives contain a tdata/ subfolder; external-tdata archives
	// ARE the tdata content. Normalize the latter: re-nest the extracted
	// files under <profilePath>/tdata so the profile is launchable.
	tdataPath := filepath.Join(profilePath, "tdata")
	if !utils.DirExists(tdataPath) {
		tmp := profilePath + "_tmp"
		if err := os.Rename(profilePath, tmp); err == nil {
			if err := utils.EnsureDir(profilePath); err == nil && os.Rename(tmp, tdataPath) == nil {
				// re-nested successfully
			} else {
				_ = os.Rename(tmp, profilePath) // fall back: leave flat
				tdataPath = profilePath
			}
		} else {
			tdataPath = profilePath
		}
	}

	now := nowstr()
	res, err := s.db.Exec(
		`INSERT INTO profiles (code, title, tags, status, provider_type, launchability,
			profile_path, tdata_path, notes, created_at, updated_at, imported_at, source_note)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		code, title, "[]", models.StatusActive, models.ProviderImportedTData,
		models.LaunchabilityLaunchable, profilePath, tdataPath, "", now, now, now,
		fmt.Sprintf("restored from backup #%d (%s)", b.ID, filepath.Base(b.BackupPath)))
	if err != nil {
		return models.Profile{}, err
	}
	id, _ := res.LastInsertId()
	s.audit.LogAction("backup.restore_new", "profile", id, b.BackupPath)
	s.emit("profiles:changed")
	return getProfileRow(s.db, id)
}

// RestoreOverExistingWithSafetyBackup overwrites an existing profile's data
// from a backup. Requires confirm == "RESTORE" (double confirmation comes
// from the UI). A safety backup of the current state is taken first.
func (s *BackupService) RestoreOverExistingWithSafetyBackup(backupID, profileID int64, confirm, password string) error {
	if confirm != "RESTORE" {
		return fmt.Errorf("confirmation phrase mismatch — type RESTORE to proceed")
	}
	b, err := s.getBackup(backupID)
	if err != nil {
		return err
	}
	p, err := getProfileRow(s.db, profileID)
	if err != nil {
		return err
	}
	if s.launch.IsProfileRunning(profileID) {
		return fmt.Errorf("profile %s is running — close Telegram first", p.Code)
	}
	target, err := backupSourceDir(p) // same folder we'd back up is the restore target
	if err != nil {
		return err
	}
	if !utils.FileExists(b.BackupPath) {
		return fmt.Errorf("backup file missing on disk: %s", b.BackupPath)
	}

	// 1) Safety backup of current state.
	if _, err := s.backupFolder(p.Code, p.Title, target, "pre-restore safety backup"); err != nil {
		return fmt.Errorf("safety backup failed, restore aborted: %w", err)
	}

	// 2) Decrypt/prepare archive BEFORE touching the target.
	archive, cleanup, err := s.prepareArchive(b, password)
	if err != nil {
		return err
	}
	defer cleanup()

	// 3) Move current data aside, extract, then drop the old data.
	aside := target + ".pre-restore-" + time.Now().Format("20060102-150405")
	if err := os.Rename(target, aside); err != nil {
		return fmt.Errorf("could not move current data aside: %w", err)
	}
	if err := utils.EnsureDir(target); err != nil {
		_ = os.Rename(aside, target)
		return err
	}
	if err := utils.Unzip(archive, target); err != nil {
		os.RemoveAll(target)
		_ = os.Rename(aside, target)
		return fmt.Errorf("restore failed, previous data put back: %w", err)
	}
	_ = os.RemoveAll(aside)

	now := nowstr()
	_, _ = s.db.Exec(`UPDATE profiles SET updated_at = ?, source_note = ? WHERE id = ?`,
		now, fmt.Sprintf("restored over from backup #%d", b.ID), profileID)
	s.audit.LogAction("backup.restore_over", "profile", profileID, b.BackupPath)
	s.emit("profiles:changed")
	s.emit("backups:changed")
	return nil
}
