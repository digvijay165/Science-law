// Package audit records security-relevant actions in the append-only audit_logs table.
package audit

import (
	"encoding/json"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"legalease/backend/internal/models"
)

type Logger struct {
	db  *gorm.DB
	log *slog.Logger
}

func New(db *gorm.DB, log *slog.Logger) *Logger { return &Logger{db: db, log: log} }

// Record writes one audit entry. Failures are logged but never break the user's request.
// meta must not contain secrets or document contents.
func (l *Logger) Record(c *gin.Context, action, targetType, targetID string, meta map[string]any) {
	var actor *string
	if c != nil {
		if id := c.GetString("userId"); id != "" {
			actor = &id
		}
	}
	m := "{}"
	if meta != nil {
		if b, err := json.Marshal(meta); err == nil {
			m = string(b)
		}
	}
	entry := models.AuditLog{
		ID: models.NewID(), ActorUserID: actor, Action: action, TargetType: targetType, TargetID: targetID,
		Meta: m, CreatedAt: time.Now().UTC(),
	}
	if c != nil {
		entry.IP = c.ClientIP()
		ua := c.Request.UserAgent()
		if len(ua) > 200 {
			ua = ua[:200]
		}
		entry.UserAgent = ua
	}
	if err := l.db.Create(&entry).Error; err != nil {
		l.log.Error("audit write failed", "action", action, "err", err)
	}
}

// RecordSystem writes an entry for background jobs (no request context).
func (l *Logger) RecordSystem(action, targetType, targetID string, meta map[string]any) {
	l.Record(nil, action, targetType, targetID, meta)
}
