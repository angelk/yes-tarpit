package tarpit

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"fmt"
	"io"
	"path"
	"strings"
	"sync"
	"time"
)

const (
	dummyArchiveUncompressedSize = 8 << 20  // 8 MiB of zeros (~24 KiB compressed)
	dummyTarUncompressedSize     = 16 << 10 // 16 KiB of zeros (~17.5 KiB uncompressed tar)
)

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

func isArchiveRequest(urlPath string) bool {
	lower := strings.ToLower(urlPath)
	for _, ext := range archiveExtensions {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

var (
	gzOnce  sync.Once
	gzData  []byte
	tgzOnce sync.Once
	tgzData []byte
	zipOnce sync.Once
	zipData []byte
	tarOnce sync.Once
	tarData []byte
)

func dummyGzipPayload() []byte {
	gzOnce.Do(func() {
		var buf bytes.Buffer
		gw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
		_, _ = io.CopyN(gw, zeroReader{}, dummyArchiveUncompressedSize)
		_ = gw.Close()
		gzData = buf.Bytes()
	})
	return gzData
}

func dummyTarGzPayload() []byte {
	tgzOnce.Do(func() {
		var buf bytes.Buffer
		gw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
		tw := tar.NewWriter(gw)
		_ = tw.WriteHeader(&tar.Header{
			Name:    "dump.sql",
			Mode:    0600,
			Size:    dummyArchiveUncompressedSize,
			ModTime: time.Unix(1700000000, 0),
		})
		_, _ = io.CopyN(tw, zeroReader{}, dummyArchiveUncompressedSize)
		_ = tw.Close()
		_ = gw.Close()
		tgzData = buf.Bytes()
	})
	return tgzData
}

func dummyZipPayload() []byte {
	zipOnce.Do(func() {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		zw.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
			return flate.NewWriter(out, flate.BestSpeed)
		})
		fw, _ := zw.CreateHeader(&zip.FileHeader{
			Name:     "dump.sql",
			Method:   zip.Deflate,
			Modified: time.Unix(1700000000, 0),
		})
		_, _ = io.CopyN(fw, zeroReader{}, dummyArchiveUncompressedSize)
		_ = zw.Close()
		zipData = buf.Bytes()
	})
	return zipData
}

func dummyTarPayload() []byte {
	tarOnce.Do(func() {
		var buf bytes.Buffer
		tw := tar.NewWriter(&buf)
		_ = tw.WriteHeader(&tar.Header{
			Name:    "dump.sql",
			Mode:    0600,
			Size:    dummyTarUncompressedSize,
			ModTime: time.Unix(1700000000, 0),
		})
		_, _ = io.CopyN(tw, zeroReader{}, dummyTarUncompressedSize)
		_ = tw.Close()
		tarData = buf.Bytes()
	})
	return tarData
}

// generateDummyArchive returns the default gzipped zero payload generated in memory.
func generateDummyArchive() []byte {
	return dummyGzipPayload()
}

// dummyArchiveForPath returns an in-memory archive matching the requested file format
// where supported by the Go standard library (.tar.gz/.tgz, .zip, .tar, .gz).
func dummyArchiveForPath(urlPath string) []byte {
	lower := strings.ToLower(urlPath)
	switch {
	case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
		return dummyTarGzPayload()
	case strings.HasSuffix(lower, ".zip"):
		return dummyZipPayload()
	case strings.HasSuffix(lower, ".tar"):
		return dummyTarPayload()
	default:
		return dummyGzipPayload()
	}
}

func archiveContentDisposition(urlPath string) string {
	name := path.Base(urlPath)
	if name == "" || name == "." || name == "/" {
		name = "archive.gz"
	}
	name = strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(name)
	return fmt.Sprintf(`attachment; filename="%s"`, name)
}
