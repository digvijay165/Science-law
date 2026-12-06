// Package app wires configuration, services, modules and routes together.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"legalease/backend/internal/ai"
	"legalease/backend/internal/audit"
	"legalease/backend/internal/config"
	dbpkg "legalease/backend/internal/db"
	"legalease/backend/internal/middleware"
	"legalease/backend/internal/models"
	"legalease/backend/internal/modules/admin"
	"legalease/backend/internal/modules/auth"
	"legalease/backend/internal/modules/cybershield"
	"legalease/backend/internal/modules/doctrace"
	"legalease/backend/internal/modules/documents"
	"legalease/backend/internal/modules/govlegal"
	"legalease/backend/internal/modules/schemes"
	"legalease/backend/internal/platform/ocr"
	"legalease/backend/internal/platform/scanner"
	"legalease/backend/internal/platform/storage"
)

type App struct {
	Router  *gin.Engine
	Docs    *documents.Service
	Monitor *doctrace.Monitor
	DB      *gorm.DB
	Log     *slog.Logger
	Cfg     *config.Config
}

// Options lets tests swap integrations (e.g. a fake OCR engine) without touching production code.
type Options struct {
	OCR     ocr.Engine
	Scanner scanner.Scanner
	AI      *ai.Service
	// AllowlistPath is the government domain list; defaults to content/gov_domains.txt.
	AllowlistPath string
	// AuthBurst overrides the strict auth limiter's burst (default 5). For tests only.
	AuthBurst int
}

func New(cfg *config.Config, db *gorm.DB, log *slog.Logger, opt Options) (*App, error) {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	store, err := storage.New(cfg.StorageDir, cfg.MasterKey)
	if err != nil {
		return nil, err
	}
	if dbpkg.IsPostgres(db) {
		// Hosted: the server's disk is temporary, so encrypted files live in the database too.
		store.UseDatabase(db)
	}
	if opt.OCR == nil {
		opt.OCR = ocr.New(cfg.TesseractPath, cfg.OCRLangs, cfg.PdftoppmPath)
	}
	if opt.Scanner == nil {
		opt.Scanner = scanner.NewClamAV(cfg.ClamAVAddr)
	}
	envAI := ai.Config{Provider: cfg.AIProvider, Model: cfg.AIModel, BaseURL: cfg.AIBaseURL, APIKey: cfg.AIAPIKey, AllowExternal: cfg.AIAllowExternal,
		STTProvider: cfg.STTProvider, STTBaseURL: cfg.STTBaseURL, STTModel: cfg.STTModel, STTAPIKey: cfg.STTAPIKey,
		TTSProvider: cfg.TTSProvider, TTSBaseURL: cfg.TTSBaseURL, TTSVoiceEn: cfg.TTSVoiceEn, TTSVoiceHi: cfg.TTSVoiceHi}
	if opt.AI == nil {
		// Settings saved by an admin in the dashboard win over the environment.
		eff, source, err := admin.EffectiveAIConfig(db, store, envAI)
		if err == nil {
			opt.AI, err = ai.NewFromConfig(eff)
		}
		if err != nil {
			log.Warn("saved AI settings invalid, using environment", "source", source, "err", err)
			if opt.AI, err = ai.NewFromConfig(envAI); err != nil {
				return nil, err
			}
		}
	}
	if opt.AllowlistPath == "" {
		opt.AllowlistPath = filepath.Join("content", "gov_domains.txt")
	}
	allow, err := cybershield.LoadAllowlist(opt.AllowlistPath)
	if err != nil {
		return nil, err
	}
	auditLog := audit.New(db, log)
	maxBytes := cfg.MaxUploadMB << 20

	docSvc := &documents.Service{DB: db, Store: store, Scanner: opt.Scanner, OCR: opt.OCR, Log: log, MaxBytes: maxBytes, ScannerRequired: cfg.ClamAVRequired}
	urls := cybershield.NewURLAnalyzer(allow, cfg.SafeBrowsingKey, cfg.RDAPEnabled)
	mon := &doctrace.Monitor{DB: db, Audit: auditLog, Log: log, Index: &doctrace.Indexer{DB: db, OCR: opt.OCR, MaxBytes: maxBytes}}

	r := gin.New()
	_ = r.SetTrustedProxies(nil) // ClientIP = socket address; RealIP sets it from X-Forwarded-For when configured
	r.MaxMultipartMemory = 8 << 20
	r.Use(middleware.RealIP(cfg.TrustedProxyHops), middleware.RequestID(), middleware.Recovery(log), middleware.Logger(log), middleware.SecureHeaders(cfg.IsProduction()), middleware.CORS(cfg.CORSOrigins))
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "not_found", "en": "No such endpoint.", "hi": "ऐसा कोई endpoint नहीं।"}})
	})

	general := middleware.NewRateLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst)
	authBurst := 5
	if opt.AuthBurst > 0 {
		authBurst = opt.AuthBurst
	}
	strict := middleware.NewRateLimiter(0.2, authBurst) // auth: ~12 attempts a minute per IP after the burst

	api := r.Group("/api/v1", middleware.BodyLimit(maxBytes+(1<<20)), middleware.Authenticate(cfg.JWTSecret), middleware.Limit(general, "api"))
	public := api.Group("")
	authed := api.Group("", middleware.RequireAuth())
	adminG := api.Group("/admin", middleware.RequireRoles(models.RoleAdmin))
	partner := api.Group("", middleware.RequireRoles(models.RoleNotary, models.RoleVendor))

	(&auth.Module{DB: db, Audit: auditLog, JWTSecret: cfg.JWTSecret, AccessTTL: cfg.AccessTokenTTL, RefreshTTL: cfg.RefreshTokenTTL,
		BeforeDeleteUser: docSvc.DeleteAllForUser}).Register(public, authed, middleware.Limit(strict, "auth"))
	(&documents.Handler{Svc: docSvc, Audit: auditLog}).Register(authed)
	(&cybershield.Handler{DB: db, URLs: urls, Scanner: opt.Scanner, OCR: opt.OCR, AI: opt.AI, MaxBytes: maxBytes}).Register(public)
	(&doctrace.Handler{Mon: mon}).Register(authed, adminG)
	(&schemes.Handler{DB: db, Audit: auditLog, Allow: allow}).Register(public, adminG)
	gl := &govlegal.Handler{DB: db, Audit: auditLog, Allow: allow}
	gl.Register(public, authed, adminG)
	gl.RegisterPartner(partner)
	(&admin.Handler{DB: db, Audit: auditLog, Store: store, Scanner: opt.Scanner, OCR: opt.OCR, AI: opt.AI, BackupDir: cfg.BackupDir, Log: log,
		EnvAI: envAI, SafeBrowsing: cfg.SafeBrowsingKey != "", RDAP: cfg.RDAPEnabled, MaxUploadMB: cfg.MaxUploadMB}).Register(public, authed, adminG)

	return &App{Router: r, Docs: docSvc, Monitor: mon, DB: db, Log: log, Cfg: cfg}, nil
}

// StartBackground launches the OCR worker, reminder worker and DocTrace scheduler.
func (a *App) StartBackground(ctx context.Context) {
	a.Docs.StartWorkers(ctx)
	go admin.RunReminders(ctx, a.DB, a.Log)
	go a.Monitor.Schedule(ctx, a.Cfg.DocTraceInterval)
}
