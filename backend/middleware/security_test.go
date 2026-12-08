package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func makeJWT(t *testing.T, secret string, method jwt.SigningMethod, role string) string {
	t.Helper()
	claims := jwt.MapClaims{
		"user_id": 1,
		"email":   "admin@bellaboutique.com",
		"role":    role,
		"exp":     time.Now().Add(time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(method, claims)
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign jwt: %v", err)
	}
	return signed
}

func TestAuthRequired(t *testing.T) {
	secret := "test-secret-with-enough-length-32chars"
	r := gin.New()
	r.GET("/admin/test", AuthRequired(secret, nil), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	r.POST("/admin/test", AuthRequired(secret, nil), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	t.Run("valid admin HS256 token", func(t *testing.T) {
		tok := makeJWT(t, secret, jwt.SigningMethodHS256, "admin")
		req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("valid admin HttpOnly cookie on GET", func(t *testing.T) {
		tok := makeJWT(t, secret, jwt.SigningMethodHS256, "admin")
		req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
		req.AddCookie(&http.Cookie{Name: AdminCookieName, Value: tok})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("cookie POST without X-Requested-With returns 403", func(t *testing.T) {
		tok := makeJWT(t, secret, jwt.SigningMethodHS256, "admin")
		req := httptest.NewRequest(http.MethodPost, "/admin/test", nil)
		req.AddCookie(&http.Cookie{Name: AdminCookieName, Value: tok})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", w.Code)
		}
	})

	t.Run("cookie POST with X-Requested-With returns 200", func(t *testing.T) {
		tok := makeJWT(t, secret, jwt.SigningMethodHS256, "admin")
		req := httptest.NewRequest(http.MethodPost, "/admin/test", nil)
		req.AddCookie(&http.Cookie{Name: AdminCookieName, Value: tok})
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
	})

	t.Run("non-admin role returns 403", func(t *testing.T) {
		tok := makeJWT(t, secret, jwt.SigningMethodHS256, "customer")
		req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", w.Code)
		}
	})

	t.Run("missing token returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", w.Code)
		}
	})

	t.Run("invalid signing method HS512 returns 401", func(t *testing.T) {
		tok := makeJWT(t, secret, jwt.SigningMethodHS512, "admin")
		req := httptest.NewRequest(http.MethodGet, "/admin/test", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", w.Code)
		}
	})
}

func TestRateLimiter(t *testing.T) {
	r := gin.New()
	r.GET("/limited", RateLimiter(2, time.Minute), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i+1, w.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/limited", nil)
	req.RemoteAddr = "192.0.2.10:1234"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 3rd request, got %d", w.Code)
	}
}

func TestSecurityHeaders(t *testing.T) {
	r := gin.New()
	r.Use(SecurityHeaders(true))
	r.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing X-Content-Type-Options header")
	}
	if w.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing X-Frame-Options header")
	}
	if w.Header().Get("Strict-Transport-Security") == "" {
		t.Fatalf("expected Strict-Transport-Security in prod")
	}
}
