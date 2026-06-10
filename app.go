package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"tgmanager/internal/config"
	"tgmanager/internal/platform"
	"tgmanager/internal/services"
	"tgmanager/internal/utils"
)

// App owns the Wails lifecycle and wires all services together.
type App struct {
	ctx context.Context
	db  *sql.DB

	Audit       *services.AuditLogService
	Settings    *services.SettingsService
	TData       *services.TDataService
	Proxy       *services.ProxyService
	Launch      *services.LaunchService
	Backup      *services.BackupService
	Profile     *services.ProfileService
	SessionFile *services.SessionFileService
	Dashboard   *services.DashboardService
	System      *SystemService
}

func NewApp(db *sql.DB, dbPath string) *App {
	a := &App{db: db}
	emit := func(event string, data ...any) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, event, data...)
		}
	}
	a.Audit = services.NewAuditLogService(db)
	a.Settings = services.NewSettingsService(db, a.Audit, dbPath)
	a.TData = services.NewTDataService(db, a.Audit)
	a.Proxy = services.NewProxyService(db, a.Audit, emit)
	a.Launch = services.NewLaunchService(db, a.Settings, a.Audit, emit)
	a.Backup = services.NewBackupService(db, a.Settings, a.Launch, a.TData, a.Audit, emit)
	a.Profile = services.NewProfileService(db, a.Settings, a.TData, a.Launch, a.Audit, emit)
	a.Profile.SetBackupService(a.Backup)
	a.SessionFile = services.NewSessionFileService(db, a.Settings, a.TData, a.Audit, emit)
	a.Dashboard = services.NewDashboardService(db, a.Launch, a.Backup, a.Settings)
	a.System = &SystemService{app: a}
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if err := a.Settings.EnsureRoots(); err != nil {
		runtime.LogErrorf(ctx, "failed to create data folders: %v", err)
	}
	a.Audit.LogAction("app.start", "app", 0, "version "+config.AppVersion)
}

func (a *App) shutdown(ctx context.Context) {
	a.Audit.LogAction("app.stop", "app", 0, "")
	if a.db != nil {
		a.db.Close()
	}
}

// SystemService groups OS-integration methods exposed to the frontend.
type SystemService struct {
	app *App
}

// SelectDirectory opens the native folder picker.
func (s *SystemService) SelectDirectory(title string) (string, error) {
	return runtime.OpenDirectoryDialog(s.app.ctx, runtime.OpenDialogOptions{Title: title})
}

// SelectFile opens the native file picker.
func (s *SystemService) SelectFile(title string) (string, error) {
	return runtime.OpenFileDialog(s.app.ctx, runtime.OpenDialogOptions{Title: title})
}

// OpenFolder shows a folder in the system file manager. The UI asks for
// confirmation before opening sensitive folders (tdata).
func (s *SystemService) OpenFolder(path string) error {
	if !utils.DirExists(path) {
		return fmt.Errorf("folder does not exist: %s", path)
	}
	s.app.Audit.LogAction("system.open_folder", "path", 0, path)
	return platform.OpenFolder(path)
}

// OpenProfileFolder opens the profile's storage folder.
func (s *SystemService) OpenProfileFolder(profileID int64) error {
	p, err := s.app.Profile.GetProfile(profileID)
	if err != nil {
		return err
	}
	if p.ProfilePath == "" {
		return fmt.Errorf("profile has no folder path")
	}
	return s.OpenFolder(p.ProfilePath)
}

// OpenProxyLink generates the proxy deep link and hands it to the OS so the
// default tg:// handler (Telegram Desktop) opens it. The user still has to
// confirm enabling the proxy inside Telegram. Note: with several Telegram
// instances running, Windows routes the link to the registered handler — to
// target a specific instance, copy the link and open it inside that window.
func (s *SystemService) OpenProxyLink(proxyID int64) (string, error) {
	link, err := s.app.Proxy.GenerateProxyDeepLink(proxyID)
	if err != nil {
		return "", err
	}
	s.app.Audit.LogAction("proxy.open_link", "proxy", proxyID, "")
	if err := platform.OpenURL(link); err != nil {
		return link, fmt.Errorf("could not open link: %w", err)
	}
	return link, nil
}

// OpenProxyLinkForProfile resolves the profile's assigned proxy and opens
// its deep link (used right after launching a profile).
func (s *SystemService) OpenProxyLinkForProfile(profileID int64) (string, error) {
	p, err := s.app.Profile.GetProfile(profileID)
	if err != nil {
		return "", err
	}
	if p.ProxyID == nil {
		return "", fmt.Errorf("profile %s has no proxy assigned", p.Code)
	}
	return s.OpenProxyLink(*p.ProxyID)
}

// AppInfo describes runtime facts for the Settings/About UI.
type AppInfo struct {
	Version                   string `json:"version"`
	SecretProtectionAvailable bool   `json:"secretProtectionAvailable"`
	DetectedTelegramExe       string `json:"detectedTelegramExe"`
}

func (s *SystemService) GetAppInfo() AppInfo {
	return AppInfo{
		Version:                   config.AppVersion,
		SecretProtectionAvailable: platform.SecretProtectionAvailable(),
		DetectedTelegramExe:       config.DetectTelegramExe(),
	}
}
