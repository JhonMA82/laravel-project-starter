package cli

import (
	"encoding/json"
	"io"
	"os"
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
	_, err := run(t, "new", "Demo", "--backend", "go", "--template", "studio-admin", "--profile", "enterprise", "--database", "sqlite", "--yes", "--json")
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
