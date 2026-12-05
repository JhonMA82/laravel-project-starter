package legacy

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGateFailsOnPythonFileAndTokens(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "tools/e2e_server.py", "print('x')\n")
	writeFile(t, root, "docs/guide.md", "run python starter.py\n")
	writeFile(t, root, "templates/app/README.md", "Rust Admin Starter\n")
	report, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if report.OK {
		t.Fatal("gate passed with a Python file and legacy tokens")
	}
	kinds := map[string]bool{}
	for _, finding := range report.Findings {
		kinds[finding.Kind] = true
	}
	if !kinds["operational-python"] || !kinds["legacy-token"] {
		t.Fatalf("findings = %#v", report.Findings)
	}
}

func TestGateAllowsArchivedEvidenceButNotActiveDocs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "docs/verification/archive/old.md", "python starter.py\n")
	writeFile(t, root, "02-DOCS/wiki/sdd/specs/old.md", "python starter.py\n")
	writeFile(t, root, "docs/active.md", "python starter.py\n")
	report, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) != 2 {
		t.Fatalf("findings = %#v", report.Findings)
	}
	for _, finding := range report.Findings {
		if finding.Path != "docs/active.md" {
			t.Fatalf("active findings = %#v", report.Findings)
		}
	}
	if len(report.Allowed) == 0 {
		t.Fatal("archived references were not reported as allowed")
	}
}
