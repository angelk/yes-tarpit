package tarpit

import (
	"strings"
	"testing"
)

func TestDefaultDelay(t *testing.T) {
	cfg := newConfig(nil)
	if cfg.delay != DefaultDelay {
		t.Fatalf("expected default delay %v, got %v", DefaultDelay, cfg.delay)
	}
	cfgZero := newConfig([]Option{WithDelay(0)})
	if cfgZero.delay != DefaultDelay {
		t.Fatalf("expected default delay %v for 0, got %v", DefaultDelay, cfgZero.delay)
	}
}

func TestEnvHelpers(t *testing.T) {
	if !isEnvRequest("/.env") || !isEnvRequest("/sub/prod.env") {
		t.Fatal("expected .env paths to match")
	}
	if isEnvRequest("/.env.bak") || isEnvRequest("/env") {
		t.Fatal("expected non-.env paths not to match")
	}

	env := generateDummyEnv()
	if env != generateDummyEnv() {
		t.Fatal("expected generateDummyEnv to return the same credentials on every call")
	}
	for _, key := range []string{"API_KEY=", "AI_TOKEN=", "DB_HOST=", "DB_PORT=", "DB_NAME=", "DB_USER=", "DB_PASSWORD="} {
		if !strings.Contains(env, key) {
			t.Fatalf("expected dummy .env to contain %q, got:\n%s", key, env)
		}
	}
}
