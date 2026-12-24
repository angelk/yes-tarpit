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

func TestArchiveHelpers(t *testing.T) {
	for _, p := range []string{"/backup.tar.gz", "/db.rar", "/site.zip", "/dump.7Z", "/logs.tar"} {
		if !isArchiveRequest(p) {
			t.Fatalf("expected %q to match archive extensions", p)
		}
	}
	for _, p := range []string{"/index.html", "/api/users", "/.env"} {
		if isArchiveRequest(p) {
			t.Fatalf("expected %q not to match archive extensions", p)
		}
	}

	data := generateDummyArchive()
	if len(data) < 500*1024 || len(data) > 2*1024*1024 {
		t.Fatalf("expected compressed archive around 1MB, got %d bytes", len(data))
	}
}

func TestDirTrapHelpers(t *testing.T) {
	for _, p := range []string{"/admin", "/wp-admin/install.php", "/backups/", "/code/repo", "/panel"} {
		if !isDirTrapRequest(p) {
			t.Fatalf("expected %q to match dir trap", p)
		}
	}
	if isDirTrapRequest("/about") {
		t.Fatal("expected /about not to match dir trap")
	}
	html := generateDummyDirListing("/backups")
	if !strings.Contains(html, "Index of /backups") || !strings.Contains(html, "db_dumps/") {
		t.Fatalf("unexpected root dir listing html:\n%s", html)
	}
	subHTML := generateDummyDirListing("/backups/db_dumps/")
	if !strings.Contains(subHTML, "Index of /backups/db_dumps") || strings.Contains(subHTML, "db_dumps/") {
		t.Fatalf("unexpected sub-path dir listing html:\n%s", subHTML)
	}
}
