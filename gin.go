package tarpit

import (
	"bufio"
	"bytes"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

const ginActiveKey = "_yes_tarpit_active"

type ginStatusRecorder struct {
	gin.ResponseWriter
	header      http.Header
	body        bytes.Buffer
	statusCode  int
	wroteHeader bool
	wroteBody   bool
	committed   bool
	is404       bool
}

func (r *ginStatusRecorder) commit() {
	if r.committed {
		return
	}
	r.committed = true
	copyHeaders(r.ResponseWriter.Header(), r.header)
	r.ResponseWriter.WriteHeader(r.statusCode)
}

func (r *ginStatusRecorder) Header() http.Header {
	if r.committed {
		return r.ResponseWriter.Header()
	}
	return r.header
}

func (r *ginStatusRecorder) WriteHeader(code int) {
	if r.committed {
		r.ResponseWriter.WriteHeader(code)
		return
	}
	if code > 0 {
		r.statusCode = code
		r.is404 = code == http.StatusNotFound
	}
}

func (r *ginStatusRecorder) WriteHeaderNow() {
	if r.is404 {
		r.wroteHeader = true
		return
	}
	r.commit()
	r.ResponseWriter.WriteHeaderNow()
}

func (r *ginStatusRecorder) Write(b []byte) (int, error) {
	if r.is404 {
		r.wroteHeader = true
		r.wroteBody = true
		return r.body.Write(b)
	}
	r.commit()
	return r.ResponseWriter.Write(b)
}

func (r *ginStatusRecorder) WriteString(s string) (int, error) {
	if r.is404 {
		r.wroteHeader = true
		r.wroteBody = true
		return r.body.WriteString(s)
	}
	r.commit()
	return r.ResponseWriter.WriteString(s)
}

func (r *ginStatusRecorder) Status() int {
	if r.committed {
		return r.ResponseWriter.Status()
	}
	return r.statusCode
}

func (r *ginStatusRecorder) Size() int {
	if r.committed {
		return r.ResponseWriter.Size()
	}
	if r.wroteBody {
		return r.body.Len()
	}
	if r.wroteHeader {
		return 0
	}
	return -1
}

func (r *ginStatusRecorder) Written() bool {
	if r.committed {
		return r.ResponseWriter.Written()
	}
	return r.wroteHeader || r.wroteBody
}

func (r *ginStatusRecorder) Flush() {
	if r.is404 {
		return
	}
	r.commit()
	r.ResponseWriter.Flush()
}

func (r *ginStatusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return r.ResponseWriter.Hijack()
}

func (r *ginStatusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// GinMiddleware returns a Gin middleware (registered via r.Use) that intercepts
// 404 Not Found responses—including unmatched routes, r.StaticFS misses, and
// handler 404s—to delay automated scanners and serve configurable honeypot traps
// (.env credentials, trickle-streamed dummy archives, and fake directory listings).
func GinMiddleware(opts ...Option) gin.HandlerFunc {
	cfg := newConfig(opts)
	return func(c *gin.Context) {
		if _, active := c.Get(ginActiveKey); active {
			c.Next()
			return
		}
		c.Set(ginActiveKey, true)

		if cfg.isIgnored(c.Request.URL.Path) {
			c.Next()
			return
		}

		orig := c.Writer
		initialStatus := orig.Status()
		rec := &ginStatusRecorder{
			ResponseWriter: orig,
			header:         make(http.Header),
			statusCode:     initialStatus,
			is404:          initialStatus == http.StatusNotFound,
		}
		c.Writer = rec
		c.Next()
		c.Writer = orig

		if rec.Status() != http.StatusNotFound {
			if !rec.committed {
				copyHeaders(orig.Header(), rec.header)
				orig.WriteHeader(rec.statusCode)
			}
			return
		}

		cfg.handle404(orig, c.Request, func() {
			copyHeaders(orig.Header(), rec.header)
			orig.WriteHeader(http.StatusNotFound)
			if rec.wroteBody {
				if c.Request.Method == http.MethodHead {
					orig.WriteHeaderNow()
				} else {
					_, _ = orig.Write(rec.body.Bytes())
				}
			} else if rec.wroteHeader {
				orig.WriteHeaderNow()
			}
		})
	}
}
