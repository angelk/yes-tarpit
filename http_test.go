package tarpit

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestHTTPMiddleware_404SleepsAndPreservesCustomBody(t *testing.T) {
	delay := 50 * time.Millisecond
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Custom", "ok")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/custom-404", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Error-Code", "E404")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"missing"}`))
	})

	handler := HTTPMiddleware(WithDelay(delay))(mux)

	// Custom 404 request should sleep and preserve custom headers and body
	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/custom-404", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if elapsed < delay {
		t.Fatalf("expected sleep >= %v, got %v", delay, elapsed)
	}
	if rec.Body.String() != `{"error":"missing"}` || rec.Header().Get("X-Error-Code") != "E404" {
		t.Fatalf("expected custom 404 body and header preserved, got %q headers=%v", rec.Body.String(), rec.Header())
	}

	// 200 request should not sleep
	start = time.Now()
	reqOK := httptest.NewRequest(http.MethodGet, "/ok", nil)
	recOK := httptest.NewRecorder()
	handler.ServeHTTP(recOK, reqOK)
	elapsedOK := time.Since(start)

	if recOK.Code != http.StatusOK || recOK.Header().Get("X-Custom") != "ok" {
		t.Fatalf("expected status 200 with header, got %d", recOK.Code)
	}
	if elapsedOK >= delay {
		t.Fatalf("expected no sleep for 200, got %v", elapsedOK)
	}
}

func TestHTTPMiddleware_EnvReturnsDummy200WithoutLeaking404Headers(t *testing.T) {
	delay := 60 * time.Millisecond
	mux := http.NewServeMux()
	mux.HandleFunc("/custom.env", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("real"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-From-404", "should-not-leak")
		http.NotFound(w, r)
	})

	handler := HTTPMiddleware(WithDelay(delay))(mux)

	// Unmatched .env (404) should return dummy .env immediately with 200 OK and clean headers
	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/.env.local", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if elapsed >= delay {
		t.Fatalf("expected no sleep for .env, got %v", elapsed)
	}
	if rec.Header().Get("X-From-404") != "" {
		t.Fatalf("expected 404 handler header not to leak onto 200 trap, got %v", rec.Header())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "API_KEY=") || !strings.Contains(body, "DB_PASSWORD=") {
		t.Fatalf("expected dummy .env body, got %q", body)
	}

	// HEAD /.env should return 200 with Content-Length and empty body
	headReq := httptest.NewRequest(http.MethodHead, "/.env", nil)
	headRec := httptest.NewRecorder()
	handler.ServeHTTP(headRec, headReq)
	if headRec.Code != http.StatusOK || headRec.Body.Len() != 0 || headRec.Header().Get("Content-Length") == "" {
		t.Fatalf("expected HEAD /.env 200 with empty body and Content-Length, got code=%d len=%d headers=%v", headRec.Code, headRec.Body.Len(), headRec.Header())
	}

	// Matched .env (200) should pass through untouched
	reqOK := httptest.NewRequest(http.MethodGet, "/custom.env", nil)
	recOK := httptest.NewRecorder()
	handler.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK || recOK.Body.String() != "real" {
		t.Fatalf("expected 200 'real', got %d %q", recOK.Code, recOK.Body.String())
	}
}

func TestHTTPMiddleware_ArchiveTrickleAndContextCancel(t *testing.T) {
	delay := 60 * time.Millisecond
	handler := HTTPMiddleware(WithDelay(delay))(http.NewServeMux())

	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/db_backup.zip", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for archive trap, got %d", rec.Code)
	}
	if elapsed < delay {
		t.Fatalf("expected archive trickle >= %v, got %v", delay, elapsed)
	}
	if got := rec.Header().Get("Content-Disposition"); got != `attachment; filename="db_backup.zip"` {
		t.Fatalf("unexpected Content-Disposition: %q", got)
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil || len(zr.File) != 1 {
		t.Fatalf("expected valid trickled zip archive, got err=%v", err)
	}

	// Context cancellation partway through trickle should abort early and write fewer bytes
	longHandler := HTTPMiddleware(WithDelay(400 * time.Millisecond))(http.NewServeMux())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	startCancel := time.Now()
	cancelReq := httptest.NewRequest(http.MethodGet, "/db_backup.zip", nil).WithContext(ctx)
	cancelRec := httptest.NewRecorder()
	longHandler.ServeHTTP(cancelRec, cancelReq)
	if time.Since(startCancel) > 200*time.Millisecond {
		t.Fatalf("expected early exit on context cancellation, took %v", time.Since(startCancel))
	}
	if cancelRec.Body.Len() >= rec.Body.Len() {
		t.Fatalf("expected partial archive body on early cancel, got %d >= %d", cancelRec.Body.Len(), rec.Body.Len())
	}
}

func TestHTTPMiddleware_DirListingXSSAndMethodAndSegmentGuards(t *testing.T) {
	delay := 40 * time.Millisecond
	mux := http.NewServeMux()
	mux.HandleFunc("/api/promo-codes/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"invalid_code"}`))
	})
	handler := HTTPMiddleware(WithDelay(delay))(mux)

	// GET /admin/<script>... triggers dir trap with escaped HTML
	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/admin/<script>alert(1)</script>", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || time.Since(start) < delay {
		t.Fatalf("expected delayed 200 dir trap, got code=%d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "<script>") || !strings.Contains(rec.Body.String(), "&lt;script&gt;") {
		t.Fatalf("expected escaped HTML in dir trap, got:\n%s", rec.Body.String())
	}

	// POST /admin returning 404 must NOT be hijacked into a 200 HTML response
	postReq := httptest.NewRequest(http.MethodPost, "/admin", nil)
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusNotFound {
		t.Fatalf("expected POST /admin to remain 404, got %d", postRec.Code)
	}

	// GET /api/promo-codes/SUMMER25 contains substring "code" but not segment "code": must stay 404 JSON
	apiReq := httptest.NewRequest(http.MethodGet, "/api/promo-codes/SUMMER25", nil)
	apiRec := httptest.NewRecorder()
	handler.ServeHTTP(apiRec, apiReq)
	if apiRec.Code != http.StatusNotFound || apiRec.Body.String() != `{"error":"invalid_code"}` {
		t.Fatalf("expected legitimate API 404 preserved, got %d %q", apiRec.Code, apiRec.Body.String())
	}
}

func TestHTTPMiddleware_MaxConcurrentAndOptions(t *testing.T) {
	delay := 150 * time.Millisecond
	var (
		mu    sync.Mutex
		traps []TrapKind
	)

	handler := HTTPMiddleware(
		WithDelay(delay),
		WithMaxConcurrent(1),
		WithIgnorePrefixes("/healthz", "api/v1/"),
		WithEnvTrap(false),
		WithOnTrap(func(r *http.Request, kind TrapKind) {
			mu.Lock()
			traps = append(traps, kind)
			mu.Unlock()
		}),
	)(http.NewServeMux())

	// Ignored prefix skips delay and traps completely
	start := time.Now()
	igReq := httptest.NewRequest(http.MethodGet, "/api/v1/missing", nil)
	igRec := httptest.NewRecorder()
	handler.ServeHTTP(igRec, igReq)
	if igRec.Code != http.StatusNotFound || time.Since(start) >= delay {
		t.Fatalf("expected ignored prefix to return 404 immediately, got code=%d elapsed=%v", igRec.Code, time.Since(start))
	}

	// WithEnvTrap(false) falls back to delayed 404 (TrapNotFound) instead of 200 dummy .env
	envReq := httptest.NewRequest(http.MethodGet, "/.env", nil)
	envRec := httptest.NewRecorder()
	handler.ServeHTTP(envRec, envReq)
	if envRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when env trap disabled, got %d", envRec.Code)
	}

	// Concurrency cap = 1: while one request is sleeping, a second concurrent 404 returns immediately
	started := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		r1 := httptest.NewRequest(http.MethodGet, "/slow1", nil)
		w1 := httptest.NewRecorder()
		close(started)
		handler.ServeHTTP(w1, r1)
	}()
	<-started
	time.Sleep(15 * time.Millisecond)

	overflowStart := time.Now()
	r2 := httptest.NewRequest(http.MethodGet, "/slow2", nil)
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, r2)
	overflowElapsed := time.Since(overflowStart)
	<-done

	if w2.Code != http.StatusNotFound || overflowElapsed >= delay/2 {
		t.Fatalf("expected saturated tarpit to return 404 immediately, got code=%d elapsed=%v", w2.Code, overflowElapsed)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(traps) != 2 || traps[0] != TrapNotFound || traps[1] != TrapNotFound {
		t.Fatalf("expected 2 TrapNotFound callbacks (ignored and overflow skipped), got %v", traps)
	}
}

func TestHTTPMiddleware_PreservesFlusherAndUnwrap(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		rc := http.NewResponseController(w)
		_, _ = w.Write([]byte("chunk1"))
		if err := rc.Flush(); err != nil {
			t.Errorf("expected ResponseController.Flush to succeed via Unwrap, got %v", err)
		}
	})

	handler := HTTPMiddleware(WithDelay(50 * time.Millisecond))(mux)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stream", nil))
	if !rec.Flushed || rec.Body.String() != "chunk1" {
		t.Fatalf("expected flushed stream response, Flushed=%v body=%q", rec.Flushed, rec.Body.String())
	}
}
