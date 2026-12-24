package tarpit

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GinMiddleware returns a Gin middleware that sleeps for the configured
// duration (default 5s) whenever the request results in 404 Not Found.
// If the 404 request path ends in .env, it returns a dummy .env with 404.
func GinMiddleware(opts ...Option) gin.HandlerFunc {
	cfg := newConfig(opts)
	return func(c *gin.Context) {
		c.Next()
		if c.Writer.Status() != http.StatusNotFound {
			return
		}
		sleep(c.Request.Context(), cfg.delay)
		if isEnvRequest(c.Request.URL.Path) {
			c.Data(http.StatusNotFound, "text/plain; charset=utf-8", []byte(generateDummyEnv()))
			return
		}
		if isArchiveRequest(c.Request.URL.Path) {
			c.Header("Content-Disposition", archiveContentDisposition(c.Request.URL.Path))
			c.Data(http.StatusNotFound, "application/octet-stream", generateDummyArchive())
			return
		}
		if !c.Writer.Written() {
			c.Status(http.StatusNotFound)
		}
	}
}
