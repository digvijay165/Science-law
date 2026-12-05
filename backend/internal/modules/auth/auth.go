// Package auth handles registration, login, token refresh/rotation, logout and account deletion.
package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"legalease/backend/internal/audit"
	"legalease/backend/internal/httpx"
	"legalease/backend/internal/models"
	"legalease/backend/internal/security"
)

const (
	maxFailedLogins = 5
	lockDuration    = 15 * time.Minute
)

type Module struct {
	DB         *gorm.DB
	Audit      *audit.Logger
	JWTSecret  []byte
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	// BeforeDeleteUser removes files on disk that the database cascade cannot (set by the app wiring).
	BeforeDeleteUser func(ctx context.Context, userID string) error
}

// Register mounts the routes. authed must already require a logged-in user.
func (m *Module) Register(public, authed *gin.RouterGroup, authLimit gin.HandlerFunc) {
	g := public.Group("/auth", authLimit)
	g.POST("/register", m.register)
	g.POST("/login", m.login)
	g.POST("/refresh", m.refresh)
	g.POST("/logout", m.logout)

	authed.GET("/me", m.me)
	authed.PATCH("/me", m.updateMe)
	authed.DELETE("/me", m.deleteMe)
}

type registerReq struct {
	Email         string `json:"email" binding:"required,email,max=254"`
	Password      string `json:"password" binding:"required"`
	FullName      string `json:"fullName" binding:"required,min=2,max=120"`
	Phone         string `json:"phone" binding:"omitempty,numeric,len=10"`
	Role          string `json:"role" binding:"omitempty,oneof=user notary vendor"` // admin cannot self-register
	PreferredLang string `json:"preferredLang" binding:"omitempty,oneof=en hi"`
	StateCode     string `json:"stateCode" binding:"omitempty,len=2,alpha"`
}

var (
	errEmailTaken = httpx.NewError(http.StatusConflict, "email_taken", "An account with this email already exists.", "इस ईमेल से पहले से एक खाता है।")
	errBadLogin   = httpx.NewError(http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect.", "ईमेल या पासवर्ड गलत है।")
	errLocked     = httpx.NewError(http.StatusTooManyRequests, "account_locked", "Too many failed attempts. Try again in 15 minutes.", "बहुत सारे असफल प्रयास। 15 मिनट बाद फिर से प्रयास करें।")
)

func (m *Module) register(c *gin.Context) {
	var req registerReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := security.ValidatePasswordStrength(req.Password); err != nil {
		e := httpx.NewError(http.StatusUnprocessableEntity, "weak_password", err.Error(), "पासवर्ड कम से कम 10 अक्षर का हो और उसमें एक अक्षर और एक अंक हो।")
		httpx.Fail(c, e)
		return
	}
	hash, err := security.HashPassword(req.Password)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	now := time.Now().UTC()
	u := models.User{
		ID: models.NewID(), Email: strings.ToLower(strings.TrimSpace(req.Email)), Phone: req.Phone,
		FullName: strings.TrimSpace(req.FullName), PasswordHash: hash, Role: orDefault(req.Role, models.RoleUser),
		PreferredLang: orDefault(req.PreferredLang, "en"), StateCode: strings.ToUpper(orDefault(req.StateCode, "RJ")),
		IsActive: true, CreatedAt: now, UpdatedAt: now,
	}
	var count int64
	m.DB.Model(&models.User{}).Where("email = ?", u.Email).Count(&count)
	if count > 0 {
		httpx.Fail(c, errEmailTaken)
		return
	}
	if err := m.DB.Create(&u).Error; err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			httpx.Fail(c, errEmailTaken)
			return
		}
		httpx.Fail(c, err)
		return
	}
	c.Set("userId", u.ID)
	m.Audit.Record(c, "auth.register", "user", u.ID, map[string]any{"role": u.Role})
	m.issue(c, &u, http.StatusCreated)
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,max=128"`
}

func (m *Module) login(c *gin.Context) {
	var req loginReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	var u models.User
	err := m.DB.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Hash anyway so response time does not reveal whether the email exists.
		_, _ = security.VerifyPassword(req.Password, dummyHash)
		httpx.Fail(c, errBadLogin)
		return
	} else if err != nil {
		httpx.Fail(c, err)
		return
	}
	now := time.Now().UTC()
	if u.LockedUntil != nil && u.LockedUntil.After(now) {
		httpx.Fail(c, errLocked)
		return
	}
	ok, err := security.VerifyPassword(req.Password, u.PasswordHash)
	if err != nil || !ok || !u.IsActive {
		u.FailedLogins++
		updates := map[string]any{"failed_logins": u.FailedLogins}
		if u.FailedLogins >= maxFailedLogins {
			until := now.Add(lockDuration)
			updates["locked_until"] = until
			updates["failed_logins"] = 0
			m.Audit.Record(c, "auth.locked", "user", u.ID, nil)
		}
		m.DB.Model(&u).Updates(updates)
		m.Audit.Record(c, "auth.login_failed", "user", u.ID, nil)
		httpx.Fail(c, errBadLogin)
		return
	}
	m.DB.Model(&u).Updates(map[string]any{"failed_logins": 0, "locked_until": nil})
	c.Set("userId", u.ID)
	m.Audit.Record(c, "auth.login", "user", u.ID, nil)
	m.issue(c, &u, http.StatusOK)
}

type refreshReq struct {
	RefreshToken string `json:"refreshToken" binding:"required,max=128"`
}

// refresh rotates the refresh token: the old one is revoked and a new pair is issued.
// Re-use of a revoked token revokes every token of that user (likely theft).
func (m *Module) refresh(c *gin.Context) {
	var req refreshReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	var rt models.RefreshToken
	if err := m.DB.Where("token_hash = ?", security.HashToken(req.RefreshToken)).First(&rt).Error; err != nil {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	now := time.Now().UTC()
	if rt.RevokedAt != nil {
		m.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", rt.UserID).Update("revoked_at", now)
		m.Audit.RecordSystem("auth.refresh_reuse_detected", "user", rt.UserID, nil)
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	if rt.ExpiresAt.Before(now) {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	var u models.User
	if err := m.DB.First(&u, "id = ?", rt.UserID).Error; err != nil || !u.IsActive {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	m.DB.Model(&rt).Update("revoked_at", now)
	m.issue(c, &u, http.StatusOK)
}

func (m *Module) logout(c *gin.Context) {
	var req refreshReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	m.DB.Model(&models.RefreshToken{}).Where("token_hash = ? AND revoked_at IS NULL", security.HashToken(req.RefreshToken)).
		Update("revoked_at", time.Now().UTC())
	c.Status(http.StatusNoContent)
}

func (m *Module) issue(c *gin.Context, u *models.User, status int) {
	access, exp, err := security.IssueAccessToken(m.JWTSecret, u.ID, u.Role, m.AccessTTL)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	token, hash, err := security.NewRefreshToken()
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	ua := c.Request.UserAgent()
	if len(ua) > 200 {
		ua = ua[:200]
	}
	rt := models.RefreshToken{ID: models.NewID(), UserID: u.ID, TokenHash: hash, ExpiresAt: time.Now().UTC().Add(m.RefreshTTL),
		IP: c.ClientIP(), UserAgent: ua, CreatedAt: time.Now().UTC()}
	if err := m.DB.Create(&rt).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, status, gin.H{
		"user": u, "accessToken": access, "accessTokenExpiresAt": exp,
		"refreshToken": token, "refreshTokenExpiresAt": rt.ExpiresAt, "tokenType": "Bearer",
	})
}

func (m *Module) me(c *gin.Context) {
	var u models.User
	if err := m.DB.First(&u, "id = ?", httpx.UserID(c)).Error; err != nil {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	httpx.OK(c, http.StatusOK, u)
}

type updateMeReq struct {
	FullName      *string `json:"fullName" binding:"omitempty,min=2,max=120"`
	Phone         *string `json:"phone" binding:"omitempty,numeric,len=10"`
	PreferredLang *string `json:"preferredLang" binding:"omitempty,oneof=en hi"`
	StateCode     *string `json:"stateCode" binding:"omitempty,len=2,alpha"`
}

func (m *Module) updateMe(c *gin.Context) {
	var req updateMeReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	updates := map[string]any{"updated_at": time.Now().UTC()}
	if req.FullName != nil {
		updates["full_name"] = strings.TrimSpace(*req.FullName)
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.PreferredLang != nil {
		updates["preferred_lang"] = *req.PreferredLang
	}
	if req.StateCode != nil {
		updates["state_code"] = strings.ToUpper(*req.StateCode)
	}
	if err := m.DB.Model(&models.User{}).Where("id = ?", httpx.UserID(c)).Updates(updates).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	m.me(c)
}

type deleteMeReq struct {
	Password string `json:"password" binding:"required,max=128"`
}

// deleteMe permanently deletes the account: encrypted files on disk, then every row (FK cascade).
func (m *Module) deleteMe(c *gin.Context) {
	var req deleteMeReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	var u models.User
	if err := m.DB.First(&u, "id = ?", httpx.UserID(c)).Error; err != nil {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}
	if ok, _ := security.VerifyPassword(req.Password, u.PasswordHash); !ok {
		httpx.Fail(c, errBadLogin)
		return
	}
	if m.BeforeDeleteUser != nil {
		if err := m.BeforeDeleteUser(c.Request.Context(), u.ID); err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	if err := m.DB.Delete(&models.User{}, "id = ?", u.ID).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	m.Audit.Record(c, "auth.account_deleted", "user", u.ID, nil)
	c.Status(http.StatusNoContent)
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// dummyHash is a valid Argon2id hash of a random string, used to equalise login timing.
var dummyHash = func() string {
	h, _ := security.HashPassword("timing-equaliser-not-a-real-password")
	return h
}()
