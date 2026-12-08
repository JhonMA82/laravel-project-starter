// Package legacy fails the build when operational Python, PHP/Composer or the
// former Rust starter identity reappears in the shipped product.
package legacy

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Finding is one forbidden file or token.
type Finding struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
	Line   int    `json:"line,omitempty"`
}

// Report is the gate result.
type Report struct {
	OK               bool      `json:"ok"`
	TrackedPython    []string  `json:"trackedPython,omitempty"`
	Findings         []Finding `json:"findings"`
	Allowed          []Finding `json:"allowed,omitempty"`
	ScannedFiles     int       `json:"scannedFiles"`
	ScannedTemplates int       `json:"scannedTemplates"`
}

// Allow is one reviewed exception with a reason.
type Allow struct {
	Prefix string
	Token  string
	Reason string
}

// allowlist is deliberately small. A broad directory exclusion would hide the
// regression this gate exists to catch.
var allowlist = []Allow{
	{Prefix: "AGENTS.md", Token: "Python", Reason: "states that Python is not required"},
	{Prefix: "README.md", Token: "Python", Reason: "states that Python is not required"},
	{Prefix: "02-DOCS/wiki/sdd/constitution.md", Token: "python", Reason: "constitution forbids Python in the runtime path"},
	{Prefix: "templates/_go/studio/AGENTS.md", Token: "Python", Reason: "states that Python is not required"},
	{Prefix: "docs/research/upstream-audit.md", Token: "python", Reason: "documents the removed Python implementation"},
	{Prefix: "docs/research/upstream-audit.md", Token: "Python", Reason: "documents the removed Python implementation"},
	{Prefix: "docs/research/gap-analysis.md", Token: "Python", Reason: "records the audit finding that was fixed"},
	{Prefix: "docs/research/gap-analysis.md", Token: "python", Reason: "records the audit finding that was fixed"},
	{Prefix: "docs/verification/README.md", Token: "Python", Reason: "describes the no-Python verification"},
	{Prefix: "docs/verification/README.md", Token: "python", Reason: "describes the no-Python verification"},
	{Prefix: "internal/cli/legacy.go", Token: "python", Reason: "gate implementation names the forbidden token"},
	{Prefix: "internal/cli/upstream.go", Token: "python", Reason: "command description states the subsystem is Python-free"},
	{Prefix: "internal/upstream/config.go", Token: "python", Reason: "package comment states what the port replaces"},
	{Prefix: "templates/_go/studio/tools/e2e-server.mjs", Token: "python", Reason: "comment states the runner uses no Python"},
	{Prefix: "templates/rust/studio/tools/e2e-server.mjs", Token: "python", Reason: "comment states the runner uses no Python"},
	{Prefix: "templates/rust/studio/src/starter/generators.rs", Token: "python", Reason: "comment states the native generator replaces Python"},
	{Prefix: "templates/rust/studio/docs/resource-generator/README.md", Token: "python", Reason: "states that the generators need no Python"},
	{Prefix: "profiles/examples/resources/js/lib/highlighter.tsx", Token: "python", Reason: "syntax highlighting example, never executed"},
	{Prefix: "docs/resource-generator/README.md", Token: "python", Reason: "states that the native generator needs no Python"},
}

// historicalPrefixes are archived audit records. They are evidence, never
// executable tooling, and the gate reports them as allowed instead of silent.
var historicalPrefixes = []string{
	"docs/verification/archive/",
	"docs/verification/final-report-2026-12-04.md",
	"docs/verification/final-report-2026-12-05.md",
	"docs/verification/final-report-2026-12-07.md",
	"02-DOCS/wiki/sdd/specs/",
	"02-DOCS/wiki/sdd/plans/",
	"02-DOCS/wiki/sdd/progress/",
	"02-DOCS/wiki/sdd/verifications/",
	"02-DOCS/wiki/sdd/reviews/",
	"02-DOCS/wiki/sdd/analysis/",
	"02-DOCS/wiki/ftd/",
	"docs/research/existing-starter-audit.md",
	"CHANGELOG.md",
}

var tokens = []string{
	"python", "setup-python", "starter.py", "e2e_server.py", "e2e-server.py",
	"verify_generated.py", "rust-admin-starter", "rust-admin-e2e", "Rust Admin Starter",
	"starter:starter",
}

var bannedNames = map[string]string{
	".php": "PHP source", ".phtml": "PHP template", "composer.json": "Composer manifest",
	"composer.lock": "Composer lock", "artisan": "Artisan entry point",
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "target": true, ".starter-cache": true,
	"test-results": true, "playwright-report": true, ".worktrees": true,
	"dist": true, "vendor": true, ".vite": true,
	// The agent harness and workspace tooling are not shipped by lps or by a
	// generated application.
	".rsc": true, "01-TOOLS": true,
}

// Check audits root. It reads files and git metadata; it writes nothing.
func Check(root string) (Report, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return Report{}, err
	}
	report := Report{Findings: []Finding{}, Allowed: []Finding{}, TrackedPython: []string{}}
	trackedPython, err := gitList(absolute, "*.py", "*.pyw", "*.pyc", "pyproject.toml", "requirements*.txt")
	if err != nil {
		return report, err
	}
	for _, path := range trackedPython {
		report.TrackedPython = append(report.TrackedPython, path)
		report.Findings = append(report.Findings, Finding{Path: path, Kind: "tracked-python", Detail: "operational Python is forbidden"})
	}

	err = filepath.WalkDir(absolute, func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(absolute, name)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if entry.IsDir() {
			if skipDirs[entry.Name()] {
				return filepath.SkipDir
			}
			if relative == "internal/legacy" || relative == "cmd/legacy-check" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(relative, ".git/") {
			return nil
		}
		if reason, banned := bannedNames[strings.ToLower(entry.Name())]; banned {
			report.Findings = append(report.Findings, Finding{Path: relative, Kind: "php", Detail: reason})
		}
		if isPythonFile(entry.Name()) {
			report.Findings = append(report.Findings, Finding{Path: relative, Kind: "operational-python", Detail: "Python tooling is forbidden on disk"})
		}
		if strings.HasPrefix(relative, "templates/") {
			report.ScannedTemplates++
		}
		report.ScannedFiles++
		return scanFile(absolute, relative, &report)
	})
	if err != nil {
		return report, err
	}
	report.OK = len(report.Findings) == 0 && len(report.TrackedPython) == 0
	sort.Slice(report.Findings, func(i, j int) bool {
		if report.Findings[i].Path == report.Findings[j].Path {
			return report.Findings[i].Line < report.Findings[j].Line
		}
		return report.Findings[i].Path < report.Findings[j].Path
	})
	return report, nil
}

func scanFile(root, relative string, report *Report) error {
	path := filepath.Join(root, filepath.FromSlash(relative))
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if info.Size() > 8<<20 {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return nil
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 2<<20)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.ToLower(scanner.Text())
		for _, token := range tokens {
			if !strings.Contains(text, strings.ToLower(token)) {
				continue
			}
			finding := Finding{Path: relative, Kind: "legacy-token", Detail: token, Line: line}
			if allowed(relative, token) {
				report.Allowed = append(report.Allowed, finding)
			} else {
				report.Findings = append(report.Findings, finding)
			}
		}
	}
	return scanner.Err()
}

func isPythonFile(name string) bool {
	lower := strings.ToLower(name)
	if lower == "pyproject.toml" || strings.HasSuffix(lower, ".py") || strings.HasSuffix(lower, ".pyw") || strings.HasSuffix(lower, ".pyc") {
		return true
	}
	return strings.HasPrefix(lower, "requirements") && strings.HasSuffix(lower, ".txt")
}

func allowed(path, token string) bool {
	for _, prefix := range historicalPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	for _, entry := range allowlist {
		if strings.HasPrefix(path, entry.Prefix) && strings.EqualFold(token, entry.Token) {
			return true
		}
	}
	return false
}

func gitList(root string, patterns ...string) ([]string, error) {
	args := append([]string{"-C", root, "ls-files", "--"}, patterns...)
	command := exec.Command("git", args...)
	output, err := command.Output()
	if err != nil {
		// Not a git checkout: fall back to an empty tracked list; the walk still
		// catches files on disk.
		return nil, nil
	}
	lines := []string{}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

// Human renders a short terminal report.
func Human(report Report) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "scanned %d files (%d template files)\n", report.ScannedFiles, report.ScannedTemplates)
	for _, finding := range report.Allowed {
		fmt.Fprintf(&builder, "allow %s:%d %s\n", finding.Path, finding.Line, finding.Detail)
	}
	for _, finding := range report.Findings {
		if finding.Line > 0 {
			fmt.Fprintf(&builder, "FAIL %s:%d %s (%s)\n", finding.Path, finding.Line, finding.Detail, finding.Kind)
		} else {
			fmt.Fprintf(&builder, "FAIL %s %s (%s)\n", finding.Path, finding.Detail, finding.Kind)
		}
	}
	if report.OK {
		builder.WriteString("OK: no operational Python, PHP/Composer or legacy starter identity\n")
	}
	return builder.String()
}
