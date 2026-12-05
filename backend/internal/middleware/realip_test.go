package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func clientIP(t *testing.T, hops int, remote, xff string) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	var got string
	r.Use(RealIP(hops))
	r.GET("/", func(c *gin.Context) { got = c.ClientIP() })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = remote
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	r.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

func TestRealIP(t *testing.T) {
	cases := []struct {
		name, remote, xff, want string
		hops                    int
	}{
		{"hops 0 ignores the header", "10.0.0.1:5000", "1.2.3.4", "10.0.0.1", 0},
		{"one proxy", "10.0.0.1:5000", "203.0.113.7", "203.0.113.7", 1},
		{"client tries to spoof, one proxy", "10.0.0.1:5000", "6.6.6.6, 203.0.113.7", "203.0.113.7", 1},
		{"two proxies", "10.0.0.1:5000", "203.0.113.7, 198.51.100.2", "203.0.113.7", 2},
		{"fewer entries than hops keeps socket", "10.0.0.1:5000", "203.0.113.7", "10.0.0.1", 2},
		{"garbage keeps socket", "10.0.0.1:5000", "not-an-ip", "10.0.0.1", 1},
		{"ipv6", "10.0.0.1:5000", "2001:db8::1", "2001:db8::1", 1},
	}
	for _, c := range cases {
		if got := clientIP(t, c.hops, c.remote, c.xff); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
