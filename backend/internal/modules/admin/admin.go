// Package admin provides alerts, the reminder worker, the AI assistant endpoint and
// administrator tools: audit log, role changes, health of integrations and backups.
package admin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"legalease/backend/internal/ai"
	"legalease/backend/internal/audit"
	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
	"legalease/backend/internal/platform/ocr"
	"legalease/backend/internal/platform/scanner"
	"legalease/backend/internal/platform/storage"
)

type Handler struct {
	DB        *gorm.DB
	Audit     *audit.Logger
	Store     *storage.Store
	Scanner   scanner.Scanner
	OCR       ocr.Engine
	AI        *ai.Service
	BackupDir string
	Log       *slog.Logger

	EnvAI        ai.Config // AI settings from the environment (used until an admin saves others)
	SafeBrowsing bool
	RDAP         bool
	MaxUploadMB  int64
	clam         clamCache
}

func (h *Handler) Register(public, authed, adminG *gin.RouterGroup) {
	public.GET("/health", h.health)
	public.POST("/assistant/ask", h.ask)
	public.GET("/capabilities", h.capabilities)
	public.POST("/voice/transcribe", h.transcribe)
	public.POST("/voice/speak", h.speak)

	authed.GET("/alerts", h.alerts)
	authed.POST("/alerts/:id/read", h.readAlert)

	adminG.GET("/audit", h.auditLog)
	adminG.GET("/users", h.users)
	adminG.PATCH("/users/:id/role", h.setRole)
	adminG.PATCH("/users/:id/active", h.setActive)
	adminG.GET("/integrations", h.integrations)
	adminG.POST("/backup", h.backup)
	adminG.POST("/retention/run", h.retention)
	adminG.GET("/ai-settings", h.aiSettings)
	adminG.PUT("/ai-settings", h.saveAISettings)
	adminG.DELETE("/ai-settings", h.resetAISettings)
	adminG.POST("/ai-settings/test", h.testAISettings)
}

func (h *Handler) health(c *gin.Context) {
	sqlDB, err := h.DB.DB()
	if err == nil {
		err = sqlDB.PingContext(c.Request.Context())
	}
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// integrations reports honestly which optional services are actually working right now.
func (h *Handler) integrations(c *gin.Context) {
	clam := "not_configured"
	if cv, ok := h.Scanner.(*scanner.ClamAV); ok && cv.Addr != "" {
		if err := cv.Ping(c.Request.Context()); err != nil {
			clam = "unreachable: " + err.Error()
		} else {
			clam = "ok"
		}
	}
	ocrStatus := "not_installed"
	if h.OCR.Available() {
		ocrStatus = "ok"
	}
	httpx.OK(c, http.StatusOK, gin.H{"clamav": clam, "tesseract": ocrStatus, "ai": h.AI.Status(),
		"safeBrowsing": h.SafeBrowsing, "domainAge": h.RDAP})
}

// ───────────── AI legal assistant ─────────────

type askReq struct {
	Question string `json:"question" binding:"required,min=5,max=2000"`
	Lang     string `json:"lang" binding:"omitempty,oneof=en hi"`
	// ConsentExternal must be true when the provider runs outside this computer.
	ConsentExternal bool `json:"consentExternal"`
}

func (h *Handler) ask(c *gin.Context) {
	var req askReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	if !h.AI.Available() {
		httpx.Fail(c, httpx.NewError(http.StatusServiceUnavailable, "ai_not_configured",
			"The AI assistant is not configured on this server. Set AI_PROVIDER (for example ollama) to enable it.",
			"इस सर्वर पर AI सहायक चालू नहीं है।"))
		return
	}
	if h.AI.Status().Text.NeedsConsent && !req.ConsentExternal {
		httpx.Fail(c, errConsent)
		return
	}
	lang := "English"
	if req.Lang == "hi" {
		lang = "simple Hindi"
	}
	out, masked, err := h.AI.Generate(c.Request.Context(), ai.TextRequest{
		System: "Answer the citizen's question about Indian government procedures or legal rights in " + lang +
			". Keep it under 200 words, use numbered steps where helpful, and mention the official portal or office to confirm with.",
		Prompt: req.Question, Temperature: 0.3, MaxTokens: 500,
	})
	if err != nil {
		if errors.Is(err, ai.ErrExternalNotAllowed) {
			httpx.Fail(c, httpx.NewError(http.StatusServiceUnavailable, "ai_external_blocked", err.Error(), "बाहरी AI सेवा बंद है।"))
			return
		}
		httpx.Fail(c, httpx.NewError(http.StatusBadGateway, "ai_failed", "The AI provider did not answer. Try again later.", "AI सेवा ने जवाब नहीं दिया। बाद में प्रयास करें।"))
		h.Log.Warn("ai ask failed", "err", err)
		return
	}
	httpx.OKWithDisclaimer(c, http.StatusOK, gin.H{"answer": out.Text, "provider": out.Provider, "maskedBeforeSending": masked},
		"General information only, not legal advice. For your specific case contact a lawyer or the District Legal Services Authority (free legal aid).",
		"केवल सामान्य जानकारी, कानूनी सलाह नहीं। अपने मामले के लिए वकील या जिला विधिक सेवा प्राधिकरण (निःशुल्क कानूनी सहायता) से संपर्क करें।")
}

// ───────────── alerts & reminders ─────────────

func (h *Handler) alerts(c *gin.Context) {
	var list []models.Alert
	tx := h.DB.Where("user_id = ?", httpx.UserID(c))
	if c.Query("unread") == "true" {
		tx = tx.Where("read_at IS NULL")
	}
	tx.Order("created_at DESC").Limit(100).Find(&list)
	httpx.OK(c, http.StatusOK, list)
}

func (h *Handler) readAlert(c *gin.Context) {
	res := h.DB.Model(&models.Alert{}).Where("id = ? AND user_id = ?", c.Param("id"), httpx.UserID(c)).Update("read_at", time.Now().UTC())
	if res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	c.Status(http.StatusNoContent)
}

// RunReminders turns due reminders into in-app alerts every minute.
func RunReminders(ctx context.Context, db *gorm.DB, log *slog.Logger) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		ProcessDueReminders(db, log)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func ProcessDueReminders(db *gorm.DB, log *slog.Logger) int {
	var due []models.Reminder
	now := time.Now().UTC()
	db.Where("sent_at IS NULL AND due_at <= ?", now).Limit(200).Find(&due)
	for _, r := range due {
		err := db.Transaction(func(tx *gorm.DB) error {
			ref, refType := "", ""
			if r.ApplicationID != nil {
				ref, refType = *r.ApplicationID, "application"
			} else if r.DocumentID != nil {
				ref, refType = *r.DocumentID, "document"
			}
			if err := tx.Create(&models.Alert{ID: models.NewID(), UserID: r.UserID, Kind: "reminder", Title: "Reminder", Body: r.Title,
				RefType: refType, RefID: ref, CreatedAt: now}).Error; err != nil {
				return err
			}
			return tx.Model(&models.Reminder{}).Where("id = ?", r.ID).Update("sent_at", now).Error
		})
		if err != nil {
			log.Warn("reminder failed", "id", r.ID, "err", err)
		}
	}
	return len(due)
}

// ───────────── admin tools ─────────────

func (h *Handler) auditLog(c *gin.Context) {
	limit, offset := httpx.Page(c)
	tx := h.DB.Model(&models.AuditLog{})
	if a := c.Query("action"); a != "" {
		tx = tx.Where("action LIKE ?", strings.ReplaceAll(a, "%", "")+"%")
	}
	if u := c.Query("actor"); u != "" {
		tx = tx.Where("actor_user_id = ?", u)
	}
	var list []models.AuditLog
	tx.Order("created_at DESC").Limit(limit).Offset(offset).Find(&list)
	httpx.OK(c, http.StatusOK, list)
}

func (h *Handler) users(c *gin.Context) {
	limit, offset := httpx.Page(c)
	var list []models.User
	tx := h.DB.Model(&models.User{})
	if r := c.Query("role"); r != "" {
		tx = tx.Where("role = ?", r)
	}
	tx.Order("created_at DESC").Limit(limit).Offset(offset).Find(&list)
	httpx.OK(c, http.StatusOK, list)
}

func (h *Handler) setRole(c *gin.Context) {
	var req struct {
		Role string `json:"role" binding:"required,oneof=user admin notary vendor"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	if c.Param("id") == httpx.UserID(c) {
		httpx.Fail(c, httpx.NewError(http.StatusUnprocessableEntity, "self_role_change", "Admins cannot change their own role.", "एडमिन अपनी भूमिका नहीं बदल सकते।"))
		return
	}
	res := h.DB.Model(&models.User{}).Where("id = ?", c.Param("id")).Updates(map[string]any{"role": req.Role, "updated_at": time.Now().UTC()})
	if res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	// Existing access tokens keep the old role until they expire (≤ ACCESS_TOKEN_TTL); revoke refresh tokens now.
	h.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", c.Param("id")).Update("revoked_at", time.Now().UTC())
	h.Audit.Record(c, "admin.role_change", "user", c.Param("id"), map[string]any{"role": req.Role})
	c.Status(http.StatusNoContent)
}

func (h *Handler) setActive(c *gin.Context) {
	var req struct {
		Active *bool `json:"active" binding:"required"`
	}
	if !httpx.BindJSON(c, &req) {
		return
	}
	res := h.DB.Model(&models.User{}).Where("id = ?", c.Param("id")).Update("is_active", *req.Active)
	if res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	if !*req.Active {
		h.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", c.Param("id")).Update("revoked_at", time.Now().UTC())
	}
	h.Audit.Record(c, "admin.user_active", "user", c.Param("id"), map[string]any{"active": *req.Active})
	c.Status(http.StatusNoContent)
}

var errBackupHosted = httpx.NewError(http.StatusConflict, "backup_hosted",
	"This server uses a hosted PostgreSQL database. Use your database provider's backups (for example Neon's restore history) instead.",
	"यह सर्वर ऑनलाइन PostgreSQL डेटाबेस इस्तेमाल करता है। इसकी जगह अपने डेटाबेस प्रदाता के बैकअप (जैसे Neon का restore history) इस्तेमाल करें।")

// backup writes a consistent SQLite snapshot (VACUUM INTO) plus a copy of the encrypted
// objects folder into BACKUP_DIR/<timestamp>/. Files stay encrypted; keep MASTER_KEY separately.
func (h *Handler) backup(c *gin.Context) {
	if h.Store.InDatabase() {
		// VACUUM INTO is SQLite-only. Hosted PostgreSQL providers keep their own backups.
		httpx.Fail(c, errBackupHosted)
		return
	}
	dir, err := Backup(h.DB, h.Store.ObjectsDir(), h.BackupDir)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.Audit.Record(c, "admin.backup", "backup", filepath.Base(dir), nil)
	httpx.OK(c, http.StatusCreated, gin.H{"backupDir": dir, "note": "Database and encrypted files copied. Back up MASTER_KEY separately; without it the files cannot be decrypted."})
}

func Backup(db *gorm.DB, objectsDir, backupRoot string) (string, error) {
	stamp := time.Now().UTC().Format("20060102-150405")
	dir := filepath.Join(backupRoot, stamp)
	if err := os.MkdirAll(filepath.Join(dir, "objects"), 0o700); err != nil {
		return "", err
	}
	dbFile := filepath.Join(dir, "legalease.db")
	// VACUUM INTO takes a transactionally consistent copy while the app keeps running.
	if err := db.Exec("VACUUM INTO ?", dbFile).Error; err != nil {
		return "", fmt.Errorf("database snapshot: %w", err)
	}
	entries, err := os.ReadDir(objectsDir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if err := copyFile(filepath.Join(objectsDir, e.Name()), filepath.Join(dir, "objects", e.Name())); err != nil {
			return "", err
		}
	}
	return dir, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// retention deletes guest CyberShield records older than 30 days and audit entries older than 1 year.
func (h *Handler) retention(c *gin.Context) {
	n1, n2 := RunRetention(h.DB)
	h.Audit.Record(c, "admin.retention", "", "", map[string]any{"cyberChecks": n1, "auditLogs": n2})
	httpx.OK(c, http.StatusOK, gin.H{"cyberChecksDeleted": n1, "auditLogsDeleted": n2})
}

func RunRetention(db *gorm.DB) (int64, int64) {
	r1 := db.Where("user_id IS NULL AND created_at < ?", time.Now().UTC().AddDate(0, 0, -30)).Delete(&models.CyberCheck{})
	r2 := db.Where("created_at < ?", time.Now().UTC().AddDate(-1, 0, 0)).Delete(&models.AuditLog{})
	return r1.RowsAffected, r2.RowsAffected
}
