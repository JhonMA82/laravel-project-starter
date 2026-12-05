// Package doctor inspects the machine and an optional generated application.
// It derives requirements from the selected backend instead of demanding both
// toolchains, and --fix installs only what was authorized.
package doctor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/JhonMA82/laravel-project-starter/internal/compose"
	"github.com/JhonMA82/laravel-project-starter/internal/envmgr"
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
	OK       bool        `json:"ok"`
	Platform string      `json:"platform"`
	Backend  string      `json:"backend,omitempty"`
	Tools    []Check     `json:"tools"`
	Target   *Target     `json:"target,omitempty"`
	Warnings []string    `json:"warnings,omitempty"`
	Plan     envmgr.Plan `json:"plan"`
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
	Database   string
	Deep       bool
	NeedDocker bool
}

// Inspect runs the checks. It never mutates the machine.
func Inspect(opts Options) Report {
	report := Report{Platform: runtime.GOOS + "/" + runtime.GOARCH, Tools: []Check{}}
	backend, database, docker := opts.Backend, opts.Database, opts.NeedDocker
	var target *Target
	if opts.Target != "" {
		inspected, manifest, err := inspectTarget(opts.Target, opts.Deep)
		if err != nil {
			report.Warnings = append(report.Warnings, err.Error())
		} else {
			target = inspected
			report.Target = inspected
			backend, database = manifest.Backend, manifest.Database
		}
	}
	switch backend {
	case "go":
		backend = "laravel-go"
	case "rust":
		backend = "laravel-rust"
	}
	report.Backend = backend
	plan := envmgr.PlanFor(backend, database, docker, true)
	report.Plan = plan
	for _, check := range envmgr.Inspect(plan).Checks {
		report.Tools = append(report.Tools, Check{
			Name: check.Tool, Required: check.Required, Found: check.Found, Version: check.Version,
			OK: check.OK, Detail: check.Detail, Fix: check.Fix,
		})
	}
	// Optional tools are reported but never fail the run.
	for _, tool := range []string{"git", "laravel", "psql", "sqlite3"} {
		report.Tools = append(report.Tools, optionalCommand(tool))
	}
	if target != nil {
		report.Tools = append(report.Tools, target.Checks...)
	}
	report.OK = true
	for _, check := range report.Tools {
		if check.Required && !check.OK {
			report.OK = false
		}
	}
	return report
}

func optionalCommand(name string) Check {
	check := Check{Name: name, Required: false}
	if _, err := exec.LookPath(name); err != nil {
		check.Detail = "not found on PATH (optional)"
		return check
	}
	check.Found = true
	check.OK = true
	return check
}

func inspectTarget(dir string, deep bool) (*Target, compose.Manifest, error) {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return nil, compose.Manifest{}, err
	}
	manifestPath := filepath.Join(absolute, "starter.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, compose.Manifest{}, fmt.Errorf("target has no starter.json: %w", err)
	}
	var manifest compose.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, manifest, fmt.Errorf("target starter.json is invalid: %w", err)
	}
	target := &Target{
		Path: absolute, Backend: manifest.Backend, Profile: manifest.Profile,
		Template: manifest.Template, Database: manifest.Database,
	}
	target.Env = fileExists(filepath.Join(absolute, ".env"))
	target.NodeDeps = dirExists(filepath.Join(absolute, "node_modules"))
	target.Checks = append(target.Checks,
		boolCheck("target .env", true, target.Env, "run lps setup --target ."),
		boolCheck("frontend dependencies", true, target.NodeDeps, "run lps setup --target ."),
	)
	switch manifest.Backend {
	case "laravel-go":
		target.Checks = append(target.Checks, boolCheck("go.mod", true, fileExists(filepath.Join(absolute, "go.mod")), "regenerate the project"))
	case "laravel-rust":
		target.Checks = append(target.Checks, boolCheck("Cargo.toml", true, fileExists(filepath.Join(absolute, "Cargo.toml")), "regenerate the project"))
	}
	if deep && target.Env && manifest.Database != "sqlite" {
		target.Checks = append(target.Checks, databaseCheck(manifest.Database))
	}
	return target, manifest, nil
}

func databaseCheck(database string) Check {
	check := Check{Name: "database", Required: true, Fix: "start the service or use SQLite"}
	if database == "postgres" {
		path, err := exec.LookPath("pg_isready")
		if err != nil {
			check.Detail = "pg_isready is not installed; cannot verify readiness"
			check.Fix = "install the PostgreSQL client or run lps setup to provision the service"
			return check
		}
		output, err := exec.Command(path).CombinedOutput()
		check.Found = err == nil
		check.OK = err == nil
		check.Detail = strings.TrimSpace(string(output))
		return check
	}
	check.Found = true
	check.OK = true
	check.Detail = "connectivity is verified by lps setup"
	return check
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

// Fix installs the missing requirements after consent. A dry run reports the
// actions without touching the machine.
func Fix(plan envmgr.Plan, options envmgr.FixOptions) ([]envmgr.Action, envmgr.Report, error) {
	return envmgr.Fix(context.Background(), plan, options)
}
