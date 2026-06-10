package services

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"tgmanager/internal/models"
	"tgmanager/internal/utils"
)

// SessionFileService imports session FILES THE USER OWNS as inventory
// artifacts. Telegram Desktop cannot open third-party session files
// (Telethon/Pyrogram .session etc.), so imported files are stored in
// managed storage and marked "not launchable via Telegram Desktop".
//
// Hard boundaries (by design, not TODOs):
//   - no session stealing, no importing sessions you don't own
//   - no secret/key extraction from the file
//   - no tdata<->session conversion
//   - no login automation
//
// A future TDLibProvider may make some formats usable through official
// TDLib; the provider abstraction reserves room for that.
type SessionFileService struct {
	db       *sql.DB
	settings *SettingsService
	tdata    *TDataService
	audit    *AuditLogService
	emit     func(event string, data ...any)
}

func NewSessionFileService(db *sql.DB, settings *SettingsService, tdata *TDataService,
	audit *AuditLogService, emit func(string, ...any)) *SessionFileService {
	return &SessionFileService{db: db, settings: settings, tdata: tdata, audit: audit, emit: emit}
}

// SessionFormatInfo describes what we can tell about a session file without
// reading its secrets.
type SessionFormatInfo struct {
	Format       string `json:"format"` // telethon_pyrogram_sqlite | tdlib_binlog | unknown
	Description  string `json:"description"`
	Launchable   bool   `json:"launchable"` // via Telegram Desktop — always false today
	SizeBytes    int64  `json:"sizeBytes"`
}

// ValidateKnownSessionFormat inspects only the file header/extension to
// guess the format. It never parses keys or contents.
func (s *SessionFileService) ValidateKnownSessionFormat(path string) (SessionFormatInfo, error) {
	info := SessionFormatInfo{Format: "unknown", Description: "Unknown format. Stored as an artifact only."}
	st, err := os.Stat(path)
	if err != nil {
		return info, fmt.Errorf("file not accessible: %w", err)
	}
	if st.IsDir() {
		return info, fmt.Errorf("expected a file, got a folder (use Import TData for folders)")
	}
	info.SizeBytes = st.Size()

	f, err := os.Open(path)
	if err != nil {
		return info, err
	}
	defer f.Close()
	header := make([]byte, 16)
	n, _ := f.Read(header)
	headerStr := string(header[:n])

	ext := strings.ToLower(filepath.Ext(path))
	switch {
	case strings.HasPrefix(headerStr, "SQLite format 3"):
		info.Format = "telethon_pyrogram_sqlite"
		info.Description = "SQLite-based session (Telethon/Pyrogram style). Telegram Desktop cannot open this format; stored as a managed artifact."
	case ext == ".session":
		info.Format = "unknown_session"
		info.Description = "Session file with unrecognized contents. Stored as a managed artifact."
	case ext == ".binlog" || filepath.Base(path) == "td.binlog":
		info.Format = "tdlib_binlog"
		info.Description = "Looks like a TDLib binlog. Not launchable via Telegram Desktop; a future TDLib provider may support it."
	}
	info.Launchable = false // Telegram Desktop cannot open any of these
	return info, nil
}

// ImportSessionFileInput mirrors the "Import Session File" form.
type ImportSessionFileInput struct {
	SourcePath string   `json:"sourcePath"`
	Title      string   `json:"title"`
	Tags       []string `json:"tags"`
	Notes      string   `json:"notes"`
}

// ImportSessionFileMetadata copies the file into managed storage and creates
// an inventory profile with launchability = not_supported.
func (s *SessionFileService) ImportSessionFileMetadata(in ImportSessionFileInput) (models.Profile, error) {
	if strings.TrimSpace(in.Title) == "" {
		return models.Profile{}, fmt.Errorf("title is required")
	}
	fmtInfo, err := s.ValidateKnownSessionFormat(in.SourcePath)
	if err != nil {
		return models.Profile{}, err
	}

	st, err := s.settings.GetSettings()
	if err != nil {
		return models.Profile{}, err
	}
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

	profilePath := filepath.Join(st.ProfilesRoot, code)
	if err := s.tdata.PreventOverlappingPaths(profilePath, 0); err != nil {
		return models.Profile{}, err
	}
	sessionDir := filepath.Join(profilePath, "session")
	if err := utils.EnsureDir(sessionDir); err != nil {
		return models.Profile{}, err
	}
	dst := filepath.Join(sessionDir, filepath.Base(in.SourcePath))
	if err := copySingleFile(in.SourcePath, dst); err != nil {
		return models.Profile{}, fmt.Errorf("could not copy session file into managed storage: %w", err)
	}

	now := nowstr()
	notes := in.Notes
	res, err := s.db.Exec(
		`INSERT INTO profiles (code, title, tags, status, provider_type, launchability,
			profile_path, session_file_path, notes, created_at, updated_at, imported_at, source_note)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		code, strings.TrimSpace(in.Title), tagsToJSON(in.Tags), models.StatusNeedsLogin,
		models.ProviderSessionFile, models.LaunchabilityNotSupported,
		profilePath, dst, notes, now, now, now,
		fmt.Sprintf("session file imported from %s (format: %s)", in.SourcePath, fmtInfo.Format))
	if err != nil {
		return models.Profile{}, err
	}
	id, _ := res.LastInsertId()
	s.audit.LogAction("profile.import_session_file", "profile", id, fmtInfo.Format)
	s.emit("profiles:changed")
	return getProfileRow(s.db, id)
}

// MarkNotLaunchableIfUnsupported re-checks a session-file profile and
// ensures its launchability stays not_supported (API kept for spec parity).
func (s *SessionFileService) MarkNotLaunchableIfUnsupported(profileID int64) error {
	p, err := getProfileRow(s.db, profileID)
	if err != nil {
		return err
	}
	if p.ProviderType != models.ProviderSessionFile {
		return nil
	}
	_, err = s.db.Exec(`UPDATE profiles SET launchability = ?, updated_at = ? WHERE id = ?`,
		models.LaunchabilityNotSupported, nowstr(), profileID)
	return err
}

// ListSessionFileProfiles returns inventory profiles backed by session files.
func (s *SessionFileService) ListSessionFileProfiles() ([]models.Profile, error) {
	rows, err := s.db.Query(`SELECT `+profileColumns+` FROM profiles WHERE provider_type = ? ORDER BY code`,
		models.ProviderSessionFile)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Profile{}
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func copySingleFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}
