package tarpit_test

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	tarpit "github.com/angelk/yes-tarpit"
	"github.com/angelk/yes-tarpit/testserver"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestGinMiddleware_404SleepsOnce(t *testing.T) {
	delay := 60 * time.Millisecond
	r := gin.New()
	// Registering via r.Use alone handles all 404s; even if also registered on NoRoute, it must not double-sleep.
	mw := tarpit.GinMiddleware(tarpit.WithDelay(delay))
	r.Use(mw)
	r.NoRoute(mw)
	r.GET("/ok", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if elapsed < delay || elapsed >= 2*delay {
		t.Fatalf("expected single sleep in [%v, %v), got %v", delay, 2*delay, elapsed)
	}

	// 200 request should not sleep
	start = time.Now()
	reqOK := httptest.NewRequest(http.MethodGet, "/ok", nil)
	recOK := httptest.NewRecorder()
	r.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK || time.Since(start) >= delay {
		t.Fatalf("expected immediate 200, got code=%d", recOK.Code)
	}
}

func TestGinMiddleware_EnvReturnsDummy200(t *testing.T) {
	delay := 60 * time.Millisecond
	r := gin.New()
	r.Use(tarpit.GinMiddleware(tarpit.WithDelay(delay)))
	r.GET("/custom.env", func(c *gin.Context) {
		c.String(http.StatusOK, "real")
	})

	// Unmatched .env (404) should return dummy .env immediately with 200 OK
	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/.env", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if elapsed >= delay {
		t.Fatalf("expected no sleep for .env, got %v", elapsed)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "API_KEY=") || !strings.Contains(body, "DB_PASSWORD=") {
		t.Fatalf("expected dummy .env body, got %q", body)
	}

	// Matched .env (200) should pass through untouched
	reqOK := httptest.NewRequest(http.MethodGet, "/custom.env", nil)
	recOK := httptest.NewRecorder()
	r.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK || recOK.Body.String() != "real" {
		t.Fatalf("expected 200 'real', got %d %q", recOK.Code, recOK.Body.String())
	}
}

func TestGinMiddleware_StaticFSAndAllTraps(t *testing.T) {
	fsys, err := testserver.PublicFS()
	if err != nil {
		t.Fatal(err)
	}

	delay := 120 * time.Millisecond
	var (
		mu    sync.Mutex
		kinds []tarpit.TrapKind
	)
	r := gin.New()
	r.Use(tarpit.GinMiddleware(
		tarpit.WithDelay(delay),
		tarpit.WithOnTrap(func(req *http.Request, kind tarpit.TrapKind) {
			mu.Lock()
			kinds = append(kinds, kind)
			mu.Unlock()
		}),
	))
	r.StaticFS("/", fsys)

	// 1. Existing static file passes through immediately
	start := time.Now()
	okRec := httptest.NewRecorder()
	r.ServeHTTP(okRec, httptest.NewRequest(http.MethodGet, "/hello.txt", nil))
	if okRec.Code != http.StatusOK || time.Since(start) >= delay {
		t.Fatalf("expected immediate 200 for static file, got %d", okRec.Code)
	}

	// 2. Missing .env under StaticFS returns clean 200 dummy .env (no "404 page not found" prefix)
	envRec := httptest.NewRecorder()
	r.ServeHTTP(envRec, httptest.NewRequest(http.MethodGet, "/.env", nil))
	if envRec.Code != http.StatusOK || strings.Contains(envRec.Body.String(), "404") || !strings.Contains(envRec.Body.String(), "API_KEY=") {
		t.Fatalf("expected clean 200 dummy .env with StaticFS, got code=%d body=%q", envRec.Code, envRec.Body.String())
	}

	// 3. Missing .zip under StaticFS trickle-streams valid zip archive
	zipRec := httptest.NewRecorder()
	r.ServeHTTP(zipRec, httptest.NewRequest(http.MethodGet, "/backup.zip", nil))
	if zipRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for StaticFS .zip trap, got %d", zipRec.Code)
	}
	if _, err := zip.NewReader(bytes.NewReader(zipRec.Body.Bytes()), int64(zipRec.Body.Len())); err != nil {
		t.Fatalf("expected valid zip payload under StaticFS, got err=%v", err)
	}

	// 4. Missing directory trap under StaticFS returns escaped HTML listing
	dirRec := httptest.NewRecorder()
	r.ServeHTTP(dirRec, httptest.NewRequest(http.MethodGet, "/admin/<b>xss</b>", nil))
	if dirRec.Code != http.StatusOK || strings.Contains(dirRec.Body.String(), "<b>xss</b>") || !strings.Contains(dirRec.Body.String(), "&lt;b&gt;xss&lt;/b&gt;") {
		t.Fatalf("expected escaped 200 HTML dir listing under StaticFS, got code=%d body=%q", dirRec.Code, dirRec.Body.String())
	}

	// 5. Missing regular file under StaticFS sleeps and returns 404
	missStart := time.Now()
	missRec := httptest.NewRecorder()
	r.ServeHTTP(missRec, httptest.NewRequest(http.MethodGet, "/does-not-exist.txt", nil))
	if missRec.Code != http.StatusNotFound || time.Since(missStart) < delay {
		t.Fatalf("expected delayed 404 under StaticFS, got code=%d", missRec.Code)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(kinds) != 4 {
		t.Fatalf("expected 4 trap callbacks, got %v", kinds)
	}
}

func TestGinMiddleware_PreservesJSON404OnLegitimateAPIRoutes(t *testing.T) {
	delay := 40 * time.Millisecond
	r := gin.New()
	r.Use(tarpit.GinMiddleware(tarpit.WithDelay(delay)))
	r.GET("/api/promo-codes/:code", func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "code_not_found"})
	})
	r.POST("/admin", func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "admin_post_404"})
	})

	// Segment "promo-codes" must not trigger "code" dir trap
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/api/promo-codes/SAVE20", nil))
	if rec1.Code != http.StatusNotFound || !strings.Contains(rec1.Body.String(), "code_not_found") {
		t.Fatalf("expected JSON 404 preserved, got %d %q", rec1.Code, rec1.Body.String())
	}

	// POST /admin must not trigger dir trap
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/admin", nil))
	if rec2.Code != http.StatusNotFound || !strings.Contains(rec2.Body.String(), "admin_post_404") {
		t.Fatalf("expected POST JSON 404 preserved, got %d %q", rec2.Code, rec2.Body.String())
	}
}
