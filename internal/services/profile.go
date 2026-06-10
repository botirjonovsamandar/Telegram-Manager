package services

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"

	"tgmanager/internal/models"
	"tgmanager/internal/utils"
)

// ProfileService manages profile metadata and storage folders.
type ProfileService struct {
	db       *sql.DB
	settings *SettingsService
	tdata    *TDataService
	launch   *LaunchService
	backup   *BackupService // set via SetBackupService (wiring order)
	audit    *AuditLogService
	emit     func(event string, data ...any)
}

func NewProfileService(db *sql.DB, settings *SettingsService, tdata *TDataService,
	launch *LaunchService, audit *AuditLogService, emit func(string, ...any)) *ProfileService {
	return &ProfileService{db: db, settings: settings, tdata: tdata, launch: launch, audit: audit, emit: emit}
}

// SetBackupService completes wiring (BackupService itself needs launch checks).
func (s *ProfileService) SetBackupService(b *BackupService) { s.backup = b }

const profileColumns = `id, code, title, display_name, username, phone_mask, purpose, tags, status,
	provider_type, launchability, profile_path, tdata_path, session_file_path, telegram_exe_path,
	proxy_id, notes, is_favorite, created_at, updated_at, last_opened_at, last_backup_at,
	check_due_at, imported_at, source_note`

func scanProfile(row interface{ Scan(...any) error }) (models.Profile, error) {
	var p models.Profile
	var tags string
	var proxyID sql.NullInt64
	var fav int
	var created, updated string
	var lastOpened, lastBackup, checkDue, imported sql.NullString
	err := row.Scan(&p.ID, &p.Code, &p.Title, &p.DisplayName, &p.Username, &p.PhoneMask, &p.Purpose,
		&tags, &p.Status, &p.ProviderType, &p.Launchability, &p.ProfilePath, &p.TDataPath,
		&p.SessionFilePath, &p.TelegramExePath, &proxyID, &p.Notes, &fav, &created, &updated,
		&lastOpened, &lastBackup, &checkDue, &imported, &p.SourceNote)
	if err != nil {
		return p, err
	}
	p.Tags = tagsFromJSON(tags)
	p.ProxyID = nullInt64Ptr(proxyID)
	p.IsFavorite = fav != 0
	p.CreatedAt = parseTime(created)
	p.UpdatedAt = parseTime(updated)
	p.LastOpenedAt = nullTimePtr(lastOpened)
	p.LastBackupAt = nullTimePtr(lastBackup)
	p.CheckDueAt = nullTimePtr(checkDue)
	p.ImportedAt = nullTimePtr(imported)
	return p, nil
}

// getProfileRow is the package-level fetch used by several services.
func getProfileRow(db *sql.DB, id int64) (models.Profile, error) {
	row := db.QueryRow(`SELECT `+profileColumns+` FROM profiles WHERE id = ?`, id)
	p, err := scanProfile(row)
	if err == sql.ErrNoRows {
		return p, fmt.Errorf("profile %d not found", id)
	}
	return p, err
}

// maskPhone keeps the country code and last 2 digits: +79991234567 → +79*******67.
func maskPhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return ""
	}
	digits := 0
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	if digits <= 5 {
		return phone
	}
	var b strings.Builder
	seen := 0
	for _, r := range phone {
		if r < '0' || r > '9' {
			b.WriteRune(r)
			continue
		}
		seen++
		if seen <= 2 || seen > digits-2 {
			b.WriteRune(r)
		} else {
			b.WriteRune('*')
		}
	}
	return b.String()
}

func (s *ProfileService) nextCode() (string, error) {
	rows, err := s.db.Query(`SELECT code FROM profiles`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var codes []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return "", err
		}
		codes = append(codes, c)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return utils.NextProfileCode(codes), nil
}

// CreateProfileByPhoneInput mirrors the "Add by phone" form.
type CreateProfileByPhoneInput struct {
	Phone   string   `json:"phone"`
	Title   string   `json:"title"`
	Tags    []string `json:"tags"`
	ProxyID *int64   `json:"proxyId"`
	Notes   string   `json:"notes"`
}

// CreateProfileByPhoneDraft creates the profile folder and DB row. The user
// then logs in manually inside official Telegram Desktop; this app never
// touches codes or 2FA.
func (s *ProfileService) CreateProfileByPhoneDraft(in CreateProfileByPhoneInput) (models.Profile, error) {
	if strings.TrimSpace(in.Title) == "" {
		return models.Profile{}, fmt.Errorf("title is required")
	}
	st, err := s.settings.GetSettings()
	if err != nil {
		return models.Profile{}, err
	}
	code, err := s.nextCode()
	if err != nil {
		return models.Profile{}, err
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
	if err := utils.EnsureDir(profilePath); err != nil {
		return models.Profile{}, fmt.Errorf("cannot create profile folder: %w", err)
	}

	now := nowstr()
	var proxyID any
	if in.ProxyID != nil {
		proxyID = *in.ProxyID
	}
	res, err := s.db.Exec(
		`INSERT INTO profiles (code, title, phone_mask, tags, status, provider_type, launchability,
			profile_path, tdata_path, proxy_id, notes, created_at, updated_at, source_note)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		code, strings.TrimSpace(in.Title), maskPhone(in.Phone), tagsToJSON(in.Tags),
		models.StatusNeedsLogin, models.ProviderDesktopWorkdir, models.LaunchabilityNeedsLogin,
		profilePath, filepath.Join(profilePath, "tdata"), proxyID, in.Notes, now, now,
		"created by phone draft")
	if err != nil {
		return models.Profile{}, err
	}
	id, _ := res.LastInsertId()
	s.audit.LogAction("profile.create_by_phone", "profile", id, code)
	s.emit("profiles:changed")
	return s.GetProfile(id)
}

// ImportTDataInput mirrors the "Import TData" form.
type ImportTDataInput struct {
	SourcePath string   `json:"sourcePath"`
	Title      string   `json:"title"`
	Tags       []string `json:"tags"`
	ProxyID    *int64   `json:"proxyId"`
	Notes      string   `json:"notes"`
	// Mode: "link" (keep external), "copy" (copy into managed storage),
	// "move" (safety backup, then move into managed storage).
	Mode string `json:"mode"`
}

// ImportTDataProfile imports an existing Telegram Desktop profile folder.
// The tdata is treated as an opaque container: structure is checked by file
// names only, nothing is decrypted or read.
func (s *ProfileService) ImportTDataProfile(in ImportTDataInput) (models.Profile, error) {
	if strings.TrimSpace(in.Title) == "" {
		return models.Profile{}, fmt.Errorf("title is required")
	}
	switch in.Mode {
	case "link", "copy", "move":
	default:
		return models.Profile{}, fmt.Errorf("unknown import mode: %q", in.Mode)
	}
	v := s.tdata.ValidateTDataPath(in.SourcePath)
	if !v.Valid {
		return models.Profile{}, fmt.Errorf("not a valid Telegram Desktop profile: %s", v.Reason)
	}
	if err := s.tdata.PreventOverlappingPaths(v.Workdir, 0); err != nil {
		return models.Profile{}, err
	}

	st, err := s.settings.GetSettings()
	if err != nil {
		return models.Profile{}, err
	}
	code, err := s.nextCode()
	if err != nil {
		return models.Profile{}, err
	}

	now := nowstr()
	providerType := models.ProviderExternalTData
	profilePath := v.Workdir
	tdataPath := v.TDataPath
	sourceNote := fmt.Sprintf("imported (%s) from %s", in.Mode, v.TDataPath)

	if in.Mode == "copy" || in.Mode == "move" {
		providerType = models.ProviderImportedTData
		profilePath = filepath.Join(st.ProfilesRoot, code)
		tdataPath = filepath.Join(profilePath, "tdata")
		if err := s.tdata.PreventOverlappingPaths(profilePath, 0); err != nil {
			return models.Profile{}, err
		}
		if utils.DirExists(profilePath) {
			if empty, _ := utils.IsDirEmpty(profilePath); !empty {
				return models.Profile{}, fmt.Errorf("managed folder %q already exists and is not empty", profilePath)
			}
		}
		if err := utils.EnsureDir(profilePath); err != nil {
			return models.Profile{}, err
		}

		if in.Mode == "move" {
			// Safety backup of the source BEFORE moving anything.
			if s.backup == nil {
				return models.Profile{}, fmt.Errorf("backup service unavailable; cannot do a safe move")
			}
			if _, err := s.backup.backupFolder(code, in.Title, v.TDataPath, "pre-move safety backup"); err != nil {
				return models.Profile{}, fmt.Errorf("pre-move safety backup failed, move aborted: %w", err)
			}
			if err := utils.MoveDir(v.TDataPath, tdataPath); err != nil {
				return models.Profile{}, fmt.Errorf("move failed: %w", err)
			}
		} else {
			if err := utils.CopyDir(v.TDataPath, tdataPath); err != nil {
				return models.Profile{}, fmt.Errorf("copy failed: %w", err)
			}
		}
	}

	status := models.StatusNeedsLogin
	launchability := models.LaunchabilityNeedsLogin
	if v.LoggedIn {
		status = models.StatusActive
		launchability = models.LaunchabilityLaunchable
	}

	var proxyID any
	if in.ProxyID != nil {
		proxyID = *in.ProxyID
	}
	res, err := s.db.Exec(
		`INSERT INTO profiles (code, title, tags, status, provider_type, launchability,
			profile_path, tdata_path, proxy_id, notes, created_at, updated_at, imported_at, source_note)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		code, strings.TrimSpace(in.Title), tagsToJSON(in.Tags), status, providerType, launchability,
		profilePath, tdataPath, proxyID, in.Notes, now, now, now, sourceNote)
	if err != nil {
		return models.Profile{}, err
	}
	id, _ := res.LastInsertId()
	s.audit.LogAction("profile.import_tdata", "profile", id, sourceNote)
	s.emit("profiles:changed")
	_, _ = s.tdata.ScanProfileData(id)
	return s.GetProfile(id)
}

// UpdateProfileInput holds user-editable fields.
type UpdateProfileInput struct {
	Title           string   `json:"title"`
	DisplayName     string   `json:"displayName"`
	Username        string   `json:"username"`
	Phone           string   `json:"phone"` // re-masked if provided
	Purpose         string   `json:"purpose"`
	Tags            []string `json:"tags"`
	Status          string   `json:"status"`
	Notes           string   `json:"notes"`
	IsFavorite      bool     `json:"isFavorite"`
	TelegramExePath string   `json:"telegramExePath"`
}

func (s *ProfileService) UpdateProfile(id int64, in UpdateProfileInput) (models.Profile, error) {
	p, err := getProfileRow(s.db, id)
	if err != nil {
		return p, err
	}
	if strings.TrimSpace(in.Title) == "" {
		return p, fmt.Errorf("title is required")
	}
	switch in.Status {
	case models.StatusActive, models.StatusNeedsLogin, models.StatusArchived:
	default:
		return p, fmt.Errorf("unknown status: %q", in.Status)
	}
	if in.TelegramExePath != "" && !utils.FileExists(in.TelegramExePath) {
		return p, fmt.Errorf("Telegram.exe not found at %q", in.TelegramExePath)
	}
	phoneMask := p.PhoneMask
	if strings.TrimSpace(in.Phone) != "" {
		phoneMask = maskPhone(in.Phone)
	}
	_, err = s.db.Exec(
		`UPDATE profiles SET title = ?, display_name = ?, username = ?, phone_mask = ?, purpose = ?,
			tags = ?, status = ?, notes = ?, is_favorite = ?, telegram_exe_path = ?, updated_at = ?
		 WHERE id = ?`,
		strings.TrimSpace(in.Title), in.DisplayName, in.Username, phoneMask, in.Purpose,
		tagsToJSON(in.Tags), in.Status, in.Notes, boolToInt(in.IsFavorite), in.TelegramExePath,
		nowstr(), id)
	if err != nil {
		return p, err
	}
	s.audit.LogAction("profile.update", "profile", id, in.Title)
	s.emit("profiles:changed")
	return s.GetProfile(id)
}

// ArchiveProfile marks a profile archived (no data is touched).
func (s *ProfileService) ArchiveProfile(id int64) error {
	if s.launch.IsProfileRunning(id) {
		return fmt.Errorf("profile is running — close Telegram first")
	}
	_, err := s.db.Exec(`UPDATE profiles SET status = ?, updated_at = ? WHERE id = ?`,
		models.StatusArchived, nowstr(), id)
	if err != nil {
		return err
	}
	s.audit.LogAction("profile.archive", "profile", id, "")
	s.emit("profiles:changed")
	return nil
}

// UnarchiveProfile returns an archived profile to active state.
func (s *ProfileService) UnarchiveProfile(id int64) error {
	_, err := s.db.Exec(`UPDATE profiles SET status = ?, updated_at = ? WHERE id = ?`,
		models.StatusActive, nowstr(), id)
	if err != nil {
		return err
	}
	s.audit.LogAction("profile.unarchive", "profile", id, "")
	s.emit("profiles:changed")
	return nil
}

// DeleteProfileMetadataOnly removes the DB record. Files on disk (workdir,
// tdata, backups) are intentionally NOT deleted.
func (s *ProfileService) DeleteProfileMetadataOnly(id int64) error {
	if s.launch.IsProfileRunning(id) {
		return fmt.Errorf("profile is running — close Telegram first")
	}
	p, err := getProfileRow(s.db, id)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM profiles WHERE id = ?`, id); err != nil {
		return err
	}
	s.audit.LogAction("profile.delete_metadata", "profile", id,
		fmt.Sprintf("%s — files left on disk at %s", p.Code, p.ProfilePath))
	s.emit("profiles:changed")
	return nil
}

func (s *ProfileService) GetProfile(id int64) (models.Profile, error) {
	p, err := getProfileRow(s.db, id)
	if err != nil {
		return p, err
	}
	s.decorate(&p)
	return p, nil
}

// ListProfiles returns all profiles with computed fields (running, proxy
// name, refreshed launchability).
func (s *ProfileService) ListProfiles() ([]models.Profile, error) {
	rows, err := s.db.Query(`SELECT ` + profileColumns + ` FROM profiles ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	profiles := []models.Profile{}
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	proxyNames := s.proxyNames()
	running := s.launch.RunningProfiles()
	for i := range profiles {
		s.decorateWith(&profiles[i], proxyNames, running)
	}
	return profiles, nil
}

// SearchProfiles filters by free text (code, title, username, phone mask,
// notes, tags), a tag, and/or status.
func (s *ProfileService) SearchProfiles(query, tag, status string) ([]models.Profile, error) {
	all, err := s.ListProfiles()
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	out := []models.Profile{}
	for _, p := range all {
		if status != "" && p.Status != status {
			continue
		}
		if tag != "" && !containsFold(p.Tags, tag) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(strings.Join(append([]string{
				p.Code, p.Title, p.DisplayName, p.Username, p.PhoneMask, p.Notes, p.Purpose,
			}, p.Tags...), " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, p)
	}
	return out, nil
}

func containsFold(list []string, v string) bool {
	for _, s := range list {
		if strings.EqualFold(s, v) {
			return true
		}
	}
	return false
}

// AssignTags replaces the tag list of the given profiles.
func (s *ProfileService) AssignTags(profileIDs []int64, tags []string) error {
	for _, id := range profileIDs {
		if _, err := s.db.Exec(`UPDATE profiles SET tags = ?, updated_at = ? WHERE id = ?`,
			tagsToJSON(tags), nowstr(), id); err != nil {
			return err
		}
	}
	s.audit.LogAction("profile.assign_tags", "profile", 0,
		fmt.Sprintf("%d profiles ← %s", len(profileIDs), strings.Join(tags, ",")))
	s.emit("profiles:changed")
	return nil
}

// AssignProxy sets (or clears, when proxyID is nil) the proxy of profiles.
func (s *ProfileService) AssignProxy(profileIDs []int64, proxyID *int64) error {
	var val any
	if proxyID != nil {
		var exists int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM proxies WHERE id = ?`, *proxyID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return fmt.Errorf("proxy %d not found", *proxyID)
		}
		val = *proxyID
	}
	for _, id := range profileIDs {
		if _, err := s.db.Exec(`UPDATE profiles SET proxy_id = ?, updated_at = ? WHERE id = ?`,
			val, nowstr(), id); err != nil {
			return err
		}
	}
	s.audit.LogAction("profile.assign_proxy", "profile", 0, fmt.Sprintf("%d profiles", len(profileIDs)))
	s.emit("profiles:changed")
	return nil
}

// ListTags returns all distinct tags in use.
func (s *ProfileService) ListTags() ([]string, error) {
	rows, err := s.db.Query(`SELECT tags FROM profiles`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]string{}
	for rows.Next() {
		var tj string
		if err := rows.Scan(&tj); err != nil {
			return nil, err
		}
		for _, t := range tagsFromJSON(tj) {
			key := strings.ToLower(t)
			if _, ok := seen[key]; !ok {
				seen[key] = t
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(seen))
	for _, t := range seen {
		out = append(out, t)
	}
	sortStrings(out)
	return out, nil
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && strings.ToLower(s[j]) < strings.ToLower(s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func (s *ProfileService) proxyNames() map[int64]string {
	names := map[int64]string{}
	rows, err := s.db.Query(`SELECT id, name FROM proxies`)
	if err != nil {
		return names
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if rows.Scan(&id, &name) == nil {
			names[id] = name
		}
	}
	return names
}

func (s *ProfileService) decorate(p *models.Profile) {
	s.decorateWith(p, s.proxyNames(), s.launch.RunningProfiles())
}

func (s *ProfileService) decorateWith(p *models.Profile, proxyNames map[int64]string, running map[int64]int) {
	proxyMissing := false
	if p.ProxyID != nil {
		if name, ok := proxyNames[*p.ProxyID]; ok {
			p.ProxyName = name
		} else {
			proxyMissing = true
		}
	}
	p.Launchability = s.launch.ValidateLaunchability(*p, proxyMissing)
	if pid, ok := running[p.ID]; ok {
		p.Running = true
		p.PID = pid
	}
	// Keep stored launchability roughly in sync for dashboards (best effort).
	_, _ = s.db.Exec(`UPDATE profiles SET launchability = ? WHERE id = ? AND launchability != ?`,
		p.Launchability, p.ID, p.Launchability)
}

// RefreshLaunchability recomputes and persists launchability for all
// profiles (used after settings changes).
func (s *ProfileService) RefreshLaunchability() error {
	_, err := s.ListProfiles()
	return err
}
