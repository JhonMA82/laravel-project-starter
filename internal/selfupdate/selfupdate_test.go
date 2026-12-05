package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func archive(t *testing.T, name, content string) []byte {
	t.Helper()
	var raw bytes.Buffer
	gzipWriter := gzip.NewWriter(&raw)
	tarWriter := tar.NewWriter(gzipWriter)
	if err := tarWriter.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tarWriter.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return raw.Bytes()
}

func TestCheckAndApplyVerifiedRelease(t *testing.T) {
	if os.Getenv("LPS_MANAGED") != "" {
		t.Skip("managed environment")
	}
	binary := archive(t, "lps", "#!/bin/sh\necho updated\n")
	sum := sha256.Sum256(binary)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/releases/latest":
			_ = json.NewEncoder(writer).Encode(Release{
				Tag: "v0.2.0",
				Assets: []Asset{
					{Name: "lps_0.2.0_linux_amd64.tar.gz", URL: "http://" + request.Host + "/archive"},
					{Name: "checksums.txt", URL: "http://" + request.Host + "/checksums"},
				},
			})
		case "/archive":
			_, _ = writer.Write(binary)
		case "/checksums":
			_, _ = writer.Write([]byte(hex.EncodeToString(sum[:]) + "  lps_0.2.0_linux_amd64.tar.gz\n"))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	client := Client{APIBase: server.URL}
	info, err := Check(context.Background(), client, "0.1.0", "linux", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if info.Status != "update-available" || info.Asset != "lps_0.2.0_linux_amd64.tar.gz" {
		t.Fatalf("info = %#v", info)
	}
	executable := filepath.Join(t.TempDir(), "lps")
	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Apply(context.Background(), client, info, executable, false); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "updated") {
		t.Fatalf("executable = %q", content)
	}
}

func TestApplyRejectsBadChecksum(t *testing.T) {
	binary := archive(t, "lps", "new")
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/releases/latest":
			_ = json.NewEncoder(writer).Encode(Release{Tag: "v0.2.0", Assets: []Asset{
				{Name: "lps_0.2.0_linux_amd64.tar.gz", URL: "http://" + request.Host + "/archive"},
				{Name: "checksums.txt", URL: "http://" + request.Host + "/checksums"},
			}})
		case "/archive":
			_, _ = writer.Write(binary)
		case "/checksums":
			_, _ = writer.Write([]byte(strings.Repeat("0", 64) + "  lps_0.2.0_linux_amd64.tar.gz\n"))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	client := Client{APIBase: server.URL}
	info, _ := Check(context.Background(), client, "0.1.0", "linux", "amd64")
	executable := filepath.Join(t.TempDir(), "lps")
	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Apply(context.Background(), client, info, executable, false); err == nil {
		t.Fatal("expected checksum failure")
	}
	content, _ := os.ReadFile(executable)
	if string(content) != "old" {
		t.Fatal("failed update modified the executable")
	}
}

func TestDryRunWritesNothing(t *testing.T) {
	binary := archive(t, "lps", "new")
	sum := sha256.Sum256(binary)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/releases/latest":
			_ = json.NewEncoder(writer).Encode(Release{Tag: "v0.2.0", Assets: []Asset{
				{Name: "lps_0.2.0_linux_amd64.tar.gz", URL: "http://" + request.Host + "/archive"},
				{Name: "checksums.txt", URL: "http://" + request.Host + "/checksums"},
			}})
		case "/archive":
			_, _ = writer.Write(binary)
		case "/checksums":
			_, _ = writer.Write([]byte(hex.EncodeToString(sum[:]) + "  lps_0.2.0_linux_amd64.tar.gz\n"))
		}
	}))
	defer server.Close()
	client := Client{APIBase: server.URL}
	info, _ := Check(context.Background(), client, "0.1.0", "linux", "amd64")
	executable := filepath.Join(t.TempDir(), "lps")
	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Apply(context.Background(), client, info, executable, true); err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(executable)
	if string(content) != "old" {
		t.Fatal("dry run modified the executable")
	}
}
