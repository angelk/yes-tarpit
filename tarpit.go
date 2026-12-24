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

func randomName(minLen, maxLen int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	lenByte := make([]byte, 1)
	_, _ = rand.Read(lenByte)
	length := minLen + int(lenByte[0])%(maxLen-minLen+1)

	b := make([]byte, length)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}
	return string(b)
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

var dirTrapKeywords = []string{
	"code",
	"backups",
	"backup",
	"admin",
	"panel",
	"wp-admin",
	"phpmyadmin",
	"cpanel",
	"config",
	"private",
	"secret",
	".git",
	".svn",
}

func isDirTrapRequest(urlPath string) bool {
	lower := strings.ToLower(urlPath)
	for _, kw := range dirTrapKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func generateDummyDirListing(urlPath string) string {
	cleanPath := path.Clean("/" + urlPath)
	trimmed := strings.Trim(cleanPath, "/")
	isRoot := trimmed == "" || !strings.Contains(trimmed, "/")
	modTime := time.Now().Add(-48 * time.Hour).Format("2006-01-02")

	var entries string
	if isRoot {
		entries = fmt.Sprintf(`   <tr><td><a href="backups/">backups/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><td><a href="config/">config/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><td><a href="db_dumps/">db_dumps/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><td><a href="secrets/">secrets/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>`,
			modTime, modTime, modTime, modTime,
		)
	} else {
		f1 := randomName(4, 12)
		f2 := randomName(4, 12)
		entries = fmt.Sprintf(
			`   <tr><td><a href="%s/">%s/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><td><a href="%s/">%s/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>`,
			f1, f1, modTime, f2, f2, modTime,
		)
	}

	return fmt.Sprintf(`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of %s</title>
 </head>
 <body>
<h1>Index of %s</h1>
  <table>
   <tr><th>Name</th><th>Last modified</th><th>Size</th><th>Description</th></tr>
   <tr><th colspan="4"><hr></th></tr>
   <tr><td><a href="../">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
%s
   <tr><th colspan="4"><hr></th></tr>
  </table>
</body></html>
`, cleanPath, cleanPath, entries)
}
