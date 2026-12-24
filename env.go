package tarpit

import (
	"fmt"
	"path"
	"strings"
	"sync"
)

func isEnvRequest(urlPath string) bool {
	if isArchiveRequest(urlPath) {
		return false
	}
	base := strings.ToLower(path.Base(urlPath))
	if base == "" || base == "." || base == "/" {
		return false
	}
	return strings.HasSuffix(base, ".env") || strings.HasPrefix(base, ".env.")
}

func buildDummyEnv() string {
	return fmt.Sprintf(
		"API_KEY=sk_live_%s\nAI_TOKEN=ai_tok_%s\nDB_HOST=localhost\nDB_PORT=5432\nDB_NAME=app_prod\nDB_USER=app_user\nDB_PASSWORD=%s\n",
		randomHex(16),
		randomHex(16),
		randomHex(12),
	)
}

var (
	defaultEnvOnce sync.Once
	defaultEnvData string
)

func generateDummyEnv() string {
	defaultEnvOnce.Do(func() {
		defaultEnvData = buildDummyEnv()
	})
	return defaultEnvData
}
