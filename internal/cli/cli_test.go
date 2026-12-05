package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if _, err := run(t, "new", "Demo", "--backend", "go", "--template", "studio-admin", "--profile", "admin", "--database", "sqlite", "--target", dir, "--yes", "--json"); err != nil {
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
	if _, err := run(t, "new", "Demo", "--backend", "go", "--template", "studio-admin", "--profile", "admin", "--database", "sqlite", "--target", dir, "--yes", "--json"); err != nil {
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
	if _, err := run(t, "new", "Demo", "--backend", "go", "--template", "clean", "--profile", "clean", "--database", "sqlite", "--target", dir, "--non-interactive", "--json"); err != nil {
		t.Fatalf("new --non-interactive: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "starter.json")); err != nil {
		t.Fatalf("starter.json: %v", err)
	}
}
