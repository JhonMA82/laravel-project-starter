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

	"github.com/JhonMA82/laravel-project-starter/internal/releasesign"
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

func manifestFor(binary []byte) []byte {
	sum := sha256.Sum256(binary)
	return []byte(hex.EncodeToString(sum[:]) + "  lps_0.2.0_linux_amd64.tar.gz\n")
}

func signer(t *testing.T) (func([]byte) string, string) {
	t.Helper()
	private, public, err := releasesign.Generate()
	if err != nil {
		t.Fatal(err)
	}
	key, err := releasesign.DecodePrivate(private)
	if err != nil {
		t.Fatal(err)
	}
	return func(data []byte) string { return releasesign.Sign(key, data) }, public
}

func releaseServer(t *testing.T, public string, checksums []byte, signature string, binary []byte) (*httptest.Server, Client) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/releases/latest":
			_ = json.NewEncoder(writer).Encode(Release{Tag: "v0.2.0", Assets: []Asset{
				{Name: "lps_0.2.0_linux_amd64.tar.gz", URL: "http://" + request.Host + "/archive"},
				{Name: "checksums.txt", URL: "http://" + request.Host + "/checksums"},
				{Name: "checksums.txt.sig", URL: "http://" + request.Host + "/signature"},
			}})
		case "/archive":
			_, _ = writer.Write(binary)
		case "/checksums":
			_, _ = writer.Write(checksums)
		case "/signature":
			_, _ = writer.Write([]byte(signature))
		default:
			http.NotFound(writer, request)
		}
	}))
	client := Client{APIBase: server.URL, TrustedKeys: []string{public}}
	return server, client
}

func TestCheckAndApplyVerifiedRelease(t *testing.T) {
	if os.Getenv("LPS_MANAGED") != "" {
		t.Skip("managed environment")
	}
	binary := archive(t, "lps", "#!/bin/sh\necho updated\n")
	sign, public := signer(t)
	checksums := manifestFor(binary)
	server, client := releaseServer(t, public, checksums, sign(checksums), binary)
	defer server.Close()

	info, err := Check(context.Background(), client, "0.1.0", "linux", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if info.Status != "update-available" || info.Asset != "lps_0.2.0_linux_amd64.tar.gz" {
		t.Fatalf("info = %#v", info)
	}
	if info.AssetURL == "" || info.ChecksumsURL == "" || info.SignatureURL == "" {
		t.Fatalf("check did not pin the release: %#v", info)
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
	sign, public := signer(t)
	checksums := []byte(strings.Repeat("0", 64) + "  lps_0.2.0_linux_amd64.tar.gz\n")
	server, client := releaseServer(t, public, checksums, sign(checksums), binary)
	defer server.Close()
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

func TestApplyRejectsTamperedChecksums(t *testing.T) {
	binary := archive(t, "lps", "new")
	sign, public := signer(t)
	checksums := manifestFor(binary)
	signature := sign(checksums)
	checksums = append(checksums, []byte("0"+"  lps_0.2.0_linux_amd64.tar.gz\n")...)
	server, client := releaseServer(t, public, checksums, signature, binary)
	defer server.Close()
	info, _ := Check(context.Background(), client, "0.1.0", "linux", "amd64")
	executable := filepath.Join(t.TempDir(), "lps")
	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Apply(context.Background(), client, info, executable, false); err == nil {
		t.Fatal("expected signature failure")
	}
}

func TestApplyRejectsUntrustedSignature(t *testing.T) {
	binary := archive(t, "lps", "new")
	sign, public := signer(t)
	checksums := manifestFor(binary)
	_, other := signer(t)
	server, client := releaseServer(t, public, checksums, sign(checksums), binary)
	defer server.Close()
	client.TrustedKeys = []string{other}
	info, _ := Check(context.Background(), client, "0.1.0", "linux", "amd64")
	executable := filepath.Join(t.TempDir(), "lps")
	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Apply(context.Background(), client, info, executable, false); err == nil {
		t.Fatal("expected an untrusted signer to be rejected")
	}
}

func TestApplyRequiresTrustAnchor(t *testing.T) {
	binary := archive(t, "lps", "new")
	sign, public := signer(t)
	checksums := manifestFor(binary)
	server, client := releaseServer(t, public, checksums, sign(checksums), binary)
	defer server.Close()
	client.TrustedKeys = nil
	info, _ := Check(context.Background(), client, "0.1.0", "linux", "amd64")
	executable := filepath.Join(t.TempDir(), "lps")
	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Apply(context.Background(), client, info, executable, false); err == nil {
		t.Fatal("expected a missing trust anchor to be rejected")
	}
}

func TestCheckRejectsUnsignedRelease(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_ = json.NewEncoder(writer).Encode(Release{Tag: "v0.2.0", Assets: []Asset{
			{Name: "lps_0.2.0_linux_amd64.tar.gz", URL: "http://" + request.Host + "/archive"},
			{Name: "checksums.txt", URL: "http://" + request.Host + "/checksums"},
		}})
	}))
	defer server.Close()
	info, err := Check(context.Background(), Client{APIBase: server.URL}, "0.1.0", "linux", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if info.Status == "update-available" {
		t.Fatalf("unsigned release offered an update: %#v", info)
	}
	if info.Error == "" {
		t.Fatal("expected a reason for refusing the unsigned release")
	}
}

func TestCheckRefusesDowngrade(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_ = json.NewEncoder(writer).Encode(Release{Tag: "v0.2.0", Assets: []Asset{}})
	}))
	defer server.Close()
	info, err := Check(context.Background(), Client{APIBase: server.URL}, "0.3.0", "linux", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if info.Status != "current" {
		t.Fatalf("downgrade status = %q", info.Status)
	}
}

func TestCompareSemver(t *testing.T) {
	for _, test := range []struct {
		left, right string
		want        int
	}{
		{"0.1.0", "0.2.0", -1},
		{"v0.2.0", "0.2.0", 0},
		{"0.2.0", "0.2.0-rc.1", 1},
		{"0.2.0-rc.1", "0.2.0-rc.2", -1},
		{"0.2.0-rc.10", "0.2.0-rc.2", 1},
		{"1.0.0", "0.9.9", 1},
		{"0.2.0+build.1", "0.2.0", 0},
	} {
		got, ok := compareSemver(test.left, test.right)
		if !ok || got != test.want {
			t.Fatalf("compareSemver(%q, %q) = %d/%v, want %d/true", test.left, test.right, got, ok, test.want)
		}
	}
	for _, value := range []string{"", "1.2", "1.2.3.4", "1.2.x", "01.2.3", "1.2.3-"} {
		if _, ok := compareSemver(value, "1.2.3"); ok {
			t.Fatalf("compareSemver accepted %q", value)
		}
	}
}

func TestDryRunWritesNothing(t *testing.T) {
	binary := archive(t, "lps", "new")
	sign, public := signer(t)
	checksums := manifestFor(binary)
	server, client := releaseServer(t, public, checksums, sign(checksums), binary)
	defer server.Close()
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

func TestWriteFailureKeepsExecutable(t *testing.T) {
	err := replaceExecutable(filepath.Join(t.TempDir(), "missing", "lps"), []byte("new"))
	if err == nil {
		t.Fatal("expected a write failure")
	}
}
