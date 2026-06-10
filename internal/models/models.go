// Package models defines the data structures shared between the database
// layer, services and the frontend (via Wails JSON bindings).
package models

import "time"

// Provider types — how a profile's Telegram data is stored / launched.
const (
	ProviderDesktopWorkdir = "desktop_workdir" // created by this app, launched via Telegram.exe -workdir
	ProviderImportedTData  = "imported_tdata"  // tdata copied/moved into managed storage
	ProviderExternalTData  = "external_tdata"  // tdata linked at an external path (not managed)
	ProviderSessionFile    = "session_file"    // session file stored as inventory artifact (not launchable via Telegram Desktop)
	ProviderTDLibProfile   = "tdlib_profile"   // reserved for a future official-TDLib provider
)

// Launchability — whether the profile can be opened with Telegram Desktop right now.
const (
	LaunchabilityLaunchable   = "launchable"
	LaunchabilityNeedsLogin   = "needs_login"
	LaunchabilityNotSupported = "not_supported"
	LaunchabilityBrokenPath   = "broken_path"
	LaunchabilityProxyMissing = "proxy_missing"
)

// Profile statuses (user-managed lifecycle).
const (
	StatusActive     = "active"
	StatusNeedsLogin = "needs_login"
	StatusArchived   = "archived"
)

// Proxy types.
const (
	ProxyTypeSOCKS5  = "socks5"
	ProxyTypeMTProto = "mtproto"
	ProxyTypeHTTP    = "http" // metadata only: Telegram Desktop has no deep link / CLI flag for HTTP proxies
)

// Proxy statuses.
const (
	ProxyStatusActive   = "active"
	ProxyStatusDisabled = "disabled"
	ProxyStatusFailed   = "failed"
)

// Launch results.
const (
	LaunchResultOK     = "ok"
	LaunchResultFailed = "failed"
)

type Profile struct {
	ID              int64      `json:"id"`
	Code            string     `json:"code"`
	Title           string     `json:"title"`
	DisplayName     string     `json:"displayName"`
	Username        string     `json:"username"`
	PhoneMask       string     `json:"phoneMask"`
	Purpose         string     `json:"purpose"`
	Tags            []string   `json:"tags"`
	Status          string     `json:"status"`
	ProviderType    string     `json:"providerType"`
	Launchability   string     `json:"launchability"`
	ProfilePath     string     `json:"profilePath"`
	TDataPath       string     `json:"tdataPath"`
	SessionFilePath string     `json:"sessionFilePath"`
	TelegramExePath string     `json:"telegramExePath"`
	ProxyID         *int64     `json:"proxyId"`
	Notes           string     `json:"notes"`
	IsFavorite      bool       `json:"isFavorite"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	LastOpenedAt    *time.Time `json:"lastOpenedAt"`
	LastBackupAt    *time.Time `json:"lastBackupAt"`
	CheckDueAt      *time.Time `json:"checkDueAt"`
	ImportedAt      *time.Time `json:"importedAt"`
	SourceNote      string     `json:"sourceNote"`

	// Computed fields (not stored).
	ProxyName string `json:"proxyName"`
	Running   bool   `json:"running"`
	PID       int    `json:"pid"`
}

type Proxy struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Type          string     `json:"type"`
	Host          string     `json:"host"`
	Port          int        `json:"port"`
	Username      string     `json:"username"`
	// Password / Secret are returned to the UI only as presence flags; raw
	// values live encrypted in the DB (DPAPI on Windows).
	HasPassword   bool       `json:"hasPassword"`
	HasSecret     bool       `json:"hasSecret"`
	Country       string     `json:"country"`
	City          string     `json:"city"`
	Provider      string     `json:"provider"`
	Status        string     `json:"status"`
	LastCheckedAt *time.Time `json:"lastCheckedAt"`
	Notes         string     `json:"notes"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`

	AssignedProfilesCount int `json:"assignedProfilesCount"`
}

// ProxyInput is what the UI sends when creating/updating a proxy.
// Password/Secret are write-only: empty string means "keep existing".
type ProxyInput struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Secret   string `json:"secret"`
	Country  string `json:"country"`
	City     string `json:"city"`
	Provider string `json:"provider"`
	Status   string `json:"status"`
	Notes    string `json:"notes"`
}

type LaunchHistory struct {
	ID           int64      `json:"id"`
	ProfileID    int64      `json:"profileId"`
	ProfileCode  string     `json:"profileCode"`
	ProfileTitle string     `json:"profileTitle"`
	LaunchedAt   time.Time  `json:"launchedAt"`
	ClosedAt     *time.Time `json:"closedAt"`
	ProcessID    *int64     `json:"processId"`
	Workdir      string     `json:"workdir"`
	ProxyID      *int64     `json:"proxyId"`
	Result       string     `json:"result"`
	ErrorMessage string     `json:"errorMessage"`
}

type Backup struct {
	ID           int64     `json:"id"`
	ProfileID    int64     `json:"profileId"`
	ProfileCode  string    `json:"profileCode"`
	ProfileTitle string    `json:"profileTitle"`
	BackupPath   string    `json:"backupPath"`
	ManifestPath string    `json:"manifestPath"`
	SizeBytes    int64     `json:"sizeBytes"`
	FilesCount   int64     `json:"filesCount"`
	Encrypted    bool      `json:"encrypted"`
	CreatedAt    time.Time `json:"createdAt"`
	Status       string    `json:"status"`
	ErrorMessage string    `json:"errorMessage"`
}

type TDataScan struct {
	ID             int64      `json:"id"`
	ProfileID      int64      `json:"profileId"`
	ScannedAt      time.Time  `json:"scannedAt"`
	Path           string     `json:"path"`
	Exists         bool       `json:"exists"`
	SizeBytes      int64      `json:"sizeBytes"`
	FileCount      int64      `json:"fileCount"`
	LastModifiedAt *time.Time `json:"lastModifiedAt"`
	Status         string     `json:"status"`
	WarningMessage string     `json:"warningMessage"`
}

type AuditLog struct {
	ID         int64     `json:"id"`
	Action     string    `json:"action"`
	EntityType string    `json:"entityType"`
	EntityID   int64     `json:"entityId"`
	Details    string    `json:"details"`
	CreatedAt  time.Time `json:"createdAt"`
}

// Settings is the typed view over the key/value settings table.
type Settings struct {
	TelegramExePath       string `json:"telegramExePath"`
	ProfilesRoot          string `json:"profilesRoot"`
	BackupsRoot           string `json:"backupsRoot"`
	DatabasePath          string `json:"databasePath"` // informational; changing requires restart
	MaxConcurrentLaunches int    `json:"maxConcurrentLaunches"`
	LaunchDelayMs         int    `json:"launchDelayMs"`
	LaunchBatchSize       int    `json:"launchBatchSize"`
	Theme                 string `json:"theme"` // dark | light | system
	BackupWarnDays        int    `json:"backupWarnDays"`
	ConfirmDangerous      bool   `json:"confirmDangerous"`
	HideFullPaths         bool   `json:"hideFullPaths"`
	EncryptBackups        bool   `json:"encryptBackups"`
}

// DashboardStats powers the Dashboard page.
type DashboardStats struct {
	TotalProfiles  int             `json:"totalProfiles"`
	Active         int             `json:"active"`
	NeedsLogin     int             `json:"needsLogin"`
	Archived       int             `json:"archived"`
	Running        int             `json:"running"`
	NoBackup       int             `json:"noBackup"`
	BackupOutdated int             `json:"backupOutdated"`
	ProxyFailed    int             `json:"proxyFailed"`
	TotalProxies   int             `json:"totalProxies"`
	RecentLaunches []LaunchHistory `json:"recentLaunches"`
	RecentBackups  []Backup        `json:"recentBackups"`
}

// ChecksumManifest is written next to every backup archive.
type ChecksumManifest struct {
	GeneratedAt time.Time           `json:"generatedAt"`
	TotalFiles  int64               `json:"totalFiles"`
	TotalSize   int64               `json:"totalSize"`
	Files       []ChecksumFileEntry `json:"files"`
}

type ChecksumFileEntry struct {
	Path   string `json:"path"` // relative, forward slashes
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// BackupMetadata is the sidecar JSON written next to every backup archive.
type BackupMetadata struct {
	ProfileCode string    `json:"profileCode"`
	Title       string    `json:"title"`
	SourcePath  string    `json:"sourcePath"`
	CreatedAt   time.Time `json:"createdAt"`
	SizeBytes   int64     `json:"sizeBytes"`
	FilesCount  int64     `json:"filesCount"`
	AppVersion  string    `json:"appVersion"`
	Encrypted   bool      `json:"encrypted"`
	Warning     string    `json:"warning"`
}
