package services

import (
	"database/sql"
	"fmt"
	"strconv"

	"tgmanager/internal/config"
	"tgmanager/internal/models"
	"tgmanager/internal/utils"
)

// SettingsService stores typed settings in the key/value table.
type SettingsService struct {
	db     *sql.DB
	audit  *AuditLogService
	dbPath string
}

func NewSettingsService(db *sql.DB, audit *AuditLogService, dbPath string) *SettingsService {
	return &SettingsService{db: db, audit: audit, dbPath: dbPath}
}

func defaultSettings(dbPath string) models.Settings {
	return models.Settings{
		TelegramExePath:       config.DetectTelegramExe(),
		ProfilesRoot:          config.DefaultProfilesRoot(),
		BackupsRoot:           config.DefaultBackupsRoot(),
		DatabasePath:          dbPath,
		MaxConcurrentLaunches: 10,
		LaunchDelayMs:         2000,
		LaunchBatchSize:       10,
		Theme:                 "dark",
		BackupWarnDays:        14,
		ConfirmDangerous:      true,
		HideFullPaths:         false,
		EncryptBackups:        false,
	}
}

func (s *SettingsService) get(key string) (string, bool) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	return v, err == nil
}

func (s *SettingsService) set(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// GetSettings returns current settings, falling back to defaults for any
// key not yet stored.
func (s *SettingsService) GetSettings() (models.Settings, error) {
	st := defaultSettings(s.dbPath)
	if v, ok := s.get("telegram_exe_path"); ok {
		st.TelegramExePath = v
	}
	if v, ok := s.get("profiles_root"); ok && v != "" {
		st.ProfilesRoot = v
	}
	if v, ok := s.get("backups_root"); ok && v != "" {
		st.BackupsRoot = v
	}
	if v, ok := s.get("max_concurrent_launches"); ok {
		if n, err := strconv.Atoi(v); err == nil {
			st.MaxConcurrentLaunches = n
		}
	}
	if v, ok := s.get("launch_delay_ms"); ok {
		if n, err := strconv.Atoi(v); err == nil {
			st.LaunchDelayMs = n
		}
	}
	if v, ok := s.get("launch_batch_size"); ok {
		if n, err := strconv.Atoi(v); err == nil {
			st.LaunchBatchSize = n
		}
	}
	if v, ok := s.get("theme"); ok && v != "" {
		st.Theme = v
	}
	if v, ok := s.get("backup_warn_days"); ok {
		if n, err := strconv.Atoi(v); err == nil {
			st.BackupWarnDays = n
		}
	}
	if v, ok := s.get("confirm_dangerous"); ok {
		st.ConfirmDangerous = v == "true"
	}
	if v, ok := s.get("hide_full_paths"); ok {
		st.HideFullPaths = v == "true"
	}
	if v, ok := s.get("encrypt_backups"); ok {
		st.EncryptBackups = v == "true"
	}
	return st, nil
}

// UpdateSettings validates and persists settings.
func (s *SettingsService) UpdateSettings(st models.Settings) (models.Settings, error) {
	if err := s.ValidatePaths(st); err != nil {
		return st, err
	}
	if st.MaxConcurrentLaunches < 1 {
		st.MaxConcurrentLaunches = 1
	}
	if st.MaxConcurrentLaunches > 200 {
		st.MaxConcurrentLaunches = 200
	}
	if st.LaunchDelayMs < 0 {
		st.LaunchDelayMs = 0
	}
	if st.LaunchDelayMs > 60000 {
		st.LaunchDelayMs = 60000
	}
	if st.LaunchBatchSize < 1 {
		st.LaunchBatchSize = 1
	}
	if st.LaunchBatchSize > 100 {
		st.LaunchBatchSize = 100
	}
	switch st.Theme {
	case "dark", "light", "system":
	default:
		st.Theme = "dark"
	}
	if st.BackupWarnDays < 1 {
		st.BackupWarnDays = 14
	}

	pairs := map[string]string{
		"telegram_exe_path":       st.TelegramExePath,
		"profiles_root":           st.ProfilesRoot,
		"backups_root":            st.BackupsRoot,
		"max_concurrent_launches": strconv.Itoa(st.MaxConcurrentLaunches),
		"launch_delay_ms":         strconv.Itoa(st.LaunchDelayMs),
		"launch_batch_size":       strconv.Itoa(st.LaunchBatchSize),
		"theme":                   st.Theme,
		"backup_warn_days":        strconv.Itoa(st.BackupWarnDays),
		"confirm_dangerous":       strconv.FormatBool(st.ConfirmDangerous),
		"hide_full_paths":         strconv.FormatBool(st.HideFullPaths),
		"encrypt_backups":         strconv.FormatBool(st.EncryptBackups),
	}
	for k, v := range pairs {
		if err := s.set(k, v); err != nil {
			return st, fmt.Errorf("failed to save setting %s: %w", k, err)
		}
	}
	s.audit.LogAction("settings.update", "settings", 0, "")
	st.DatabasePath = s.dbPath
	return st, nil
}

// ValidatePaths checks settings paths: roots must be creatable directories
// and the Telegram executable (when set) must exist.
func (s *SettingsService) ValidatePaths(st models.Settings) error {
	if st.TelegramExePath != "" && !utils.FileExists(st.TelegramExePath) {
		return fmt.Errorf("Telegram.exe not found at: %s", st.TelegramExePath)
	}
	for label, p := range map[string]string{"profiles root": st.ProfilesRoot, "backups root": st.BackupsRoot} {
		if p == "" {
			return fmt.Errorf("%s cannot be empty", label)
		}
		norm, err := utils.NormalizePath(p)
		if err != nil {
			return fmt.Errorf("invalid %s: %w", label, err)
		}
		if err := utils.EnsureDir(norm); err != nil {
			return fmt.Errorf("cannot create %s %q: %w", label, norm, err)
		}
	}
	if utils.PathsOverlap(st.ProfilesRoot, st.BackupsRoot) {
		return fmt.Errorf("profiles root and backups root must not overlap")
	}
	return nil
}

// EnsureRoots creates the default folders on first run.
func (s *SettingsService) EnsureRoots() error {
	st, err := s.GetSettings()
	if err != nil {
		return err
	}
	if err := utils.EnsureDir(st.ProfilesRoot); err != nil {
		return err
	}
	return utils.EnsureDir(st.BackupsRoot)
}
