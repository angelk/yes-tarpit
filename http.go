package tarpit

import (
	"bytes"
	"net/http"
)

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
	is404      bool
	body       bytes.Buffer
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	if code == http.StatusNotFound {
		r.is404 = true
		return
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.is404 {
		return r.body.Write(b)
	}
	return r.ResponseWriter.Write(b)
}

// HTTPMiddleware returns a net/http middleware that sleeps for the configured
// duration (default 5s) whenever the wrapped handler responds with 404 Not Found.
// If the 404 request path ends in .env, it returns a dummy .env with 404.
func HTTPMiddleware(opts ...Option) func(http.Handler) http.Handler {
	cfg := newConfig(opts)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			if !rec.is404 {
				return
			}
			if isEnvRequest(r.URL.Path) {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(generateDummyEnv()))
				return
			}
			if isArchiveRequest(r.URL.Path) {
				w.Header().Set("Content-Type", "application/octet-stream")
				w.Header().Set("Content-Disposition", archiveContentDisposition(r.URL.Path))
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(generateDummyArchive())
				return
			}
			if isDirTrapRequest(r.URL.Path) {
				sleep(r.Context(), cfg.delay)
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(generateDummyDirListing(r.URL.Path)))
				return
			}
			sleep(r.Context(), cfg.delay)
			w.WriteHeader(http.StatusNotFound)
			if rec.body.Len() > 0 {
				_, _ = w.Write(rec.body.Bytes())
			}
		})
	}
}
