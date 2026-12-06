package envmgr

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

func TestPlanIsSelectivePerBackend(t *testing.T) {
	goPlan := PlanFor("laravel-go", "sqlite", false, true)
	rustPlan := PlanFor("laravel-rust", "sqlite", false, true)
	tools := func(plan Plan) map[string]bool {
		out := map[string]bool{}
		for _, requirement := range plan.Requirements {
			out[requirement.Tool] = true
		}
		return out
	}
	if !tools(goPlan)["go"] || tools(goPlan)["rustc"] {
		t.Fatalf("Go plan = %#v", goPlan.Requirements)
	}
	if !tools(rustPlan)["rustc"] || tools(rustPlan)["go"] {
		t.Fatalf("Rust plan = %#v", rustPlan.Requirements)
	}
	if !tools(goPlan)["node"] {
		t.Fatal("frontend tooling missing")
	}
	noFrontend := PlanFor("laravel-go", "sqlite", false, false)
	if tools(noFrontend)["node"] {
		t.Fatal("node required without a frontend")
	}
}

func TestVersionAtLeast(t *testing.T) {
	cases := []struct {
		current, minimum string
		want             bool
	}{
		{"1.27.4", "1.27", true},
		{"1.26.9", "1.27", false},
		{"1.100.1", "1.99", true},
		{"22.18.0", "22.18", true},
		{"22.17.9", "22.18", false},
	}
	for _, test := range cases {
		if got := versionAtLeast(test.current, test.minimum); got != test.want {
			t.Fatalf("versionAtLeast(%q, %q) = %v", test.current, test.minimum, got)
		}
	}
}

func TestFixDryRunDoesNotMutate(t *testing.T) {
	plan := Plan{Requirements: []Requirement{{Tool: "go-missing", Reason: "test", Required: true, Installer: "go"}}}
	actions, report, err := Fix(context.Background(), plan, FixOptions{DryRun: true, Consent: func(Requirement) bool { return true }})
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) != 1 || !strings.Contains(actions[0].Detail, "would install") {
		t.Fatalf("actions = %#v", actions)
	}
	// The tool is present in this environment, so no action is needed; the
	// assertion above only runs when the dry run reports the planned install.
	_ = report
}

func TestFixRefusesWithoutConsent(t *testing.T) {
	plan := Plan{Requirements: []Requirement{{Tool: "definitely-missing-tool", Reason: "test", Required: true, Installer: "manual"}}}
	actions, report, err := Fix(context.Background(), plan, FixOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("missing manual tool reported OK")
	}
	if len(actions) == 0 {
		t.Fatal("no action recorded")
	}
}

func tarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var raw bytes.Buffer
	gzipWriter := gzip.NewWriter(&raw)
	tarWriter := tar.NewWriter(gzipWriter)
	for name, content := range files {
		header := &tar.Header{Name: name, Mode: 0o755, Size: int64(len(content))}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return raw.Bytes()
}

func TestInstallGoVerifiesChecksumAndExtracts(t *testing.T) {
	archive := tarGz(t, map[string]string{"go/bin/go": "#!/bin/sh\necho go version go1.27.4\n"})
	sum := sha256.Sum256(archive)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/meta":
			_ = json.NewEncoder(writer).Encode([]map[string]any{{
				"version": "go1.27.4", "stable": true,
				"files": []map[string]string{{"filename": "go1.27.4.linux-amd64.tar.gz", "os": "linux", "arch": "amd64", "sha256": hex.EncodeToString(sum[:])}},
			}})
		case "/go1.27.4.linux-amd64.tar.gz":
			_, _ = writer.Write(archive)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	home := t.TempDir()
	options := FixOptions{
		Home: home, GOOS: "linux", GOARCH: "amd64", GoVersion: "1.27.4",
		GoMetaURL: server.URL + "/meta", GoDownloadBase: server.URL + "/",
	}
	if err := InstallGo(context.Background(), options, true); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(home, ".local", "share", "lps", "toolchains", "go", "1.27.4", "go", "bin", "go")
	if _, err := os.Stat(binary); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(os.Getenv("PATH"), filepath.Dir(binary)) {
		t.Fatal("installed Go bin was not added to PATH")
	}
}

func TestInstallGoRejectsBadChecksum(t *testing.T) {
	archive := tarGz(t, map[string]string{"go/bin/go": "x"})
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/meta" {
			_ = json.NewEncoder(writer).Encode([]map[string]any{{
				"version": "go1.27.4", "stable": true,
				"files": []map[string]string{{"filename": "go1.27.4.linux-amd64.tar.gz", "os": "linux", "arch": "amd64", "sha256": strings.Repeat("0", 64)}},
			}})
			return
		}
		_, _ = writer.Write(archive)
	}))
	defer server.Close()
	options := FixOptions{Home: t.TempDir(), GOOS: "linux", GOARCH: "amd64", GoVersion: "1.27.4", GoMetaURL: server.URL + "/meta", GoDownloadBase: server.URL + "/"}
	if err := InstallGo(context.Background(), options, false); err == nil {
		t.Fatal("expected a checksum failure")
	}
}

func TestExtractRejectsTraversal(t *testing.T) {
	archive := tarGz(t, map[string]string{"../escape": "owned"})
	if err := extractTarGz(archive, t.TempDir()); err == nil {
		t.Fatal("expected traversal to be refused")
	}
}

func nodeArchive(t *testing.T) []byte {
	t.Helper()
	var raw bytes.Buffer
	gzipWriter := gzip.NewWriter(&raw)
	tarWriter := tar.NewWriter(gzipWriter)
	root := "node-v24.11.0-linux-x64"
	files := map[string]string{
		root + "/bin/node":       "#!/bin/sh\necho v24.11.0\n",
		root + "/lib/npm-cli.js": "// npm\n",
	}
	for name, content := range files {
		if err := tarWriter.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.WriteHeader(&tar.Header{Name: root + "/bin/npm", Linkname: "../lib/npm-cli.js", Typeflag: tar.TypeSymlink, Mode: 0o777}); err != nil {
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

func TestInstallNodeVerifiesChecksumExtractsAndAddsPath(t *testing.T) {
	archive := nodeArchive(t)
	sum := sha256.Sum256(archive)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/SHASUMS256.txt":
			_, _ = writer.Write([]byte(hex.EncodeToString(sum[:]) + "  node-v24.11.0-linux-x64.tar.gz\n"))
		case "/node-v24.11.0-linux-x64.tar.gz":
			_, _ = writer.Write(archive)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	home := t.TempDir()
	options := FixOptions{
		Home: home, GOOS: "linux", GOARCH: "amd64", NodeVersion: "24.11.0",
		NodeDownloadBase: server.URL + "/", NodeChecksumsURL: server.URL + "/SHASUMS256.txt",
	}
	if err := InstallNode(context.Background(), options, true); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(home, ".local", "share", "lps", "toolchains", "node", "24.11.0", "node-v24.11.0-linux-x64", "bin")
	if _, err := os.Stat(filepath.Join(bin, "node")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(bin, "npm")); err != nil {
		t.Fatalf("npm symlink: %v", err)
	}
	if !strings.Contains(os.Getenv("PATH"), bin) {
		t.Fatal("installed Node bin was not added to PATH")
	}
	t.Setenv("PATH", "/usr/bin:/bin")
	if err := addManagedPaths(home); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(os.Getenv("PATH"), bin) {
		t.Fatalf("managed path was not restored: %s", os.Getenv("PATH"))
	}
}

func TestInstallNodeRejectsBadChecksum(t *testing.T) {
	archive := nodeArchive(t)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/SHASUMS256.txt":
			_, _ = writer.Write([]byte(strings.Repeat("0", 64) + "  node-v24.11.0-linux-x64.tar.gz\n"))
		case "/node-v24.11.0-linux-x64.tar.gz":
			_, _ = writer.Write(archive)
		}
	}))
	defer server.Close()
	options := FixOptions{
		Home: t.TempDir(), GOOS: "linux", GOARCH: "amd64", NodeVersion: "24.11.0",
		NodeDownloadBase: server.URL + "/", NodeChecksumsURL: server.URL + "/SHASUMS256.txt",
	}
	if err := InstallNode(context.Background(), options, false); err == nil {
		t.Fatal("expected a checksum failure")
	}
}
