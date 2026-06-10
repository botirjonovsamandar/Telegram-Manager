package services

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"tgmanager/internal/models"
)

// ProxyService manages proxy metadata and Telegram proxy deep links.
//
// Telegram Desktop has no documented CLI flag to set a proxy for a given
// workdir, and editing tdata is off-limits, so proxies are applied via the
// official deep links (tg://socks, tg://proxy) which the user confirms
// inside Telegram. HTTP proxies have no deep link and are metadata only.
type ProxyService struct {
	db    *sql.DB
	audit *AuditLogService
	emit  func(event string, data ...any)
}

func NewProxyService(db *sql.DB, audit *AuditLogService, emit func(string, ...any)) *ProxyService {
	return &ProxyService{db: db, audit: audit, emit: emit}
}

const proxyColumns = `p.id, p.name, p.type, p.host, p.port, p.username, p.password_encrypted, p.secret_encrypted,
	p.country, p.city, p.provider, p.status, p.last_checked_at, p.notes, p.created_at, p.updated_at,
	(SELECT COUNT(*) FROM profiles pr WHERE pr.proxy_id = p.id)`

func scanProxy(rows interface{ Scan(...any) error }) (models.Proxy, error) {
	var p models.Proxy
	var pwd, secret string
	var lastChecked sql.NullString
	var created, updated string
	err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Host, &p.Port, &p.Username, &pwd, &secret,
		&p.Country, &p.City, &p.Provider, &p.Status, &lastChecked, &p.Notes, &created, &updated,
		&p.AssignedProfilesCount)
	if err != nil {
		return p, err
	}
	p.HasPassword = pwd != ""
	p.HasSecret = secret != ""
	p.LastCheckedAt = nullTimePtr(lastChecked)
	p.CreatedAt = parseTime(created)
	p.UpdatedAt = parseTime(updated)
	return p, nil
}

func validateProxyInput(in models.ProxyInput) error {
	switch in.Type {
	case models.ProxyTypeSOCKS5, models.ProxyTypeMTProto, models.ProxyTypeHTTP:
	default:
		return fmt.Errorf("unknown proxy type: %q", in.Type)
	}
	if strings.TrimSpace(in.Host) == "" {
		return fmt.Errorf("proxy host is required")
	}
	if in.Port < 1 || in.Port > 65535 {
		return fmt.Errorf("proxy port must be between 1 and 65535")
	}
	// MTProto secret may be empty on update (means "keep existing");
	// CreateProxy enforces its presence separately.
	return nil
}

// CreateProxy stores a new proxy. Password and MTProto secret are encrypted
// at rest (DPAPI on Windows).
func (s *ProxyService) CreateProxy(in models.ProxyInput) (models.Proxy, error) {
	if err := validateProxyInput(in); err != nil {
		return models.Proxy{}, err
	}
	if in.Type == models.ProxyTypeMTProto && strings.TrimSpace(in.Secret) == "" {
		return models.Proxy{}, fmt.Errorf("MTProto proxy requires a secret")
	}
	if in.Name == "" {
		in.Name = fmt.Sprintf("%s %s:%d", strings.ToUpper(in.Type), in.Host, in.Port)
	}
	if in.Status == "" {
		in.Status = models.ProxyStatusActive
	}
	pwdEnc, err := encryptSecret(in.Password)
	if err != nil {
		return models.Proxy{}, err
	}
	secEnc, err := encryptSecret(in.Secret)
	if err != nil {
		return models.Proxy{}, err
	}
	now := nowstr()
	res, err := s.db.Exec(
		`INSERT INTO proxies (name, type, host, port, username, password_encrypted, secret_encrypted,
			country, city, provider, status, notes, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Name, in.Type, in.Host, in.Port, in.Username, pwdEnc, secEnc,
		in.Country, in.City, in.Provider, in.Status, in.Notes, now, now)
	if err != nil {
		return models.Proxy{}, err
	}
	id, _ := res.LastInsertId()
	s.audit.LogAction("proxy.create", "proxy", id, fmt.Sprintf("%s %s:%d", in.Type, in.Host, in.Port))
	s.emit("proxies:changed")
	return s.GetProxy(id)
}

// UpdateProxy updates proxy fields. Empty password/secret keep the stored values.
func (s *ProxyService) UpdateProxy(id int64, in models.ProxyInput) (models.Proxy, error) {
	if err := validateProxyInput(in); err != nil {
		return models.Proxy{}, err
	}
	existing, err := s.GetProxy(id)
	if err != nil {
		return models.Proxy{}, err
	}
	if in.Name == "" {
		in.Name = existing.Name
	}
	if in.Status == "" {
		in.Status = existing.Status
	}
	set := `name = ?, type = ?, host = ?, port = ?, username = ?, country = ?, city = ?,
		provider = ?, status = ?, notes = ?, updated_at = ?`
	args := []any{in.Name, in.Type, in.Host, in.Port, in.Username, in.Country, in.City,
		in.Provider, in.Status, in.Notes, nowstr()}
	if in.Password != "" {
		enc, err := encryptSecret(in.Password)
		if err != nil {
			return models.Proxy{}, err
		}
		set += `, password_encrypted = ?`
		args = append(args, enc)
	}
	if in.Secret != "" {
		enc, err := encryptSecret(in.Secret)
		if err != nil {
			return models.Proxy{}, err
		}
		set += `, secret_encrypted = ?`
		args = append(args, enc)
	}
	args = append(args, id)
	if _, err := s.db.Exec(`UPDATE proxies SET `+set+` WHERE id = ?`, args...); err != nil {
		return models.Proxy{}, err
	}
	s.audit.LogAction("proxy.update", "proxy", id, in.Name)
	s.emit("proxies:changed")
	return s.GetProxy(id)
}

// DeleteProxy removes a proxy; assigned profiles get proxy_id = NULL
// (foreign key ON DELETE SET NULL).
func (s *ProxyService) DeleteProxy(id int64) error {
	if _, err := s.db.Exec(`DELETE FROM proxies WHERE id = ?`, id); err != nil {
		return err
	}
	s.audit.LogAction("proxy.delete", "proxy", id, "")
	s.emit("proxies:changed")
	s.emit("profiles:changed")
	return nil
}

func (s *ProxyService) GetProxy(id int64) (models.Proxy, error) {
	row := s.db.QueryRow(`SELECT `+proxyColumns+` FROM proxies p WHERE p.id = ?`, id)
	p, err := scanProxy(row)
	if err == sql.ErrNoRows {
		return p, fmt.Errorf("proxy %d not found", id)
	}
	return p, err
}

func (s *ProxyService) ListProxies() ([]models.Proxy, error) {
	rows, err := s.db.Query(`SELECT ` + proxyColumns + ` FROM proxies p ORDER BY p.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	proxies := []models.Proxy{}
	for rows.Next() {
		p, err := scanProxy(rows)
		if err != nil {
			return nil, err
		}
		proxies = append(proxies, p)
	}
	return proxies, rows.Err()
}

// TestProxyTCP checks that a TCP connection to host:port can be established.
// It does NOT guarantee that Telegram will successfully connect through the
// proxy — it only verifies basic reachability.
func (s *ProxyService) TestProxyTCP(id int64) (string, error) {
	p, err := s.GetProxy(id)
	if err != nil {
		return "", err
	}
	addr := net.JoinHostPort(p.Host, strconv.Itoa(p.Port))
	start := time.Now()
	conn, dialErr := net.DialTimeout("tcp", addr, 7*time.Second)
	elapsed := time.Since(start).Round(time.Millisecond)

	status := models.ProxyStatusActive
	var result string
	if dialErr != nil {
		status = models.ProxyStatusFailed
		result = fmt.Sprintf("TCP connection failed: %v", dialErr)
	} else {
		conn.Close()
		result = fmt.Sprintf("TCP connection OK in %s. Note: this does not guarantee Telegram can connect through this proxy.", elapsed)
	}
	if p.Status != models.ProxyStatusDisabled {
		_, _ = s.db.Exec(`UPDATE proxies SET status = ?, last_checked_at = ?, updated_at = ? WHERE id = ?`,
			status, nowstr(), nowstr(), id)
	} else {
		_, _ = s.db.Exec(`UPDATE proxies SET last_checked_at = ?, updated_at = ? WHERE id = ?`,
			nowstr(), nowstr(), id)
	}
	s.audit.LogAction("proxy.test", "proxy", id, result)
	s.emit("proxies:changed")
	if dialErr != nil {
		return "", fmt.Errorf("%s", result)
	}
	return result, nil
}

// GenerateProxyDeepLink builds the official Telegram proxy link for SOCKS5
// and MTProto proxies. HTTP proxies have no deep link.
func (s *ProxyService) GenerateProxyDeepLink(id int64) (string, error) {
	p, err := s.GetProxy(id)
	if err != nil {
		return "", err
	}
	var password, secret string
	row := s.db.QueryRow(`SELECT password_encrypted, secret_encrypted FROM proxies WHERE id = ?`, id)
	var pwdEnc, secEnc string
	if err := row.Scan(&pwdEnc, &secEnc); err != nil {
		return "", err
	}
	if password, err = decryptSecret(pwdEnc); err != nil {
		return "", err
	}
	if secret, err = decryptSecret(secEnc); err != nil {
		return "", err
	}
	return BuildProxyDeepLink(p.Type, p.Host, p.Port, p.Username, password, secret)
}

// BuildProxyDeepLink is the pure link builder (unit-tested separately).
func BuildProxyDeepLink(proxyType, host string, port int, username, password, secret string) (string, error) {
	if strings.TrimSpace(host) == "" {
		return "", fmt.Errorf("proxy host is empty")
	}
	if port < 1 || port > 65535 {
		return "", fmt.Errorf("proxy port %d is out of range", port)
	}
	q := url.Values{}
	q.Set("server", host)
	q.Set("port", strconv.Itoa(port))
	switch proxyType {
	case models.ProxyTypeSOCKS5:
		if username != "" {
			q.Set("user", username)
		}
		if password != "" {
			q.Set("pass", password)
		}
		return "tg://socks?" + q.Encode(), nil
	case models.ProxyTypeMTProto:
		if strings.TrimSpace(secret) == "" {
			return "", fmt.Errorf("MTProto proxy requires a secret")
		}
		q.Set("secret", secret)
		return "tg://proxy?" + q.Encode(), nil
	case models.ProxyTypeHTTP:
		return "", fmt.Errorf("HTTP proxies are metadata only: Telegram Desktop has no deep link for HTTP proxies. Configure it manually in Telegram settings")
	default:
		return "", fmt.Errorf("unknown proxy type: %q", proxyType)
	}
}
