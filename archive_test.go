package tarpit

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"testing"
)

func TestArchiveHelpers(t *testing.T) {
	for _, p := range []string{"/backup.tar.gz", "/db.rar", "/site.zip", "/dump.7Z", "/logs.tar"} {
		if !isArchiveRequest(p) {
			t.Fatalf("expected %q to match archive extensions", p)
		}
	}
	for _, p := range []string{"/index.html", "/api/users", "/.env", "/.env.local"} {
		if isArchiveRequest(p) {
			t.Fatalf("expected %q not to match archive extensions", p)
		}
	}

	// Verify .gz payload decompresses cleanly
	gzBytes := dummyArchiveForPath("/dump.gz")
	if len(gzBytes) == 0 || len(gzBytes) > 128*1024 {
		t.Fatalf("expected compact .gz payload (<128KB), got %d bytes", len(gzBytes))
	}
	gr, err := gzip.NewReader(bytes.NewReader(gzBytes))
	if err != nil {
		t.Fatalf("invalid gzip payload: %v", err)
	}
	n, err := io.Copy(io.Discard, gr)
	if err != nil || n != dummyArchiveUncompressedSize {
		t.Fatalf("expected %d uncompressed bytes from .gz, got %d (err=%v)", dummyArchiveUncompressedSize, n, err)
	}
	_ = gr.Close()

	// Verify .tar.gz payload contains valid tar entry
	tgzBytes := dummyArchiveForPath("/backup.tar.gz")
	tgr, err := gzip.NewReader(bytes.NewReader(tgzBytes))
	if err != nil {
		t.Fatalf("invalid tar.gz gzip header: %v", err)
	}
	tr := tar.NewReader(tgr)
	hdr, err := tr.Next()
	if err != nil || hdr.Name != "dump.sql" || hdr.Size != dummyArchiveUncompressedSize {
		t.Fatalf("unexpected tar.gz entry: hdr=%+v err=%v", hdr, err)
	}
	_ = tgr.Close()

	// Verify .zip payload has valid ZIP magic bytes and central directory
	zipBytes := dummyArchiveForPath("/site.zip")
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil || len(zr.File) != 1 || zr.File[0].Name != "dump.sql" {
		t.Fatalf("unexpected zip payload: files=%v err=%v", zr, err)
	}
	if zr.File[0].UncompressedSize64 != dummyArchiveUncompressedSize {
		t.Fatalf("expected zip entry uncompressed size %d, got %d", dummyArchiveUncompressedSize, zr.File[0].UncompressedSize64)
	}

	// Verify .tar payload has valid tar header
	tarBytes := dummyArchiveForPath("/logs.tar")
	tarReader := tar.NewReader(bytes.NewReader(tarBytes))
	tarHdr, err := tarReader.Next()
	if err != nil || tarHdr.Name != "dump.sql" || tarHdr.Size != dummyTarUncompressedSize {
		t.Fatalf("unexpected .tar entry: hdr=%+v err=%v", tarHdr, err)
	}
}
