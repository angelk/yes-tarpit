package tarpit

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"fmt"
	"path"
	"strings"
	"time"
)

// DefaultDelay is the default duration to sleep before returning 404.
const DefaultDelay = 5 * time.Second

type config struct {
	delay time.Duration
}

// Option configures the tarpit middleware.
type Option func(*config)

// WithDelay sets the sleep duration before returning 404.
// Non-positive durations are ignored, keeping the default delay.
func WithDelay(d time.Duration) Option {
	return func(c *config) {
		if d > 0 {
			c.delay = d
		}
	}
}

func newConfig(opts []Option) config {
	cfg := config{delay: DefaultDelay}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

func sleep(ctx context.Context, d time.Duration) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}

func isEnvRequest(path string) bool {
	return strings.HasSuffix(path, ".env")
}

var dummyEnv = fmt.Sprintf(
	"API_KEY=sk_live_%s\nAI_TOKEN=ai_tok_%s\nDB_HOST=localhost\nDB_PORT=5432\nDB_NAME=app_prod\nDB_USER=app_user\nDB_PASSWORD=%s\n",
	randomHex(16),
	randomHex(16),
	randomHex(12),
)

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func generateDummyEnv() string {
	return dummyEnv
}

var archiveExtensions = []string{
	".tar.gz",
	".tar.bz2",
	".tar.xz",
	".tgz",
	".tbz2",
	".txz",
	".tar",
	".zip",
	".rar",
	".7z",
	".gz",
	".bz2",
	".xz",
}

func isArchiveRequest(path string) bool {
	lower := strings.ToLower(path)
	for _, ext := range archiveExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

//go:embed dummy_archive.gz
var dummyArchiveData []byte

// generateDummyArchive returns a hardcoded ~1MB gzip-compressed payload that decompresses to 1GB of zeros.
func generateDummyArchive() []byte {
	return dummyArchiveData
}

func archiveContentDisposition(urlPath string) string {
	name := path.Base(urlPath)
	if name == "" || name == "." || name == "/" {
		name = "archive.gz"
	}
	name = strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(name)
	return fmt.Sprintf(`attachment; filename="%s"`, name)
}
