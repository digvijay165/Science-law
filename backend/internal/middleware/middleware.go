// Package middleware contains the HTTP security layers applied before any handler runs.
package middleware

import (
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"legalease/backend/internal/httpx"
	"legalease/backend/internal/security"
)

// RequestID tags each request so logs and error responses can be correlated.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := uuid.NewString()
		c.Set("requestId", id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

// Logger writes one structured line per request. It never logs bodies, tokens or query strings
// (query strings can contain personal data).
func Logger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		attrs := []any{
			"requestId", c.GetString("requestId"), "method", c.Request.Method, "path", c.FullPath(),
			"status", c.Writer.Status(), "ms", time.Since(start).Milliseconds(),
		}
		if len(c.Errors) > 0 {
			log.Error("request failed", append(attrs, "err", c.Errors.String())...)
			return
		}
		log.Info("request", attrs...)
	}
}

// Recovery turns panics into a generic 500 without leaking stack traces to the client.
func Recovery(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic", "requestId", c.GetString("requestId"), "panic", r)
				httpx.Fail(c, httpx.ErrInternal)
			}
		}()
		c.Next()
	}
}

// SecureHeaders sets defensive response headers. The API only serves JSON and file downloads,
// so the CSP can be maximally strict.
func SecureHeaders(production bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'")
		h.Set("Cross-Origin-Resource-Policy", "same-site")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Cache-Control", "no-store")
		if production {
			h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		}
		c.Next()
	}
}

// CORS allows only the configured frontend origins. Credentials are not needed because the API
// uses Authorization headers, not cookies.
func CORS(origins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && slices.Contains(origins, origin) {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept-Language")
			h.Set("Access-Control-Expose-Headers", "X-Request-ID, Content-Disposition")
			h.Set("Access-Control-Max-Age", "600")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// RealIP replaces the socket address with the client address when the server runs behind
// `hops` reverse proxies. Each proxy APPENDS the address it received the request from to
// X-Forwarded-For, so the entry `hops` places from the right was written by our outermost
// proxy and cannot be forged by the client (anything a client sends ends up further left).
// With hops = 0 the header is ignored completely.
func RealIP(hops int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if hops > 0 {
			parts := strings.Split(c.GetHeader("X-Forwarded-For"), ",")
			if len(parts) >= hops {
				ip := strings.TrimSpace(parts[len(parts)-hops])
				if addr, err := netip.ParseAddr(ip); err == nil {
					c.Request.RemoteAddr = netip.AddrPortFrom(addr.Unmap(), 0).String()
				}
			}
		}
		c.Next()
	}
}

// BodyLimit caps request bodies; uploads use their own larger limit.
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

// RateLimiter is an in-memory per-key token bucket. Fine for one process; use Redis if you scale out.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rps     rate.Limit
	burst   int
}

type bucket struct {
	lim  *rate.Limiter
	seen time.Time
}

func NewRateLimiter(rps float64, burst int) *RateLimiter {
	rl := &RateLimiter{buckets: map[string]*bucket{}, rps: rate.Limit(rps), burst: burst}
	go rl.gc()
	return rl
}

func (rl *RateLimiter) gc() {
	for range time.Tick(time.Minute) {
		rl.mu.Lock()
		for k, b := range rl.buckets {
			if time.Since(b.seen) > 10*time.Minute {
				delete(rl.buckets, k)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{lim: rate.NewLimiter(rl.rps, rl.burst)}
		rl.buckets[key] = b
	}
	b.seen = time.Now()
	rl.mu.Unlock()
	return b.lim.Allow()
}

var errTooMany = httpx.NewError(http.StatusTooManyRequests, "rate_limited",
	"Too many requests. Please wait a moment and try again.", "बहुत सारे अनुरोध। कृपया थोड़ी देर बाद फिर से प्रयास करें।")

// Limit applies the limiter keyed by user ID when logged in, else by client IP.
func Limit(rl *RateLimiter, scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetString("userId")
		if key == "" {
			key = c.ClientIP()
		}
		if !rl.Allow(scope + ":" + key) {
			c.Header("Retry-After", "10")
			httpx.Fail(c, errTooMany)
			return
		}
		c.Next()
	}
}

// Authenticate parses a Bearer token if present. It never rejects; RequireAuth/RequireRoles do that.
func Authenticate(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if strings.HasPrefix(h, "Bearer ") {
			if claims, err := security.ParseAccessToken(secret, strings.TrimPrefix(h, "Bearer ")); err == nil {
				c.Set("userId", claims.Subject)
				c.Set("role", claims.Role)
			} else {
				c.Set("authError", true)
			}
		}
		c.Next()
	}
}

// RequireAuth rejects guests.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("userId") == "" {
			httpx.Fail(c, httpx.ErrUnauthorized)
			return
		}
		c.Next()
	}
}

// RequireRoles rejects users whose role is not in the list. Admin is NOT implicitly allowed:
// list it explicitly where admins should have access (deny by default).
func RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("userId") == "" {
			httpx.Fail(c, httpx.ErrUnauthorized)
			return
		}
		if !slices.Contains(roles, c.GetString("role")) {
			httpx.Fail(c, httpx.ErrForbidden)
			return
		}
		c.Next()
	}
}
