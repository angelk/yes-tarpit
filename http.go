package tarpit

import (
	"bufio"
	"bytes"
	"net"
	"net/http"
)

type statusRecorder struct {
	http.ResponseWriter
	header      http.Header
	body        bytes.Buffer
	statusCode  int
	wroteHeader bool
	is404       bool
}

func copyHeaders(dst, src http.Header) {
	for k, vals := range src {
		dst[k] = append([]string(nil), vals...)
	}
}

func (r *statusRecorder) Header() http.Header {
	if r.wroteHeader && !r.is404 {
		return r.ResponseWriter.Header()
	}
	return r.header
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.wroteHeader {
		return
	}
	r.wroteHeader = true
	r.statusCode = code
	if code == http.StatusNotFound {
		r.is404 = true
		return
	}
	copyHeaders(r.ResponseWriter.Header(), r.header)
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	if r.is404 {
		return r.body.Write(b)
	}
	return r.ResponseWriter.Write(b)
}

func (r *statusRecorder) Flush() {
	if r.is404 {
		return
	}
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (r *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := r.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, http.ErrNotSupported
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// HTTPMiddleware returns a net/http middleware that intercepts 404 Not Found
// responses to delay automated scanners and serve configurable honeypot traps
// (.env credentials, trickle-streamed dummy archives, and fake directory listings).
func HTTPMiddleware(opts ...Option) func(http.Handler) http.Handler {
	cfg := newConfig(opts)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cfg.isIgnored(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			rec := &statusRecorder{
				ResponseWriter: w,
				header:         make(http.Header),
			}
			next.ServeHTTP(rec, r)

			if !rec.is404 {
				if !rec.wroteHeader && len(rec.header) > 0 {
					copyHeaders(w.Header(), rec.header)
				}
				return
			}

			cfg.handle404(w, r, func() {
				copyHeaders(w.Header(), rec.header)
				w.WriteHeader(http.StatusNotFound)
				if r.Method != http.MethodHead && rec.body.Len() > 0 {
					_, _ = w.Write(rec.body.Bytes())
				}
			})
		})
	}
}
