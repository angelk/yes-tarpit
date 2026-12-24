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
		if isEnvRequest(c.Request.URL.Path) {
			c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(generateDummyEnv()))
			return
		}
		if isArchiveRequest(c.Request.URL.Path) {
			c.Header("Content-Disposition", archiveContentDisposition(c.Request.URL.Path))
			c.Data(http.StatusOK, "application/octet-stream", generateDummyArchive())
			return
		}
		if isDirTrapRequest(c.Request.URL.Path) {
			sleep(c.Request.Context(), cfg.delay)
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(generateDummyDirListing(c.Request.URL.Path)))
			return
		}
		sleep(c.Request.Context(), cfg.delay)
		if !c.Writer.Written() {
			c.Status(http.StatusNotFound)
		}
	}
}
