package tarpit

import (
	"strings"
	"testing"
)

func TestDirTrapHelpers(t *testing.T) {
	for _, p := range []string{"/admin", "/wp-admin/install.php", "/backups/", "/code/repo", "/panel", "/.git/HEAD", "/secrets/key"} {
		if !isDirTrapRequest(p) {
			t.Fatalf("expected %q to match dir trap", p)
		}
	}
	for _, p := range []string{"/about", "/api/promo-codes/SUMMER25", "/api/barcodes/123", "/users/unicode", "/admin-guide"} {
		if isDirTrapRequest(p) {
			t.Fatalf("expected %q not to match dir trap segment", p)
		}
	}

	// Without trailing slash: hrefs should include base directory prefix so relative navigation descends
	noSlashHTML := generateDummyDirListing("/backups")
	if !strings.Contains(noSlashHTML, "Index of /backups") || !strings.Contains(noSlashHTML, `href="backups/db_dumps/"`) || !strings.Contains(noSlashHTML, `href="./"`) {
		t.Fatalf("unexpected root dir listing without trailing slash:\n%s", noSlashHTML)
	}

	// With trailing slash: hrefs should be relative to current slash-terminated path
	slashHTML := generateDummyDirListing("/backups/")
	if !strings.Contains(slashHTML, `href="db_dumps/"`) || !strings.Contains(slashHTML, `href="../"`) {
		t.Fatalf("unexpected root dir listing with trailing slash:\n%s", slashHTML)
	}

	subHTML := generateDummyDirListing("/backups/db_dumps/")
	if !strings.Contains(subHTML, "Index of /backups/db_dumps") || strings.Contains(subHTML, "db_dumps/</a>") {
		t.Fatalf("unexpected sub-path dir listing html:\n%s", subHTML)
	}

	// XSS payload must be HTML-escaped
	xssHTML := generateDummyDirListing(`/admin/<script>alert("xss")</script>`)
	if strings.Contains(xssHTML, "<script>") {
		t.Fatalf("expected HTML escaping in directory listing, got:\n%s", xssHTML)
	}
	if !strings.Contains(xssHTML, "&lt;script&gt;alert(&#34;xss&#34;)&lt;/script&gt;") {
		t.Fatalf("expected escaped script tag in directory listing, got:\n%s", xssHTML)
	}
}
