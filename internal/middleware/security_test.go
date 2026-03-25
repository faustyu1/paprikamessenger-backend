package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/time/rate"
)

// ---- SecurityHeaders ----

func TestSecurityHeadersAreSet(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := SecurityHeaders(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	if err := handler(c); err != nil {
		t.Fatalf("SecurityHeaders: %v", err)
	}

	expected := map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"X-XSS-Protection":          "1; mode=block",
		"Strict-Transport-Security": "max-age=31536000; includeSubDomains; preload",
		"Referrer-Policy":           "strict-origin-when-cross-origin",
		"Permissions-Policy":        "camera=(), microphone=(), geolocation=()",
	}

	for header, want := range expected {
		got := rec.Header().Get(header)
		if got != want {
			t.Errorf("header %q: got %q, want %q", header, got, want)
		}
	}
}

func TestSecurityHeadersCallsNext(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	called := false
	handler := SecurityHeaders(func(c echo.Context) error {
		called = true
		return c.String(http.StatusOK, "ok")
	})
	handler(c)

	if !called {
		t.Error("SecurityHeaders must call next handler")
	}
}

// ---- IPRateLimiter ----

func TestIPRateLimiterAllowsWithinBurst(t *testing.T) {
	rl := NewIPRateLimiter(rate.Limit(100), 5)
	e := echo.New()

	handler := rl.Middleware()(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Real-IP", "1.2.3.4")
		rec := httptest.NewRecorder()
		if err := handler(e.NewContext(req, rec)); err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}
		if rec.Code != http.StatusOK {
			t.Errorf("request %d: expected 200, got %d", i, rec.Code)
		}
	}
}

func TestIPRateLimiterBlocksOverBurst(t *testing.T) {
	rl := NewIPRateLimiter(rate.Limit(0.001), 1) // refill extremely slow, burst=1
	e := echo.New()

	handler := rl.Middleware()(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	ip := "2.3.4.5"
	send := func() int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Real-IP", ip)
		rec := httptest.NewRecorder()
		_ = handler(e.NewContext(req, rec))
		return rec.Code
	}

	if code := send(); code != http.StatusOK {
		t.Errorf("first request: expected 200, got %d", code)
	}
	if code := send(); code != http.StatusTooManyRequests {
		t.Errorf("second request: expected 429, got %d", code)
	}
}

func TestIPRateLimiterDifferentIPsAreIndependent(t *testing.T) {
	rl := NewIPRateLimiter(rate.Limit(0.001), 1)
	e := echo.New()

	handler := rl.Middleware()(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	sendFromIP := func(ip string) int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Real-IP", ip)
		rec := httptest.NewRecorder()
		_ = handler(e.NewContext(req, rec))
		return rec.Code
	}

	sendFromIP("10.0.0.1") // exhaust burst for IP 1
	if code := sendFromIP("10.0.0.1"); code != http.StatusTooManyRequests {
		t.Errorf("IP1 second: expected 429, got %d", code)
	}
	// IP2 must still get through
	if code := sendFromIP("10.0.0.2"); code != http.StatusOK {
		t.Errorf("IP2 first: expected 200, got %d", code)
	}
}

func TestIPRateLimiterGetLimiterSameIP(t *testing.T) {
	rl := NewIPRateLimiter(rate.Limit(10), 5)
	l1 := rl.getLimiter("5.5.5.5")
	l2 := rl.getLimiter("5.5.5.5")
	if l1 != l2 {
		t.Error("same IP should get the same limiter instance")
	}
}

func TestIPRateLimiterGetLimiterDifferentIPs(t *testing.T) {
	rl := NewIPRateLimiter(rate.Limit(10), 5)
	l1 := rl.getLimiter("6.6.6.6")
	l2 := rl.getLimiter("7.7.7.7")
	if l1 == l2 {
		t.Error("different IPs must have different limiters")
	}
}

func TestIPRateLimiterUpdatesLastSeen(t *testing.T) {
	rl := NewIPRateLimiter(rate.Limit(10), 5)
	before := time.Now()
	rl.getLimiter("8.8.8.8")
	entry := rl.limiters["8.8.8.8"]
	if entry.lastSeen.Before(before) {
		t.Error("lastSeen should be updated after getLimiter call")
	}
}
