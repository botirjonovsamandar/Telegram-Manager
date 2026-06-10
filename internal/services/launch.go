package services

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"time"

	"tgmanager/internal/models"
	"tgmanager/internal/platform"
	"tgmanager/internal/utils"
)

// LaunchService starts official Telegram Desktop instances with isolated
// profile folders via `Telegram.exe -workdir "<profile_path>"`, tracks which
// profiles are running and records launch history. It never automates
// anything inside Telegram itself.
type LaunchService struct {
	db       *sql.DB
	settings *SettingsService
	audit    *AuditLogService
	emit     func(event string, data ...any)

	mu      sync.Mutex
	running map[int64]*runningProfile

	batchMu     sync.Mutex
	batchActive bool
}

type runningProfile struct {
	PID       int
	HistoryID int64
	StartedAt time.Time
}

func NewLaunchService(db *sql.DB, settings *SettingsService, audit *AuditLogService, emit func(string, ...any)) *LaunchService {
	return &LaunchService{
		db:       db,
		settings: settings,
		audit:    audit,
		emit:     emit,
		running:  map[int64]*runningProfile{},
	}
}

// BuildTelegramLaunchCommand returns the argv for launching Telegram Desktop
// with an isolated workdir plus a human-readable command line for display.
// exec.Command quotes each argument itself, so argv entries are unquoted.
func BuildTelegramLaunchCommand(exePath, workdir string) (argv []string, display string, err error) {
	exePath = strings.TrimSpace(exePath)
	workdir = strings.TrimSpace(workdir)
	if exePath == "" {
		return nil, "", fmt.Errorf("Telegram.exe path is not configured (Settings → Telegram.exe path)")
	}
	if workdir == "" {
		return nil, "", fmt.Errorf("profile folder path is empty")
	}
	normWorkdir, err := utils.NormalizePath(workdir)
	if err != nil {
		return nil, "", err
	}
	argv = []string{"-workdir", normWorkdir}
	display = fmt.Sprintf(`"%s" -workdir "%s"`, exePath, normWorkdir)
	return argv, display, nil
}

// resolveExe picks the per-profile Telegram.exe override or the global one.
func (s *LaunchService) resolveExe(p models.Profile) (string, error) {
	exe := p.TelegramExePath
	if exe == "" {
		st, err := s.settings.GetSettings()
		if err != nil {
			return "", err
		}
		exe = st.TelegramExePath
	}
	if exe == "" {
		return "", fmt.Errorf("Telegram.exe not found. Set the path in Settings (usually %%APPDATA%%\\Telegram Desktop\\Telegram.exe)")
	}
	if !utils.FileExists(exe) {
		return "", fmt.Errorf("Telegram.exe not found at %q. Fix the path in Settings", exe)
	}
	return exe, nil
}

// ValidateLaunchability computes the launchability state for a profile.
func (s *LaunchService) ValidateLaunchability(p models.Profile, proxyMissing bool) string {
	switch p.ProviderType {
	case models.ProviderSessionFile, models.ProviderTDLibProfile:
		return models.LaunchabilityNotSupported
	}
	if p.ProfilePath == "" || !utils.DirExists(p.ProfilePath) {
		return models.LaunchabilityBrokenPath
	}
	if proxyMissing {
		return models.LaunchabilityProxyMissing
	}
	if p.TDataPath == "" || !utils.DirExists(p.TDataPath) {
		return models.LaunchabilityNeedsLogin
	}
	return models.LaunchabilityLaunchable
}

// IsProfileRunning reports whether this app launched the profile and the
// process is still alive.
func (s *LaunchService) IsProfileRunning(profileID int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	rp, ok := s.running[profileID]
	if !ok {
		return false
	}
	if !platform.ProcessAlive(rp.PID) {
		delete(s.running, profileID)
		return false
	}
	return true
}

// RunningProfiles returns profileID -> PID for all tracked live processes.
func (s *LaunchService) RunningProfiles() map[int64]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int64]int{}
	for id, rp := range s.running {
		if platform.ProcessAlive(rp.PID) {
			out[id] = rp.PID
		} else {
			delete(s.running, id)
		}
	}
	return out
}

// LaunchResult is returned to the UI for each launch attempt.
type LaunchResult struct {
	ProfileID int64  `json:"profileId"`
	Code      string `json:"code"`
	Title     string `json:"title"`
	OK        bool   `json:"ok"`
	PID       int    `json:"pid"`
	Error     string `json:"error"`
	ProxyLink string `json:"proxyLink"` // deep link to apply the assigned proxy, if any
}

// LaunchProfile starts Telegram Desktop for one profile.
// withProxyLink: also generate the proxy deep link so the UI can offer
// "open proxy link" after launch (the user confirms inside Telegram).
func (s *LaunchService) LaunchProfile(profileID int64, withProxyLink bool) (LaunchResult, error) {
	res, err := s.launchOne(profileID, withProxyLink)
	if err != nil {
		res.Error = err.Error()
		return res, err
	}
	return res, nil
}

func (s *LaunchService) launchOne(profileID int64, withProxyLink bool) (LaunchResult, error) {
	p, err := getProfileRow(s.db, profileID)
	if err != nil {
		return LaunchResult{ProfileID: profileID}, err
	}
	result := LaunchResult{ProfileID: p.ID, Code: p.Code, Title: p.Title}

	if s.IsProfileRunning(p.ID) {
		return result, fmt.Errorf("profile %s is already running — refusing to start a second instance", p.Code)
	}
	switch p.ProviderType {
	case models.ProviderSessionFile:
		return result, fmt.Errorf("profile %s is a session-file artifact and cannot be opened with Telegram Desktop", p.Code)
	case models.ProviderTDLibProfile:
		return result, fmt.Errorf("profile %s is a TDLib profile; the TDLib provider is not available in this version", p.Code)
	}
	if p.ProfilePath == "" || !utils.DirExists(p.ProfilePath) {
		return result, fmt.Errorf("profile folder not found: %q. Fix the path in profile settings", p.ProfilePath)
	}

	exe, err := s.resolveExe(p)
	if err != nil {
		s.recordLaunch(p, nil, "", models.LaunchResultFailed, err.Error())
		return result, err
	}
	argv, display, err := BuildTelegramLaunchCommand(exe, p.ProfilePath)
	if err != nil {
		s.recordLaunch(p, nil, "", models.LaunchResultFailed, err.Error())
		return result, err
	}

	proc, err := platform.StartProcess(exe, argv...)
	if err != nil {
		s.recordLaunch(p, nil, p.ProfilePath, models.LaunchResultFailed, err.Error())
		return result, fmt.Errorf("failed to launch Telegram for %s: %v", p.Code, err)
	}

	pid := int64(proc.PID)
	historyID := s.recordLaunch(p, &pid, p.ProfilePath, models.LaunchResultOK, "")
	now := nowstr()
	_, _ = s.db.Exec(`UPDATE profiles SET last_opened_at = ?, updated_at = ? WHERE id = ?`, now, now, p.ID)

	s.mu.Lock()
	s.running[p.ID] = &runningProfile{PID: proc.PID, HistoryID: historyID, StartedAt: time.Now()}
	s.mu.Unlock()

	s.audit.LogAction("profile.launch", "profile", p.ID, display)

	// Watch for process exit to mark the profile closed.
	go func(profileID, historyID int64, wait func() error) {
		_ = wait()
		s.markClosed(profileID, historyID)
	}(p.ID, historyID, proc.Wait)

	result.OK = true
	result.PID = proc.PID

	if withProxyLink && p.ProxyID != nil {
		link, lerr := s.proxyLinkFor(*p.ProxyID)
		if lerr == nil {
			result.ProxyLink = link
		} else {
			result.Error = "launched, but proxy link failed: " + lerr.Error()
		}
	}

	s.emit("profiles:changed")
	return result, nil
}

// proxyLinkFor builds the deep link for a proxy id (avoids importing
// ProxyService to keep wiring simple).
func (s *LaunchService) proxyLinkFor(proxyID int64) (string, error) {
	var ptype, host, username, pwdEnc, secEnc string
	var port int
	err := s.db.QueryRow(`SELECT type, host, port, username, password_encrypted, secret_encrypted FROM proxies WHERE id = ?`, proxyID).
		Scan(&ptype, &host, &port, &username, &pwdEnc, &secEnc)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("assigned proxy no longer exists")
	}
	if err != nil {
		return "", err
	}
	password, err := decryptSecret(pwdEnc)
	if err != nil {
		return "", err
	}
	secret, err := decryptSecret(secEnc)
	if err != nil {
		return "", err
	}
	return BuildProxyDeepLink(ptype, host, port, username, password, secret)
}

func (s *LaunchService) recordLaunch(p models.Profile, pid *int64, workdir, result, errMsg string) int64 {
	var proxyID any
	if p.ProxyID != nil {
		proxyID = *p.ProxyID
	}
	var pidVal any
	if pid != nil {
		pidVal = *pid
	}
	res, err := s.db.Exec(
		`INSERT INTO launch_history (profile_id, launched_at, process_id, workdir, proxy_id, result, error_message)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.ID, nowstr(), pidVal, workdir, proxyID, result, errMsg)
	if err != nil {
		return 0
	}
	id, _ := res.LastInsertId()
	return id
}

func (s *LaunchService) markClosed(profileID, historyID int64) {
	s.mu.Lock()
	if rp, ok := s.running[profileID]; ok && rp.HistoryID == historyID {
		delete(s.running, profileID)
	}
	s.mu.Unlock()
	if historyID != 0 {
		_, _ = s.db.Exec(`UPDATE launch_history SET closed_at = ? WHERE id = ?`, nowstr(), historyID)
	}
	s.emit("profiles:changed")
}

// MarkProfileClosed force-forgets a tracked process (e.g. if tracking got
// out of sync). It does not kill Telegram.
func (s *LaunchService) MarkProfileClosed(profileID int64) {
	s.mu.Lock()
	rp, ok := s.running[profileID]
	if ok {
		delete(s.running, profileID)
	}
	s.mu.Unlock()
	if ok && rp.HistoryID != 0 {
		_, _ = s.db.Exec(`UPDATE launch_history SET closed_at = ? WHERE id = ?`, nowstr(), rp.HistoryID)
	}
	s.audit.LogAction("profile.mark_closed", "profile", profileID, "")
	s.emit("profiles:changed")
}

// BatchProgress is emitted as the "launch:progress" event during batch opens.
type BatchProgress struct {
	Index   int          `json:"index"` // 1-based
	Total   int          `json:"total"`
	Current LaunchResult `json:"current"`
	Done    bool         `json:"done"`
}

// LaunchProfilesBatch opens several profiles sequentially with the
// configured delay between starts (the delay protects local CPU/RAM, it is
// not an evasion mechanism). Runs in a goroutine; progress is emitted via
// the "launch:progress" event. Returns immediately with the accepted count.
func (s *LaunchService) LaunchProfilesBatch(profileIDs []int64, withProxyLinks bool) (int, error) {
	st, err := s.settings.GetSettings()
	if err != nil {
		return 0, err
	}
	if len(profileIDs) == 0 {
		return 0, fmt.Errorf("no profiles selected")
	}
	if len(profileIDs) > st.LaunchBatchSize {
		return 0, fmt.Errorf("batch too large: %d profiles selected, launch batch size limit is %d (Settings)", len(profileIDs), st.LaunchBatchSize)
	}
	runningNow := len(s.RunningProfiles())
	if runningNow+len(profileIDs) > st.MaxConcurrentLaunches {
		return 0, fmt.Errorf("would exceed max concurrent launches (%d running + %d requested > %d). Close some profiles or raise the limit in Settings",
			runningNow, len(profileIDs), st.MaxConcurrentLaunches)
	}

	s.batchMu.Lock()
	if s.batchActive {
		s.batchMu.Unlock()
		return 0, fmt.Errorf("another batch launch is already in progress")
	}
	s.batchActive = true
	s.batchMu.Unlock()

	delay := time.Duration(st.LaunchDelayMs) * time.Millisecond
	ids := append([]int64(nil), profileIDs...)

	go func() {
		defer func() {
			s.batchMu.Lock()
			s.batchActive = false
			s.batchMu.Unlock()
		}()
		total := len(ids)
		for i, id := range ids {
			res, lerr := s.launchOne(id, withProxyLinks)
			if lerr != nil {
				res.OK = false
				res.Error = lerr.Error()
			}
			s.emit("launch:progress", BatchProgress{Index: i + 1, Total: total, Current: res})
			if i < total-1 && delay > 0 {
				time.Sleep(delay)
			}
		}
		s.emit("launch:progress", BatchProgress{Index: total, Total: total, Done: true})
	}()

	return len(ids), nil
}

// ListLaunchHistory returns recent launches (newest first).
func (s *LaunchService) ListLaunchHistory(limit int) ([]models.LaunchHistory, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	rows, err := s.db.Query(
		`SELECT lh.id, lh.profile_id, p.code, p.title, lh.launched_at, lh.closed_at, lh.process_id,
		        lh.workdir, lh.proxy_id, lh.result, lh.error_message
		 FROM launch_history lh
		 JOIN profiles p ON p.id = lh.profile_id
		 ORDER BY lh.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hist := []models.LaunchHistory{}
	for rows.Next() {
		var h models.LaunchHistory
		var launched string
		var closed sql.NullString
		var pid, proxyID sql.NullInt64
		if err := rows.Scan(&h.ID, &h.ProfileID, &h.ProfileCode, &h.ProfileTitle, &launched, &closed,
			&pid, &h.Workdir, &proxyID, &h.Result, &h.ErrorMessage); err != nil {
			return nil, err
		}
		h.LaunchedAt = parseTime(launched)
		h.ClosedAt = nullTimePtr(closed)
		h.ProcessID = nullInt64Ptr(pid)
		h.ProxyID = nullInt64Ptr(proxyID)
		hist = append(hist, h)
	}
	return hist, rows.Err()
}
