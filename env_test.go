package tarpit

import (
	"strings"
	"testing"
)

func TestEnvHelpers(t *testing.T) {
	for _, p := range []string{"/.env", "/sub/prod.env", "/.ENV", "/.env.local", "/.env.production", "/.env.bak"} {
		if !isEnvRequest(p) {
			t.Fatalf("expected %q to match .env request", p)
		}
	}
	for _, p := range []string{"/env", "/dotenv", "/api/environments", "/.env.zip", "/.env.tar.gz"} {
		if isEnvRequest(p) {
			t.Fatalf("expected %q not to match .env request", p)
		}
	}

	env := generateDummyEnv()
	if env != generateDummyEnv() {
		t.Fatal("expected generateDummyEnv to return consistent credentials")
	}
	for _, key := range []string{"API_KEY=", "AI_TOKEN=", "DB_HOST=", "DB_PORT=", "DB_NAME=", "DB_USER=", "DB_PASSWORD="} {
		if !strings.Contains(env, key) {
			t.Fatalf("expected dummy .env to contain %q, got:\n%s", key, env)
		}
	}
}
