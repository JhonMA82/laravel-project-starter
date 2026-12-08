package cli

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := NewRoot()
	root.SetArgs(args)
	old := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	runErr := root.Execute()
	_ = writer.Close()
	os.Stdout = old
	data, readErr := io.ReadAll(reader)
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(data), runErr
}

func decode(t *testing.T, output string) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal([]byte(output), &value); err != nil {
		t.Fatalf("invalid JSON %q: %v", output, err)
	}
	return value
}

func TestVersionsJSON(t *testing.T) {
	output, err := run(t, "versions", "--json")
	if err != nil {
		t.Fatalf("versions: %v", err)
	}
	value := decode(t, output)
	if value["status"] != "ok" {
		t.Fatalf("status = %v", value["status"])
	}
	result := value["result"].(map[string]any)
	frameworks := result["frameworks"].([]any)
	if len(frameworks) != 2 {
		t.Fatalf("frameworks = %d", len(frameworks))
	}
}

func TestTemplatesListJSON(t *testing.T) {
	output, err := run(t, "templates", "list", "--json")
	if err != nil {
		t.Fatalf("templates: %v", err)
	}
	value := decode(t, output)
	templates := value["result"].([]any)
	if len(templates) != 2 {
		t.Fatalf("templates = %d", len(templates))
	}
}

func TestNewDryRunJSON(t *testing.T) {
	output, err := run(t, "new", "Demo", "--backend", "go", "--template", "clean", "--profile", "clean", "--database", "sqlite", "--dry-run", "--json")
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	value := decode(t, output)
	plan := value["result"].(map[string]any)
	if plan["target"] != "demo" {
		t.Fatalf("target = %v", plan["target"])
	}
	files := plan["files"].([]any)
	if len(files) == 0 {
		t.Fatal("empty file plan")
	}
}

func TestNewRefusesUnsupportedCombination(t *testing.T) {
	_, err := run(t, "new", "Demo", "--backend", "go", "--template", "clean", "--profile", "admin", "--database", "sqlite", "--yes", "--json")
	if err == nil {
		t.Fatal("expected the in-progress combination to fail")
	}
}

func TestNewRequiresAName(t *testing.T) {
	_, err := run(t, "new", "--backend", "go", "--json")
	if err == nil {
		t.Fatal("expected a missing name to fail")
	}
}

func TestDevRequiresFrontendDependencies(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_ENV=local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "starter.json"), []byte(`{"backend":"laravel-rust","template":"studio-admin"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"scripts":{"dev":"x"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := run(t, "dev", "--target", dir, "--no-browser")
	if err == nil || !strings.Contains(err.Error(), "frontend dependencies are missing") {
		t.Fatalf("dev error = %v, want actionable frontend dependency error", err)
	}
}

func TestProfilesListJSON(t *testing.T) {
	output, err := run(t, "profiles", "list", "--json")
	if err != nil {
		t.Fatalf("profiles: %v", err)
	}
	value := decode(t, output)
	result := value["result"].([]any)
	if len(result) != 4 {
		t.Fatalf("profiles = %d", len(result))
	}
}

func TestCapabilitiesAddDryRunJSON(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := run(t, "new", "Demo", "--backend", "go", "--template", "studio-admin", "--profile", "admin", "--database", "sqlite", "--target", dir, "--yes", "--compose-only", "--json"); err != nil {
		t.Fatalf("new: %v", err)
	}
	output, err := run(t, "capabilities", "add", "tenancy", "--target", dir, "--dry-run", "--json")
	if err != nil {
		t.Fatalf("capabilities add: %v", err)
	}
	value := decode(t, output)
	plan := value["result"].(map[string]any)
	if plan["targetProfile"] != "saas" {
		t.Fatalf("targetProfile = %v", plan["targetProfile"])
	}
	changes := plan["changes"].([]any)
	if len(changes) == 0 {
		t.Fatal("expected changes in the dry-run plan")
	}
	data, err := os.ReadFile(filepath.Join(dir, "starter.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"profile": "saas"`) {
		t.Fatal("dry-run changed starter.json")
	}
}

func TestCapabilitiesAddAppliesWithYes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := run(t, "new", "Demo", "--backend", "go", "--template", "studio-admin", "--profile", "admin", "--database", "sqlite", "--target", dir, "--yes", "--compose-only", "--json"); err != nil {
		t.Fatalf("new: %v", err)
	}
	output, err := run(t, "capabilities", "add", "tenancy", "--target", dir, "--yes", "--json")
	if err != nil {
		t.Fatalf("capabilities add: %v", err)
	}
	value := decode(t, output)
	result := value["result"].(map[string]any)
	if result["applied"] != true {
		t.Fatalf("applied = %v", result["applied"])
	}
	data, err := os.ReadFile(filepath.Join(dir, "starter.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"profile": "saas"`) {
		t.Fatalf("starter.json was not upgraded: %s", data)
	}
}

func TestNonInteractiveGeneration(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := run(t, "new", "Demo", "--backend", "go", "--template", "clean", "--profile", "clean", "--database", "sqlite", "--target", dir, "--non-interactive", "--compose-only", "--json"); err != nil {
		t.Fatalf("new --non-interactive: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "starter.json")); err != nil {
		t.Fatalf("starter.json: %v", err)
	}
}

func TestNewRunsInstallByDefault(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	output, err := run(t, "new", "Demo", "--backend", "go", "--template", "clean", "--profile", "clean",
		"--database", "sqlite", "--target", dir, "--yes", "--json",
		"--skip-install", "--skip-migrate", "--skip-build", "--skip-verify")
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	value := decode(t, output)
	result := value["result"].(map[string]any)
	installation, ok := result["install"].(map[string]any)
	if !ok || installation["ok"] != true {
		t.Fatalf("install result = %#v", result)
	}
}

func TestSetupJSONEmitsOneFinalEnvelope(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := run(t, "new", "Demo", "--backend", "go", "--template", "clean", "--profile", "clean",
		"--database", "sqlite", "--target", dir, "--yes", "--compose-only", "--json"); err != nil {
		t.Fatalf("new: %v", err)
	}
	output, err := run(t, "setup", "--target", dir, "--json",
		"--skip-install", "--skip-migrate", "--skip-build", "--skip-verify", "--no-start")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	value := decode(t, output)
	if value["command"] != "lps setup" || value["status"] != "ok" {
		t.Fatalf("envelope = %#v", value)
	}
	if strings.Count(output, "\"status\"") != 1 {
		t.Fatalf("more than one envelope: %s", output)
	}
}

func TestDoctorRequiresOnlySelectedBackend(t *testing.T) {
	output, err := run(t, "doctor", "--backend", "go", "--json")
	if err != nil {
		t.Fatalf("doctor: %v", err)
	}
	value := decode(t, output)
	report := value["result"].(map[string]any)["report"].(map[string]any)
	tools := report["tools"].([]any)
	required := map[string]bool{}
	for _, entry := range tools {
		tool := entry.(map[string]any)
		if tool["required"] == true {
			required[tool["name"].(string)] = true
		}
	}
	if required["rustc"] || required["cargo"] {
		t.Fatalf("Go doctor required Rust: %#v", required)
	}
	if !required["go"] {
		t.Fatalf("Go doctor did not require Go: %#v", required)
	}
}

func TestDevReportsEarlyExit(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_ENV=local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "starter.json"), []byte(`{"backend":"laravel-go","template":"clean"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", ".bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", ".bin", "concurrently"), []byte(""), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"scripts":{"dev":"node -e \"process.exit(3)\""}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := run(t, "dev", "--target", dir, "--no-browser", "--timeout", "5s")
	if err == nil || !strings.Contains(err.Error(), "development server") {
		t.Fatalf("dev error = %v", err)
	}
}

func TestUpdateCheckJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_ = json.NewEncoder(writer).Encode(map[string]any{
			"tag_name": "v0.2.0",
			"assets": []map[string]string{
				{"name": "lps_0.2.0_" + runtimeGOOS() + "_" + runtimeGOARCH() + ".tar.gz", "browser_download_url": "http://" + request.Host + "/a"},
				{"name": "checksums.txt", "browser_download_url": "http://" + request.Host + "/checksums"},
				{"name": "checksums.txt.sig", "browser_download_url": "http://" + request.Host + "/signature"},
			},
		})
	}))
	defer server.Close()
	output, err := run(t, "update", "--check", "--json", "--api-base", server.URL)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	value := decode(t, output)
	check := value["result"].(map[string]any)["check"].(map[string]any)
	if check["status"] != "update-available" || check["latest"] != "0.2.0" {
		t.Fatalf("check = %#v", check)
	}
}

func TestSetupJSONFailureEmitsOneEnvelope(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := run(t, "new", "Demo", "--backend", "go", "--template", "studio-admin", "--profile", "admin",
		"--database", "sqlite", "--target", dir, "--yes", "--compose-only", "--json"); err != nil {
		t.Fatalf("new: %v", err)
	}
	output := runExecute(t, "setup", "--target", dir, "--json", "--skip-install", "--skip-build", "--skip-verify", "--no-start")
	value := decode(t, output)
	if value["status"] != "error" {
		t.Fatalf("envelope = %#v", value)
	}
	if strings.Count(output, "\"status\"") != 1 {
		t.Fatalf("more than one envelope: %s", output)
	}
}

func runExecute(t *testing.T, args ...string) string {
	t.Helper()
	old := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	code := ExecuteArgs(args)
	_ = writer.Close()
	os.Stdout = old
	data, readErr := io.ReadAll(reader)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if code == 0 {
		t.Fatalf("expected a non-zero exit code: %s", data)
	}
	return string(data)
}

func TestDevTimeoutStopsTheProcess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("process-group assertions are Unix-only")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_ENV=local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "starter.json"), []byte(`{"backend":"laravel-go","template":"clean"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", ".bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", ".bin", "concurrently"), []byte(""), 0o755); err != nil {
		t.Fatal(err)
	}
	script := `node -e "require('fs').writeFileSync('dev.pid', String(process.pid)); setTimeout(() => {}, 60000)"`
	packageJSON := `{"scripts":{"dev":` + strconv.Quote(script) + `}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(packageJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := run(t, "dev", "--target", dir, "--no-browser", "--timeout", "5s")
	if err == nil || !strings.Contains(err.Error(), "health check") {
		t.Fatalf("dev error = %v", err)
	}
	var data []byte
	for range 20 {
		if data, err = os.ReadFile(filepath.Join(dir, "dev.pid")); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	pid, parseErr := strconv.Atoi(strings.TrimSpace(string(data)))
	if parseErr != nil {
		t.Fatalf("dev.pid = %q: %v", data, parseErr)
	}
	process, findErr := os.FindProcess(pid)
	if findErr == nil {
		if signalErr := process.Signal(syscall.Signal(0)); signalErr == nil {
			t.Fatalf("development process %d survived the timeout", pid)
		}
	}
}

func TestDevOpensBrowserOnlyAfterReadiness(t *testing.T) {
	if runtimeGOOS() == "windows" {
		t.Skip("the fake launcher uses a Unix executable")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_ENV=local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "starter.json"), []byte(`{"backend":"laravel-go","template":"clean"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", ".bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", ".bin", "concurrently"), []byte(""), 0o755); err != nil {
		t.Fatal(err)
	}
	script := `node -e "require('http').createServer((q,s)=>{s.end('ok')}).listen(process.env.SERVER_PORT, '127.0.0.1')"`
	packageJSON := `{"scripts":{"dev":` + strconv.Quote(script) + `}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(packageJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	opened := make(chan string, 4)
	previous := openApplication
	openApplication = func(url string) error {
		opened <- url
		return nil
	}
	t.Cleanup(func() { openApplication = previous })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runDev(ctx, dir, 0, false, 15*time.Second) }()
	select {
	case url := <-opened:
		if !strings.HasPrefix(url, "http://127.0.0.1:") {
			t.Fatalf("browser URL = %q", url)
		}
	case err := <-done:
		t.Fatalf("dev exited before opening the browser: %v", err)
	case <-time.After(20 * time.Second):
		t.Fatal("the browser was not opened after readiness")
	}
	cancel()
	select {
	case url := <-opened:
		t.Fatalf("the browser was opened more than once: %q", url)
	case err := <-done:
		if err != nil {
			t.Fatalf("dev shutdown: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("dev did not stop after cancellation")
	}
}

func TestDevStopsWhenTheControlFileAppears(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_ENV=local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "starter.json"), []byte(`{"backend":"laravel-go","template":"clean"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", ".bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", ".bin", "concurrently"), []byte(""), 0o755); err != nil {
		t.Fatal(err)
	}
	script := `node -e "require('http').createServer((q,s)=>{s.end('ok')}).listen(process.env.SERVER_PORT, '127.0.0.1')"`
	packageJSON := `{"scripts":{"dev":` + strconv.Quote(script) + `}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(packageJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runDev(ctx, dir, port, true, 20*time.Second) }()

	deadline := time.Now().Add(20 * time.Second)
	for {
		response, err := http.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/up")
		if err == nil {
			response.Body.Close()
			if response.StatusCode == 200 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("the development server did not become ready")
		}
		time.Sleep(100 * time.Millisecond)
	}
	// `/up` answers inside the readiness loop; give runDev the moment it needs
	// to leave that loop and enter the steady-state shutdown watcher.
	time.Sleep(750 * time.Millisecond)
	if err := os.MkdirAll(filepath.Join(dir, ".lps"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".lps", "dev.stop"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("dev shutdown: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("dev did not stop when the control file appeared")
	}
}
