package services

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"tgmanager/internal/models"
	"tgmanager/internal/utils"
)

// TDataService treats tdata strictly as an opaque container: it validates
// structure by file NAMES only, scans metadata (sizes, dates), copies/moves
// whole folders and generates checksum manifests. It never reads file
// contents of tdata, never decrypts anything and never extracts keys.
type TDataService struct {
	db    *sql.DB
	audit *AuditLogService
}

func NewTDataService(db *sql.DB, audit *AuditLogService) *TDataService {
	return &TDataService{db: db, audit: audit}
}

// TDataValidation is the result of inspecting a user-selected folder.
type TDataValidation struct {
	Valid       bool   `json:"valid"`
	Workdir     string `json:"workdir"`   // folder to pass to Telegram.exe -workdir
	TDataPath   string `json:"tdataPath"` // the tdata folder itself
	Reason      string `json:"reason"`
	LoggedIn    bool   `json:"loggedIn"` // heuristic: account data folders present
	SizeBytes   int64  `json:"sizeBytes"`
	FileCount   int64  `json:"fileCount"`
}

// Telegram Desktop account data folders look like 16 uppercase hex chars
// (e.g. D877F783D5D3EF8C), possibly with a numeric suffix for accounts 2/3.
var tdataAccountDirRe = regexp.MustCompile(`^[A-F0-9]{16}[a-z0-9]*$`)

// looksLikeTData decides by entry NAMES whether dir is a Telegram Desktop
// tdata folder. Contents are never read.
func looksLikeTData(dir string) (isTData, hasAccountData bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, false
	}
	markers := 0
	for _, e := range entries {
		name := e.Name()
		switch {
		case strings.HasPrefix(name, "key_data"): // key_datas / key_data
			markers += 2
		case name == "settingss" || name == "settings0" || name == "settings1":
			markers++
		case name == "usertag" || name == "shortcuts-default.json" || name == "shortcuts-custom.json":
			markers++
		case e.IsDir() && tdataAccountDirRe.MatchString(name):
			markers++
			hasAccountData = true
		case strings.HasSuffix(name, "s") && len(name) == 17 && tdataAccountDirRe.MatchString(strings.TrimSuffix(name, "s")):
			markers++
		}
	}
	return markers >= 1, hasAccountData
}

// ValidateTDataPath accepts either a workdir (containing a tdata subfolder)
// or a tdata folder itself, and normalizes to (workdir, tdataPath).
func (s *TDataService) ValidateTDataPath(path string) TDataValidation {
	v := TDataValidation{}
	norm, err := utils.NormalizePath(path)
	if err != nil {
		v.Reason = err.Error()
		return v
	}
	if !utils.DirExists(norm) {
		v.Reason = fmt.Sprintf("Folder does not exist: %s", norm)
		return v
	}

	// Case 1: user selected a workdir containing tdata/
	inner := filepath.Join(norm, "tdata")
	if utils.DirExists(inner) {
		if ok, logged := looksLikeTData(inner); ok {
			v.Valid = true
			v.Workdir = norm
			v.TDataPath = inner
			v.LoggedIn = logged
		} else {
			v.Reason = "Folder contains a 'tdata' subfolder, but it does not look like Telegram Desktop data"
			return v
		}
	} else if ok, logged := looksLikeTData(norm); ok {
		// Case 2: user selected the tdata folder itself
		v.Valid = true
		v.Workdir = filepath.Dir(norm)
		v.TDataPath = norm
		v.LoggedIn = logged
	} else {
		v.Reason = "This folder does not look like a Telegram Desktop profile (no tdata structure found)"
		return v
	}

	if stats, err := utils.ScanDir(v.TDataPath); err == nil {
		v.SizeBytes = stats.SizeBytes
		v.FileCount = stats.FileCount
	}
	return v
}

// PreventOverlappingPaths returns an error if candidate overlaps any path
// already used by another profile (equal, nested either way).
func (s *TDataService) PreventOverlappingPaths(candidate string, excludeProfileID int64) error {
	norm, err := utils.NormalizePath(candidate)
	if err != nil {
		return err
	}
	rows, err := s.db.Query(`SELECT id, code, profile_path, tdata_path FROM profiles WHERE id != ?`, excludeProfileID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var code, profilePath, tdataPath string
		if err := rows.Scan(&id, &code, &profilePath, &tdataPath); err != nil {
			return err
		}
		for _, p := range []string{profilePath, tdataPath} {
			if p == "" {
				continue
			}
			if utils.PathsOverlap(norm, p) {
				return fmt.Errorf("path %q overlaps storage of profile %s (%q)", norm, code, p)
			}
		}
	}
	return rows.Err()
}

// ScanProfileData records a metadata-only scan of the profile's tdata.
func (s *TDataService) ScanProfileData(profileID int64) (models.TDataScan, error) {
	var code, profilePath, tdataPath string
	err := s.db.QueryRow(`SELECT code, profile_path, tdata_path FROM profiles WHERE id = ?`, profileID).
		Scan(&code, &profilePath, &tdataPath)
	if err == sql.ErrNoRows {
		return models.TDataScan{}, fmt.Errorf("profile %d not found", profileID)
	}
	if err != nil {
		return models.TDataScan{}, err
	}

	scan := models.TDataScan{ProfileID: profileID, ScannedAt: time.Now(), Path: tdataPath}
	if tdataPath == "" {
		scan.Status = "no_tdata_path"
		scan.WarningMessage = "Profile has no tdata path (session-file or draft profile)."
	} else if !utils.DirExists(tdataPath) {
		scan.Status = "missing"
		scan.WarningMessage = "tdata folder not found on disk."
	} else {
		stats, serr := utils.ScanDir(tdataPath)
		if serr != nil {
			scan.Status = "error"
			scan.WarningMessage = serr.Error()
		} else {
			scan.Exists = true
			scan.SizeBytes = stats.SizeBytes
			scan.FileCount = stats.FileCount
			if !stats.LastModified.IsZero() {
				lm := stats.LastModified
				scan.LastModifiedAt = &lm
			}
			scan.Status = "ok"
		}
	}

	var lastMod any
	if scan.LastModifiedAt != nil {
		lastMod = tstr(*scan.LastModifiedAt)
	}
	res, err := s.db.Exec(
		`INSERT INTO tdata_scans (profile_id, scanned_at, path, exists_flag, size_bytes, file_count, last_modified_at, status, warning_message)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		profileID, tstr(scan.ScannedAt), scan.Path, boolToInt(scan.Exists), scan.SizeBytes, scan.FileCount,
		lastMod, scan.Status, scan.WarningMessage)
	if err != nil {
		return scan, err
	}
	scan.ID, _ = res.LastInsertId()
	return scan, nil
}

// LatestScan returns the most recent scan for a profile, if any.
func (s *TDataService) LatestScan(profileID int64) (*models.TDataScan, error) {
	row := s.db.QueryRow(
		`SELECT id, profile_id, scanned_at, path, exists_flag, size_bytes, file_count, last_modified_at, status, warning_message
		 FROM tdata_scans WHERE profile_id = ? ORDER BY id DESC LIMIT 1`, profileID)
	var scan models.TDataScan
	var scanned string
	var lastMod sql.NullString
	var existsInt int
	err := row.Scan(&scan.ID, &scan.ProfileID, &scanned, &scan.Path, &existsInt, &scan.SizeBytes,
		&scan.FileCount, &lastMod, &scan.Status, &scan.WarningMessage)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	scan.ScannedAt = parseTime(scanned)
	scan.Exists = existsInt != 0
	scan.LastModifiedAt = nullTimePtr(lastMod)
	return &scan, nil
}

// GenerateChecksumManifest produces a checksum manifest of the profile's
// tdata folder and returns it to the caller (nothing is written into the
// tdata folder itself).
func (s *TDataService) GenerateChecksumManifest(profileID int64) (models.ChecksumManifest, error) {
	var tdataPath string
	err := s.db.QueryRow(`SELECT tdata_path FROM profiles WHERE id = ?`, profileID).Scan(&tdataPath)
	if err == sql.ErrNoRows {
		return models.ChecksumManifest{}, fmt.Errorf("profile %d not found", profileID)
	}
	if err != nil {
		return models.ChecksumManifest{}, err
	}
	if tdataPath == "" || !utils.DirExists(tdataPath) {
		return models.ChecksumManifest{}, fmt.Errorf("profile has no tdata folder on disk")
	}
	s.audit.LogAction("tdata.manifest", "profile", profileID, tdataPath)
	return utils.GenerateChecksumManifest(tdataPath)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
