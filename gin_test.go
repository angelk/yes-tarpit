package tarpit

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestGinMiddleware_404Sleeps(t *testing.T) {
	delay := 80 * time.Millisecond
	r := gin.New()
	r.Use(GinMiddleware(WithDelay(delay)))
	r.NoRoute(GinMiddleware(WithDelay(delay)))
	r.GET("/ok", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	// 404 request should sleep at least delay
	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if elapsed < delay {
		t.Fatalf("expected sleep >= %v, got %v", delay, elapsed)
	}

	// 200 request should not sleep
	start = time.Now()
	reqOK := httptest.NewRequest(http.MethodGet, "/ok", nil)
	recOK := httptest.NewRecorder()
	r.ServeHTTP(recOK, reqOK)
	elapsedOK := time.Since(start)

	if recOK.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recOK.Code)
	}
	if elapsedOK >= delay {
		t.Fatalf("expected no sleep for 200, got %v", elapsedOK)
	}
}

func TestGinMiddleware_EnvReturnsDummy404(t *testing.T) {
	delay := 80 * time.Millisecond
	r := gin.New()
	r.Use(GinMiddleware(WithDelay(delay)))
	r.NoRoute(GinMiddleware(WithDelay(delay)))
	r.GET("/custom.env", func(c *gin.Context) {
		c.String(http.StatusOK, "real")
	})

	// Unmatched .env (404) should sleep and return dummy .env with 404
	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/.env", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if elapsed < delay {
		t.Fatalf("expected sleep >= %v, got %v", delay, elapsed)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "API_KEY=") || !strings.Contains(body, "DB_PASSWORD=") {
		t.Fatalf("expected dummy .env body, got %q", body)
	}

	// Matched .env (200) should pass through without sleep
	start = time.Now()
	reqOK := httptest.NewRequest(http.MethodGet, "/custom.env", nil)
	recOK := httptest.NewRecorder()
	r.ServeHTTP(recOK, reqOK)
	elapsedOK := time.Since(start)

	if recOK.Code != http.StatusOK || recOK.Body.String() != "real" {
		t.Fatalf("expected 200 'real', got %d %q", recOK.Code, recOK.Body.String())
	}
	if elapsedOK >= delay {
		t.Fatalf("expected no sleep for 200 .env, got %v", elapsedOK)
	}
}
