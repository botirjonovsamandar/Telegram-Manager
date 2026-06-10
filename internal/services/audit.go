package services

import (
	"database/sql"
	"log"

	"tgmanager/internal/models"
)

// AuditLogService records every mutating action for traceability.
type AuditLogService struct {
	db *sql.DB
}

func NewAuditLogService(db *sql.DB) *AuditLogService {
	return &AuditLogService{db: db}
}

// LogAction inserts an audit record. Failures are logged but never block the
// primary operation.
func (s *AuditLogService) LogAction(action, entityType string, entityID int64, details string) {
	_, err := s.db.Exec(
		`INSERT INTO audit_logs (action, entity_type, entity_id, details, created_at) VALUES (?, ?, ?, ?, ?)`,
		action, entityType, entityID, details, nowstr(),
	)
	if err != nil {
		log.Printf("audit log failed: %v", err)
	}
}

// ListLogs returns the most recent audit entries (newest first).
func (s *AuditLogService) ListLogs(limit int) ([]models.AuditLog, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	rows, err := s.db.Query(
		`SELECT id, action, entity_type, entity_id, details, created_at
		 FROM audit_logs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logs := []models.AuditLog{}
	for rows.Next() {
		var l models.AuditLog
		var created string
		if err := rows.Scan(&l.ID, &l.Action, &l.EntityType, &l.EntityID, &l.Details, &created); err != nil {
			return nil, err
		}
		l.CreatedAt = parseTime(created)
		logs = append(logs, l)
	}
	return logs, rows.Err()
}
