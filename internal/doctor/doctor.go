// Package doctor inspects the machine and an optional generated application.
// It reports facts; it never installs anything silently.
package doctor

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/JhonMA82/laravel-project-starter/internal/compose"
)

// Check is one observable diagnostic.
type Check struct {
	Name     string `json:"name"`
	Required bool   `json:"required"`
	Found    bool   `json:"found"`
	Version  string `json:"version,omitempty"`
	OK       bool   `json:"ok"`
	Detail   string `json:"detail,omitempty"`
	Fix      string `json:"fix,omitempty"`
}

// Report is the full doctor result.
type Report struct {
	OK       bool     `json:"ok"`
	Platform string   `json:"platform"`
	Tools    []Check  `json:"tools"`
	Target   *Target  `json:"target,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// Target inspects a generated application directory.
type Target struct {
	Path     string  `json:"path"`
	Backend  string  `json:"backend"`
	Profile  string  `json:"profile"`
	Template string  `json:"template"`
	Database string  `json:"database"`
	Env      bool    `json:"env"`
	NodeDeps bool    `json:"nodeDependencies"`
	Checks   []Check `json:"checks"`
}

// Options selects what to inspect.
type Options struct {
	Target     string
	Backend    string
	Deep       bool
	NeedDocker bool
}

// Inspect runs the checks. It never mutates the machine.
func Inspect(opts Options) Report {
	report := Report{Platform: runtime.GOOS + "/" + runtime.GOARCH}
	report.Tools = append(report.Tools, checkCommand("git", true, "git", "--version"))
	report.Tools = append(report.Tools, checkGo())
	report.Tools = append(report.Tools, checkRust())
	report.Tools = append(report.Tools, checkNode())
	report.Tools = append(report.Tools, checkCommand("npm", true, "npm", "--version"))
	report.Tools = append(report.Tools, checkCommand("laravel", false, "laravel", "--version"))
	report.Tools = append(report.Tools, checkCommand("docker", opts.NeedDocker, "docker", "--version"))
	report.Tools = append(report.Tools, checkCommand("psql", false, "psql", "--version"))
	report.Tools = append(report.Tools, checkCommand("sqlite3", false, "sqlite3", "--version"))

	if opts.Target != "" {
		target, err := inspectTarget(opts.Target, opts.Deep)
		if err != nil {
			report.Warnings = append(report.Warnings, err.Error())
		} else {
			report.Target = target
			report.Tools = append(report.Tools, target.Checks...)
		}
	}
	report.OK = true
	for _, check := range report.Tools {
		if check.Required && !check.OK {
			report.OK = false
		}
	}
	return report
}

func checkCommand(name string, required bool, command string, args ...string) Check {
	check := Check{Name: name, Required: required}
	path, err := exec.LookPath(command)
	if err != nil {
		check.Detail = "not found on PATH"
		check.Fix = fixFor(name)
		return check
	}
	check.Found = true
	out, err := run(path, args...)
	if err != nil {
		check.Detail = strings.TrimSpace(out)
		return check
	}
	check.Version = strings.TrimSpace(firstLine(out))
	check.OK = true
	return check
}

func checkGo() Check {
	check := Check{Name: "go", Required: true, Fix: "https://go.dev/dl/"}
	path, err := exec.LookPath("go")
	if err != nil {
		check.Detail = "not found on PATH"
		return check
	}
	out, err := run(path, "version")
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	check.Found = true
	check.Version = strings.TrimSpace(out)
	version := regexp.MustCompile(`go(\d+)\.(\d+)`).FindStringSubmatch(out)
	if len(version) == 3 {
		major, _ := strconv.Atoi(version[1])
		minor, _ := strconv.Atoi(version[2])
		check.OK = major > 1 || (major == 1 && minor >= 27)
		if !check.OK {
			check.Detail = "Laravel Go requires Go 1.27 or newer"
		}
	}
	return check
}

func checkRust() Check {
	check := Check{Name: "rust", Required: true, Fix: "https://rustup.rs"}
	path, err := exec.LookPath("rustc")
	if err != nil {
		check.Detail = "not found on PATH"
		return check
	}
	out, err := run(path, "--version")
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	check.Found = true
	check.Version = strings.TrimSpace(out)
	version := regexp.MustCompile(`rustc (\d+)\.(\d+)`).FindStringSubmatch(out)
	if len(version) == 3 {
		major, _ := strconv.Atoi(version[1])
		minor, _ := strconv.Atoi(version[2])
		check.OK = major > 1 || (major == 1 && minor >= 99)
		if !check.OK {
			check.Detail = "Laravel Rust requires Rust 1.99 or newer"
		}
	}
	for _, component := range []string{"rustfmt", "clippy"} {
		if _, err := exec.LookPath(component); err != nil {
			check.Detail = strings.TrimSpace(check.Detail + " missing " + component)
		}
	}
	return check
}

func checkNode() Check {
	check := Check{Name: "node", Required: true, Fix: "https://nodejs.org/en/download"}
	path, err := exec.LookPath("node")
	if err != nil {
		check.Detail = "not found on PATH"
		return check
	}
	out, err := run(path, "--version")
	if err != nil {
		check.Detail = err.Error()
		return check
	}
	check.Found = true
	check.Version = strings.TrimSpace(out)
	version := regexp.MustCompile(`v(\d+)\.(\d+)\.`).FindStringSubmatch(out)
	if len(version) == 3 {
		major, _ := strconv.Atoi(version[1])
		minor, _ := strconv.Atoi(version[2])
		check.OK = major >= 26 || (major == 24 && minor >= 11) || (major == 22 && minor >= 18)
		if !check.OK {
			check.Detail = "requires Node 22.18+, 24.11+ or 26+"
		}
	}
	return check
}

func inspectTarget(dir string, deep bool) (*Target, error) {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	manifestPath := filepath.Join(absolute, "starter.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("target has no starter.json: %w", err)
	}
	var manifest compose.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("target starter.json is invalid: %w", err)
	}
	target := &Target{
		Path: absolute, Backend: manifest.Backend, Profile: manifest.Profile,
		Template: manifest.Template, Database: manifest.Database,
	}
	target.Env = fileExists(filepath.Join(absolute, ".env"))
	target.NodeDeps = dirExists(filepath.Join(absolute, "node_modules"))
	target.Checks = append(target.Checks,
		boolCheck("target .env", true, target.Env, "copy .env.example and generate APP_KEY"),
		boolCheck("frontend dependencies", true, target.NodeDeps, "run npm ci"),
	)
	switch manifest.Backend {
	case "laravel-go":
		target.Checks = append(target.Checks, boolCheck("go.mod", true, fileExists(filepath.Join(absolute, "go.mod")), "regenerate the project"))
	case "laravel-rust":
		target.Checks = append(target.Checks, boolCheck("Cargo.toml", true, fileExists(filepath.Join(absolute, "Cargo.toml")), "regenerate the project"))
	}
	if deep && target.Env {
		if manifest.Database == "postgres" {
			out, err := run("pg_isready")
			target.Checks = append(target.Checks, Check{
				Name: "postgres", Required: true, Found: err == nil, OK: err == nil,
				Detail: strings.TrimSpace(out), Fix: "start PostgreSQL or use sqlite",
			})
		}
	}
	return target, nil
}

func boolCheck(name string, required, value bool, fix string) Check {
	return Check{Name: name, Required: required, Found: value, OK: value, Fix: fix}
}

func fileExists(name string) bool {
	info, err := os.Stat(name)
	return err == nil && !info.IsDir()
}

func dirExists(name string) bool {
	info, err := os.Stat(name)
	return err == nil && info.IsDir()
}

func run(name string, args ...string) (string, error) {
	command := exec.Command(name, args...)
	command.Env = os.Environ()
	done := make(chan struct{})
	var output []byte
	var err error
	go func() {
		output, err = command.CombinedOutput()
		close(done)
	}()
	select {
	case <-done:
		return string(output), err
	case <-time.After(10 * time.Second):
		_ = command.Process.Kill()
		return "timed out", fmt.Errorf("timed out")
	}
}

func firstLine(value string) string {
	if index := strings.IndexByte(value, '\n'); index >= 0 {
		return value[:index]
	}
	return value
}

func fixFor(name string) string {
	switch name {
	case "git":
		return "https://git-scm.com/downloads"
	case "node", "npm":
		return "https://nodejs.org/en/download"
	case "docker":
		return "https://docs.docker.com/engine/install/"
	case "psql":
		return "https://www.postgresql.org/download/"
	case "sqlite3":
		return "https://sqlite.org/download.html"
	case "laravel":
		return "curl -fsSL https://laravel.com/install.sh | sh"
	}
	return ""
}
