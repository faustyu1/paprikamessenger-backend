package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"golang.org/x/time/rate"
)

func TestRateLimiterAllowsWithinBurst(t *testing.T) {
	rl := NewRateLimiter(rate.Limit(10), 5) // 10 req/s, burst 5
	e := echo.New()

	handler := rl.Middleware()(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Real-IP", "1.2.3.4")
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		if err := handler(c); err != nil {
			t.Fatalf("request %d: unexpected error %v", i, err)
		}
		if rec.Code != http.StatusOK {
			t.Errorf("request %d: expected 200, got %d", i, rec.Code)
		}
	}
}

func TestRateLimiterBlocksOverBurst(t *testing.T) {
	// burst=1 means only 1 request allowed without waiting
	rl := NewRateLimiter(rate.Limit(0.001), 1) // very slow refill, burst 1
	e := echo.New()

	handler := rl.Middleware()(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	send := func() int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Real-IP", "9.9.9.9")
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		_ = handler(c)
		return rec.Code
	}

	// First request should pass
	if code := send(); code != http.StatusOK {
		t.Errorf("first request: expected 200, got %d", code)
	}
	// Second request should be rate limited
	if code := send(); code != http.StatusTooManyRequests {
		t.Errorf("second request: expected 429, got %d", code)
	}
}

func TestRateLimiterDifferentIPsAreIndependent(t *testing.T) {
	rl := NewRateLimiter(rate.Limit(0.001), 1) // burst=1
	e := echo.New()

	handler := rl.Middleware()(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	sendFromIP := func(ip string) int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Real-IP", ip)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		_ = handler(c)
		return rec.Code
	}

	// IP A: first request passes
	if code := sendFromIP("10.0.0.1"); code != http.StatusOK {
		t.Errorf("IP A first: expected 200, got %d", code)
	}
	// IP A: second request blocked
	if code := sendFromIP("10.0.0.1"); code != http.StatusTooManyRequests {
		t.Errorf("IP A second: expected 429, got %d", code)
	}
	// IP B: first request must still pass (independent bucket)
	if code := sendFromIP("10.0.0.2"); code != http.StatusOK {
		t.Errorf("IP B first: expected 200, got %d", code)
	}
}

func TestRateLimiterResponseBody(t *testing.T) {
	rl := NewRateLimiter(rate.Limit(0.001), 1)
	e := echo.New()

	handler := rl.Middleware()(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	ip := "5.5.5.5"
	send := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Real-IP", ip)
		rec := httptest.NewRecorder()
		_ = handler(e.NewContext(req, rec))
		return rec
	}

	send() // consume the burst
	rec := send()

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rec.Code)
	}
	body := rec.Body.String()
	if body == "" {
		t.Error("expected non-empty body on rate limit response")
	}
}

func TestGetLimiterCreatesNewLimiterForNewIP(t *testing.T) {
	rl := NewRateLimiter(rate.Limit(10), 5)

	l1 := rl.getLimiter("192.168.1.1")
	l2 := rl.getLimiter("192.168.1.2")

	if l1 == l2 {
		t.Error("different IPs should get different limiters")
	}
}

func TestGetLimiterReturnsSameLimiterForSameIP(t *testing.T) {
	rl := NewRateLimiter(rate.Limit(10), 5)

	l1 := rl.getLimiter("192.168.0.1")
	l2 := rl.getLimiter("192.168.0.1")

	if l1 != l2 {
		t.Error("same IP should always get the same limiter instance")
	}
}
