// Package config loads all settings from environment variables (12-factor style).
// Secrets never live in code or in the frontend: they are read here, once, at startup.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env  string // development | production
	Addr string // e.g. 127.0.0.1:9000
	// DBPath is DATABASE_URL (postgres://...) when set, else the SQLite file DB_PATH.
	// A URL holds the database password: never log it.
	DBPath     string
	StorageDir string

	JWTSecret       []byte
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	MasterKey []byte // 32 bytes, wraps per-file data keys

	CORSOrigins    []string
	MaxUploadMB    int64
	RateLimitRPS   float64
	RateLimitBurst int
	// TrustedProxyHops is how many reverse proxies sit in front of the server and append
	// to X-Forwarded-For. 0 (default) = use the socket address and ignore the header.
	TrustedProxyHops int

	TesseractPath string // empty = look up "tesseract" on PATH
	OCRLangs      string // e.g. "eng+hin"
	PdftoppmPath  string // optional, for OCR of PDFs

	ClamAVAddr     string // host:port of clamd; empty = scanner not configured
	ClamAVRequired bool   // if true, uploads are rejected when the scanner is unavailable

	SafeBrowsingKey string // optional Google Safe Browsing v4 key
	RDAPEnabled     bool   // look up domain age via rdap.org

	AIProvider      string // noop | ollama | gemini | openai_compat
	AIModel         string
	AIBaseURL       string
	AIAPIKey        string
	AIAllowExternal bool // must be true before any text is sent to a non-local provider

	STTProvider, STTBaseURL, STTModel, STTAPIKey    string // none | whisper
	TTSProvider, TTSBaseURL, TTSVoiceEn, TTSVoiceHi string // none | piper

	DocTraceInterval time.Duration
	BackupDir        string
}

func getenv(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

func getbool(k string, def bool) bool {
	v := getenv(k, "")
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

// Load reads and validates the configuration. It refuses to start with weak secrets.
func Load() (*Config, error) {
	c := &Config{
		Env:             getenv("APP_ENV", "development"),
		Addr:            getenv("HTTP_ADDR", "127.0.0.1:9000"),
		DBPath:          getenv("DATABASE_URL", getenv("DB_PATH", "./data/legalease.db")),
		StorageDir:      getenv("STORAGE_DIR", "./data/storage"),
		BackupDir:       getenv("BACKUP_DIR", "./data/backups"),
		TesseractPath:   getenv("TESSERACT_PATH", ""),
		OCRLangs:        getenv("OCR_LANGS", "eng+hin"),
		PdftoppmPath:    getenv("PDFTOPPM_PATH", ""),
		ClamAVAddr:      getenv("CLAMAV_ADDR", ""),
		ClamAVRequired:  getbool("CLAMAV_REQUIRED", false),
		SafeBrowsingKey: getenv("SAFE_BROWSING_API_KEY", ""),
		RDAPEnabled:     getbool("RDAP_ENABLED", false),
		AIProvider:      getenv("AI_PROVIDER", "noop"),
		AIModel:         getenv("AI_MODEL", ""),
		AIBaseURL:       getenv("AI_BASE_URL", ""),
		AIAPIKey:        getenv("AI_API_KEY", ""),
		AIAllowExternal: getbool("AI_ALLOW_EXTERNAL", false),
		STTProvider:     getenv("STT_PROVIDER", "none"),
		STTBaseURL:      getenv("STT_BASE_URL", ""),
		STTModel:        getenv("STT_MODEL", ""),
		STTAPIKey:       getenv("STT_API_KEY", ""),
		TTSProvider:     getenv("TTS_PROVIDER", "none"),
		TTSBaseURL:      getenv("TTS_BASE_URL", ""),
		TTSVoiceEn:      getenv("TTS_VOICE_EN", ""),
		TTSVoiceHi:      getenv("TTS_VOICE_HI", ""),
	}

	var err error
	if c.AccessTokenTTL, err = time.ParseDuration(getenv("ACCESS_TOKEN_TTL", "15m")); err != nil {
		return nil, fmt.Errorf("ACCESS_TOKEN_TTL: %w", err)
	}
	if c.RefreshTokenTTL, err = time.ParseDuration(getenv("REFRESH_TOKEN_TTL", "168h")); err != nil {
		return nil, fmt.Errorf("REFRESH_TOKEN_TTL: %w", err)
	}
	if c.DocTraceInterval, err = time.ParseDuration(getenv("DOCTRACE_INTERVAL", "6h")); err != nil {
		return nil, fmt.Errorf("DOCTRACE_INTERVAL: %w", err)
	}
	if c.MaxUploadMB, err = strconv.ParseInt(getenv("MAX_UPLOAD_MB", "10"), 10, 64); err != nil || c.MaxUploadMB <= 0 {
		return nil, errors.New("MAX_UPLOAD_MB must be a positive integer")
	}
	if c.RateLimitRPS, err = strconv.ParseFloat(getenv("RATE_LIMIT_RPS", "5"), 64); err != nil {
		return nil, errors.New("RATE_LIMIT_RPS must be a number")
	}
	if c.RateLimitBurst, err = strconv.Atoi(getenv("RATE_LIMIT_BURST", "20")); err != nil {
		return nil, errors.New("RATE_LIMIT_BURST must be an integer")
	}
	if c.TrustedProxyHops, err = strconv.Atoi(getenv("TRUSTED_PROXY_HOPS", "0")); err != nil || c.TrustedProxyHops < 0 || c.TrustedProxyHops > 5 {
		return nil, errors.New("TRUSTED_PROXY_HOPS must be a number from 0 to 5")
	}
	// Hosting platforms (Render, Railway, Fly…) give the port in PORT. HTTP_ADDR still wins if set.
	if os.Getenv("HTTP_ADDR") == "" && os.Getenv("PORT") != "" {
		c.Addr = "0.0.0.0:" + os.Getenv("PORT")
	}

	secret := getenv("JWT_SECRET", "")
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must be set and at least 32 characters (generate one: openssl rand -base64 48)")
	}
	c.JWTSecret = []byte(secret)

	mk := getenv("MASTER_KEY", "")
	key, err := base64.StdEncoding.DecodeString(mk)
	if err != nil || len(key) != 32 {
		return nil, errors.New("MASTER_KEY must be 32 random bytes, base64-encoded (generate: openssl rand -base64 32)")
	}
	c.MasterKey = key

	for _, o := range strings.Split(getenv("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			if o == "*" {
				return nil, errors.New("CORS_ORIGINS must list explicit origins, not *")
			}
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}

	switch c.AIProvider {
	case "noop", "ollama", "gemini", "openai_compat":
	default:
		return nil, fmt.Errorf("AI_PROVIDER %q is not supported", c.AIProvider)
	}
	return c, nil
}

func (c *Config) IsProduction() bool { return c.Env == "production" }
