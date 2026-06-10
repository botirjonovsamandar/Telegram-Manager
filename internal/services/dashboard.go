package services

import (
	"database/sql"
	"time"

	"tgmanager/internal/models"
)

// DashboardService aggregates counters for the Dashboard page.
type DashboardService struct {
	db       *sql.DB
	launch   *LaunchService
	backup   *BackupService
	settings *SettingsService
}

func NewDashboardService(db *sql.DB, launch *LaunchService, backup *BackupService, settings *SettingsService) *DashboardService {
	return &DashboardService{db: db, launch: launch, backup: backup, settings: settings}
}

func (s *DashboardService) GetStats() (models.DashboardStats, error) {
	var stats models.DashboardStats
	count := func(query string, args ...any) int {
		var n int
		_ = s.db.QueryRow(query, args...).Scan(&n)
		return n
	}
	stats.TotalProfiles = count(`SELECT COUNT(*) FROM profiles`)
	stats.Active = count(`SELECT COUNT(*) FROM profiles WHERE status = ?`, models.StatusActive)
	stats.NeedsLogin = count(`SELECT COUNT(*) FROM profiles WHERE status = ?`, models.StatusNeedsLogin)
	stats.Archived = count(`SELECT COUNT(*) FROM profiles WHERE status = ?`, models.StatusArchived)
	stats.NoBackup = count(`SELECT COUNT(*) FROM profiles WHERE last_backup_at IS NULL AND status != ?`, models.StatusArchived)
	stats.ProxyFailed = count(`SELECT COUNT(*) FROM profiles pr JOIN proxies px ON px.id = pr.proxy_id WHERE px.status = ?`, models.ProxyStatusFailed)
	stats.TotalProxies = count(`SELECT COUNT(*) FROM proxies`)
	stats.Running = len(s.launch.RunningProfiles())

	st, err := s.settings.GetSettings()
	if err == nil && st.BackupWarnDays > 0 {
		cutoff := tstr(time.Now().AddDate(0, 0, -st.BackupWarnDays))
		stats.BackupOutdated = count(
			`SELECT COUNT(*) FROM profiles WHERE last_backup_at IS NOT NULL AND last_backup_at < ? AND status != ?`,
			cutoff, models.StatusArchived)
	}

	if hist, err := s.launch.ListLaunchHistory(8); err == nil {
		stats.RecentLaunches = hist
	}
	if backups, err := s.backup.ListBackups(); err == nil {
		if len(backups) > 8 {
			backups = backups[:8]
		}
		stats.RecentBackups = backups
	}
	return stats, nil
}
