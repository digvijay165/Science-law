package app

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/gorm"

	"legalease/backend/internal/config"
	"legalease/backend/internal/db"
)

type env struct {
	t   *testing.T
	srv *httptest.Server
	db  *gorm.DB
}

func setup(t *testing.T) *env { return setupWith(t, 100) }

func setupWith(t *testing.T, authBurst int) *env {
	dir := t.TempDir()
	t.Setenv("JWT_SECRET", strings.Repeat("j", 40))
	t.Setenv("MASTER_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	t.Setenv("DB_PATH", filepath.Join(dir, "t.db"))
	t.Setenv("STORAGE_DIR", filepath.Join(dir, "storage"))
	t.Setenv("BACKUP_DIR", filepath.Join(dir, "backups"))
	t.Setenv("RATE_LIMIT_RPS", "1000")
	t.Setenv("RATE_LIMIT_BURST", "1000")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	gdb, err := db.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(gdb); err != nil {
		t.Fatal(err)
	}
	a, err := New(cfg, gdb, slog.New(slog.NewTextHandler(io.Discard, nil)), Options{AllowlistPath: "../../content/gov_domains.txt", AuthBurst: authBurst})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Router)
	t.Cleanup(func() { srv.Close(); sqlDB, _ := gdb.DB(); sqlDB.Close() })
	return &env{t, srv, gdb}
}

func (e *env) do(method, path, token string, body any) (int, map[string]any) {
	var rdr io.Reader
	ct := ""
	switch b := body.(type) {
	case nil:
	case *multipart.Writer:
		e.t.Fatal("use upload")
	default:
		raw, _ := json.Marshal(b)
		rdr, ct = bytes.NewReader(raw), "application/json"
	}
	return e.raw(method, path, token, rdr, ct)
}

func (e *env) raw(method, path, token string, body io.Reader, ct string) (int, map[string]any) {
	req, _ := http.NewRequest(method, e.srv.URL+path, body)
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (e *env) upload(token, name string, data []byte) (int, map[string]any) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, _ := w.CreateFormFile("file", name)
	fw.Write(data)
	w.Close()
	return e.raw("POST", "/api/v1/documents", token, &buf, w.FormDataContentType())
}

func data(m map[string]any) map[string]any { d, _ := m["data"].(map[string]any); return d }

func (e *env) register(email, role string) string {
	code, body := e.do("POST", "/api/v1/auth/register", "", map[string]any{"email": email, "password": "test-pass-123", "fullName": "Test User", "role": role})
	if code != http.StatusCreated {
		e.t.Fatalf("register %s: %d %v", email, code, body)
	}
	return data(body)["accessToken"].(string)
}

func TestEndToEnd(t *testing.T) {
	e := setup(t)

	// health & secure headers
	res, err := http.Get(e.srv.URL + "/api/v1/health")
	if err != nil || res.StatusCode != 200 || res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("health/headers: %v %v", err, res.Header)
	}

	// registration cannot self-assign admin
	if code, _ := e.do("POST", "/api/v1/auth/register", "", map[string]any{"email": "x@example.com", "password": "test-pass-123", "fullName": "X", "role": "admin"}); code == http.StatusCreated {
		t.Fatal("self-registration as admin allowed")
	}

	alice := e.register("alice@example.com", "")
	bob := e.register("bob@example.com", "")

	// login: wrong then right password
	if code, _ := e.do("POST", "/api/v1/auth/login", "", map[string]any{"email": "alice@example.com", "password": "nope-nope-1"}); code != 401 {
		t.Fatalf("bad login code %d", code)
	}
	code, body := e.do("POST", "/api/v1/auth/login", "", map[string]any{"email": "alice@example.com", "password": "test-pass-123"})
	if code != 200 || data(body)["refreshToken"] == nil {
		t.Fatalf("login: %d %v", code, body)
	}
	refresh := data(body)["refreshToken"].(string)

	// refresh rotation + reuse detection
	code, body = e.do("POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": refresh})
	if code != 200 {
		t.Fatalf("refresh: %d %v", code, body)
	}
	if code, _ = e.do("POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": refresh}); code != 401 {
		t.Fatalf("reused refresh token accepted: %d", code)
	}

	// RBAC
	if code, _ = e.do("GET", "/api/v1/me", "", nil); code != 401 {
		t.Fatalf("anonymous /me: %d", code)
	}
	if code, _ = e.do("GET", "/api/v1/admin/users", alice, nil); code != 403 {
		t.Fatalf("user reached admin: %d", code)
	}
	if code, _ = e.do("GET", "/api/v1/admin/users", "not.a.jwt", nil); code != 401 {
		t.Fatalf("garbage token: %d", code)
	}

	// upload, duplicate, ownership
	png := []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("\x00", 64))
	code, body = e.upload(alice, "note.txt", []byte("plain text is not an allowed type"))
	if code < 400 {
		t.Fatalf("disallowed type accepted: %d %v", code, body)
	}
	pdf := []byte("%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n")
	code, body = e.upload(alice, "../../evil.pdf", pdf)
	if code != 201 {
		t.Fatalf("upload: %d %v", code, body)
	}
	doc := data(body)["document"].(map[string]any)
	id := doc["id"].(string)
	if strings.Contains(doc["originalName"].(string), "/") {
		t.Fatalf("file name not cleaned: %v", doc["originalName"])
	}
	code, body = e.upload(alice, "again.pdf", pdf)
	if code != 200 || data(body)["duplicate"] != true {
		t.Fatalf("duplicate not detected: %d %v", code, body)
	}
	if code, _ = e.do("GET", "/api/v1/documents/"+id, bob, nil); code != 404 {
		t.Fatalf("bob read alice's document: %d", code)
	}
	code, body = e.do("GET", "/api/v1/documents/"+id+"/integrity", alice, nil)
	if code != 200 || data(body)["intact"] != true {
		t.Fatalf("integrity: %d %v", code, body)
	}
	_ = png

	// public cyber check
	code, body = e.do("POST", "/api/v1/cyber/url", "", map[string]any{"url": "https://emitra.rajasthan.gov.in"})
	if code != 200 || data(body)["officialGovernmentDomain"] != true {
		t.Fatalf("cyber url: %d %v", code, body)
	}
	code, body = e.do("POST", "/api/v1/cyber/redact/text", "", map[string]any{"text": "PAN ABCPE1234F"})
	if code != 200 || strings.Contains(data(body)["redacted"].(string), "ABCPE1234F") {
		t.Fatalf("redact: %d %v", code, body)
	}

	// SQL injection attempt in search is just a string
	if code, _ = e.do("GET", "/api/v1/schemes?q=%27%20OR%201%3D1--", "", nil); code != 200 {
		t.Fatalf("schemes search: %d", code)
	}

	// delete then gone
	if code, _ = e.do("DELETE", "/api/v1/documents/"+id, alice, nil); code >= 300 {
		t.Fatalf("delete: %d", code)
	}
	if code, _ = e.do("GET", "/api/v1/documents/"+id, alice, nil); code != 404 {
		t.Fatalf("deleted doc still readable: %d", code)
	}
}

func TestLoginBruteForceLimited(t *testing.T) {
	e := setupWith(t, 0) // production default: burst 5
	got429 := false
	for i := 0; i < 8; i++ {
		code, _ := e.do("POST", "/api/v1/auth/login", "", map[string]any{"email": "nobody@example.com", "password": "guess-guess-1"})
		if code == http.StatusTooManyRequests {
			got429 = true
			break
		}
	}
	if !got429 {
		t.Fatal("8 rapid logins were never rate limited")
	}
}

func TestAccountLockout(t *testing.T) {
	e := setup(t)
	e.register("carol@example.com", "")
	for i := 0; i < 5; i++ {
		e.do("POST", "/api/v1/auth/login", "", map[string]any{"email": "carol@example.com", "password": "wrong-pass-1"})
	}
	if code, _ := e.do("POST", "/api/v1/auth/login", "", map[string]any{"email": "carol@example.com", "password": "test-pass-123"}); code != http.StatusTooManyRequests {
		t.Fatalf("correct password accepted on a locked account: %d", code)
	}
}

func TestCapabilitiesAndAISettings(t *testing.T) {
	e := setup(t)
	code, body := e.do("GET", "/api/v1/capabilities", "", nil)
	caps := data(body)
	if code != 200 || caps["malwareScan"] != "not_configured" {
		t.Fatalf("capabilities: %d %v", code, body)
	}
	if ai := caps["ai"].(map[string]any)["text"].(map[string]any); ai["available"] != false {
		t.Fatalf("AI must be reported unavailable by default: %v", ai)
	}
	if code, body = e.do("POST", "/api/v1/assistant/ask", "", map[string]any{"question": "How do I get an income certificate?"}); code != 503 {
		t.Fatalf("assistant without AI: %d %v", code, body)
	}

	// make an admin directly in the DB (self-registration as admin is impossible)
	user := e.register("root@example.com", "")
	_ = user
	if err := e.db.Exec("UPDATE users SET role='admin' WHERE email='root@example.com'").Error; err != nil {
		t.Fatal(err)
	}
	_, body = e.do("POST", "/api/v1/auth/login", "", map[string]any{"email": "root@example.com", "password": "test-pass-123"})
	admin := data(body)["accessToken"].(string)

	// save Gemini settings with a key: key must never come back
	secret := "AIzaTEST-not-a-real-key-123456"
	code, body = e.do("PUT", "/api/v1/admin/ai-settings", admin, map[string]any{
		"provider": "gemini", "model": "gemini-2.5-flash", "apiKey": secret, "allowExternal": false,
		"sttProvider": "none", "ttsProvider": "none"})
	raw, _ := json.Marshal(body)
	if code != 200 || strings.Contains(string(raw), secret) || data(body)["apiKeySet"] != true {
		t.Fatalf("save settings: %d %s", code, raw)
	}
	var stored string
	e.db.Raw("SELECT value FROM app_settings WHERE key='ai'").Scan(&stored)
	if strings.Contains(stored, secret) {
		t.Fatal("API key stored in plain text")
	}
	// external provider but external not allowed => blocked, not available
	_, body = e.do("GET", "/api/v1/capabilities", "", nil)
	txt := data(body)["ai"].(map[string]any)["text"].(map[string]any)
	if txt["blocked"] != true || txt["available"] != false || txt["needsConsent"] != true {
		t.Fatalf("external provider status: %v", txt)
	}
	// allow external: now the user must consent per request
	e.do("PUT", "/api/v1/admin/ai-settings", admin, map[string]any{"provider": "gemini", "allowExternal": true, "sttProvider": "none", "ttsProvider": "none"})
	if code, body = e.do("POST", "/api/v1/assistant/ask", "", map[string]any{"question": "How do I get an income certificate?"}); code != 428 {
		t.Fatalf("external AI used without consent: %d %v", code, body)
	}
	// non-admin cannot read settings
	if code, _ = e.do("GET", "/api/v1/admin/ai-settings", user, nil); code != 403 {
		t.Fatalf("user read AI settings: %d", code)
	}
	// invalid settings rejected and not saved
	if code, _ = e.do("PUT", "/api/v1/admin/ai-settings", admin, map[string]any{"provider": "openai_compat", "sttProvider": "none", "ttsProvider": "none"}); code != 422 {
		t.Fatalf("openai_compat without URL accepted: %d", code)
	}
	// reset to environment
	if code, body = e.do("DELETE", "/api/v1/admin/ai-settings", admin, nil); code != 200 || data(body)["source"] != "environment" {
		t.Fatalf("reset: %d %v", code, body)
	}
	// voice not configured => honest 503
	if code, _ = e.do("POST", "/api/v1/voice/speak", "", map[string]any{"text": "namaste", "lang": "hi"}); code != 503 {
		t.Fatalf("speak without TTS: %d", code)
	}
}
