// Package install coordinates the stages between a composed project and a
// runnable application. It is shared by `lps new`, `lps setup` and the root
// command so the logic exists once.
package install

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/JhonMA82/laravel-project-starter/internal/compose"
	"github.com/JhonMA82/laravel-project-starter/internal/envmgr"
	"github.com/JhonMA82/laravel-project-starter/internal/services"
)

// Runner executes one command. Tests inject a fake.
type Runner interface {
	Run(ctx context.Context, dir, name string, args []string, env []string) (string, error)
}

// ExecRunner runs real processes.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, dir, name string, args []string, env []string) (string, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Dir = dir
	command.Env = append(os.Environ(), env...)
	output, err := command.CombinedOutput()
	return string(output), err
}

// AdminOptions carries the first administrator without ever logging it.
type AdminOptions struct {
	Name           string
	Email          string
	Password       string
	NonInteractive bool
	Prompt         func() (name, email, password string, err error)
}

// Options selects which stages to run.
type Options struct {
	Dir            string
	Manifest       compose.Manifest
	Runner         Runner
	Services       services.Runner
	Docker         bool
	Install        bool
	Migrate        bool
	Build          bool
	Verify         bool
	Force          bool
	Admin          AdminOptions
	Progress       func(stage, detail string)
	StatePath      string
	CommandTimeout time.Duration
	Yes            bool
	Consent        func(envmgr.Requirement) bool
	Preflight      func(context.Context, Options) error
}

// StageResult is the observable outcome of one stage.
type StageResult struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
	Output string `json:"-"`
}

// Result is the single result of an install run.
type Result struct {
	Target string        `json:"target"`
	Stages []StageResult `json:"stages"`
	OK     bool          `json:"ok"`
	State  string        `json:"state"`
}

type state struct {
	Schema    int               `json:"schema"`
	Backend   string            `json:"backend"`
	Template  string            `json:"template"`
	Database  string            `json:"database"`
	Completed map[string]string `json:"completed"`
	Failed    string            `json:"failed,omitempty"`
	UpdatedAt string            `json:"updatedAt"`
}

var stages = []string{"dependencies", "services", "migrate", "admin", "frontend", "backend", "verify"}

// stageDeps lists the stages whose inputs a stage depends on. A changed upstream
// fingerprint reruns every downstream stage even when its own inputs did not move.
var stageDeps = map[string][]string{
	"dependencies": nil,
	"services":     {"dependencies"},
	"migrate":      {"services"},
	"admin":        {"migrate"},
	"frontend":     {"dependencies"},
	"backend":      {"dependencies"},
	"verify":       {"frontend", "backend", "migrate"},
}

// Fingerprint binds a stage to the inputs that affect it, so a resumable run
// reruns only what changed. It hashes the manifest, the relevant lockfiles,
// migrations, source trees and the logical database connection, never secrets.
func fingerprint(options Options, stage string) string {
	digest := sha256.New()
	fmt.Fprintf(digest, "stage=%s|backend=%s|template=%s|profile=%s|database=%s|starter=%s|locale=%s|theme=%s|storage=%s\n",
		stage, options.Manifest.Backend, options.Manifest.Template, options.Manifest.Profile,
		options.Manifest.Database, options.Manifest.StarterVersion, options.Manifest.Locale,
		options.Manifest.Theme, options.Manifest.Storage)
	for _, name := range stageFiles(stage) {
		path := filepath.Join(options.Dir, filepath.FromSlash(name))
		if sum, ok := hashFile(path); ok {
			fmt.Fprintf(digest, "file=%s=%s\n", name, sum)
		}
	}
	for _, root := range stageTrees(stage) {
		hashTree(digest, filepath.Join(options.Dir, filepath.FromSlash(root)), options.Dir)
	}
	if stage == "services" || stage == "migrate" || stage == "admin" {
		fmt.Fprintf(digest, "database=%s|docker=%t\n", logicalDatabase(options.Dir), options.Docker)
	}
	if stage == "admin" {
		if values, err := readEnv(filepath.Join(options.Dir, ".env")); err == nil {
			fmt.Fprintf(digest, "admin=%s|%s\n", values["STARTER_ADMIN_NAME"], values["STARTER_ADMIN_EMAIL"])
		}
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func stageFiles(stage string) []string {
	common := []string{"package.json", "package-lock.json", "go.mod", "go.sum", "Cargo.toml", "Cargo.lock", "rust-toolchain.toml", ".tool-versions"}
	switch stage {
	case "dependencies":
		return common
	case "migrate":
		return []string{"starter.json", ".env.example"}
	case "admin":
		return []string{".env.example", "starter.json"}
	case "frontend":
		return append(common, "vite.config.ts", "vite.config.js", "vite.config.mts", "tsconfig.json", "tsconfig.app.json", "tsconfig.node.json", "components.json")
	case "backend":
		return []string{"go.mod", "go.sum", "Cargo.toml", "Cargo.lock", "build.rs", "main.go"}
	case "verify":
		return []string{"package.json", "package-lock.json", "go.mod", "go.sum", "Cargo.toml", "Cargo.lock", "tsconfig.json", ".env.example"}
	}
	return nil
}

func stageTrees(stage string) []string {
	switch stage {
	case "migrate":
		return []string{"database/migrations"}
	case "frontend":
		return []string{"resources/js", "resources/css"}
	case "backend":
		return []string{"bootstrap", "routes", "handlers", "services", "models", "internal", "src"}
	case "verify":
		return []string{"tests"}
	}
	return nil
}

func hashFile(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), true
}

func hashTree(digest io.Writer, root, base string) {
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return
	}
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			switch entry.Name() {
			case "node_modules", "target", ".git", "vendor", "build", "dist", "test-results", "playwright-report":
				return fs.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(base, path)
		if err != nil {
			return nil
		}
		if sum, ok := hashFile(path); ok {
			fmt.Fprintf(digest, "tree=%s=%s\n", filepath.ToSlash(relative), sum)
		}
		return nil
	})
}

// logicalDatabase returns the connection without credentials or query options,
// so a changed password does not invalidate a migrated database.
func logicalDatabase(dir string) string {
	values, err := readEnv(filepath.Join(dir, ".env"))
	if err != nil {
		return ""
	}
	raw := values["DATABASE_URL"]
	if raw == "" {
		return values["DB_CONNECTION"]
	}
	if strings.HasPrefix(raw, "sqlite:") {
		path := strings.TrimPrefix(strings.TrimPrefix(raw, "sqlite://"), "sqlite:")
		if before, _, ok := strings.Cut(path, "?"); ok {
			path = before
		}
		return "sqlite:" + path
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return values["DB_CONNECTION"]
	}
	parsed.User = nil
	parsed.RawQuery = ""
	return parsed.String()
}

// completed reports whether a stage and all its enabled upstream stages still
// match their inputs, and that its expected output is present.
func completed(current state, options Options, stage string) bool {
	if current.Completed[stage] != fingerprint(options, stage) || !outputPresent(options, stage) {
		return false
	}
	for _, dependency := range stageDeps[stage] {
		if !enabled(options, dependency) {
			continue
		}
		if !completed(current, options, dependency) {
			return false
		}
	}
	return true
}

func outputPresent(options Options, stage string) bool {
	dir := options.Dir
	switch stage {
	case "dependencies":
		if fileExists(filepath.Join(dir, "package.json")) {
			info, err := os.Stat(filepath.Join(dir, "node_modules"))
			return err == nil && info.IsDir()
		}
	case "frontend":
		if fileExists(filepath.Join(dir, "package.json")) {
			info, err := os.Stat(filepath.Join(dir, "public", "build"))
			return err == nil && info.IsDir()
		}
	}
	return true
}

func statePath(options Options) string {
	if options.StatePath != "" {
		return options.StatePath
	}
	return filepath.Join(options.Dir, ".lps", "install.json")
}

func loadState(path string) state {
	data, err := os.ReadFile(path)
	if err != nil {
		return state{Schema: 1, Completed: map[string]string{}}
	}
	var current state
	if json.Unmarshal(data, &current) != nil || current.Completed == nil {
		return state{Schema: 1, Completed: map[string]string{}}
	}
	return current
}

func saveState(path string, current state) error {
	current.Schema = 1
	current.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return err
	}
	temp := path + ".tmp"
	file, err := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write(append(data, '\n')); err != nil {
		file.Close()
		os.Remove(temp)
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		os.Remove(temp)
		return err
	}
	if err := file.Close(); err != nil {
		os.Remove(temp)
		return err
	}
	if err := os.Rename(temp, path); err != nil {
		os.Remove(temp)
		return err
	}
	return nil
}

// acquireLock prevents two installs from writing the same journal. A lock left
// by a killed process is stolen after six hours; older locks are otherwise kept.
func acquireLock(path string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	lock := path + ".lock"
	for range 2 {
		file, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			fmt.Fprintf(file, "%d\n", os.Getpid())
			file.Close()
			return func() { _ = os.Remove(lock) }, nil
		}
		info, statErr := os.Stat(lock)
		if statErr == nil && time.Since(info.ModTime()) > 6*time.Hour {
			_ = os.Remove(lock)
			continue
		}
		return nil, fmt.Errorf("another install is running for this project (%s)", lock)
	}
	return nil, fmt.Errorf("could not acquire the install lock %s", lock)
}

// Run executes the selected stages in order and persists progress after each.
func Run(ctx context.Context, options Options) (Result, error) {
	if options.Runner == nil {
		options.Runner = ExecRunner{}
	}
	if options.Progress == nil {
		options.Progress = func(string, string) {}
	}
	if options.CommandTimeout == 0 {
		options.CommandTimeout = 30 * time.Minute
	}
	path := statePath(options)
	if options.Preflight != nil {
		options.Progress("toolchains", "checking")
		if err := options.Preflight(ctx, options); err != nil {
			return Result{Target: options.Dir, Stages: []StageResult{}, State: path}, err
		}
	}
	release, err := acquireLock(path)
	if err != nil {
		return Result{Target: options.Dir, Stages: []StageResult{}, State: path}, err
	}
	defer release()
	current := loadState(path)
	result := Result{Target: options.Dir, Stages: []StageResult{}, State: path}
	ran := map[string]bool{}
	for _, stage := range stages {
		if !enabled(options, stage) {
			continue
		}
		if !options.Force && !upstreamRan(stage, ran) && completed(current, options, stage) {
			result.Stages = append(result.Stages, StageResult{Name: stage, Status: "skipped", Detail: "already completed"})
			options.Progress(stage, "already completed; skipped")
			continue
		}
		options.Progress(stage, "running")
		ran[stage] = true
		output, err := execute(ctx, options, stage)
		if err != nil {
			current.Failed = stage
			if saveErr := saveState(path, current); saveErr != nil {
				result.Stages = append(result.Stages, StageResult{Name: stage, Status: "failed", Detail: err.Error(), Output: output})
				result.OK = false
				return result, fmt.Errorf("%s: %w (and the journal could not be saved: %v)", stage, err, saveErr)
			}
			result.Stages = append(result.Stages, StageResult{Name: stage, Status: "failed", Detail: err.Error(), Output: output})
			result.OK = false
			return result, fmt.Errorf("%s: %w", stage, err)
		}
		current.Completed[stage] = fingerprint(options, stage)
		current.Failed = ""
		if err := saveState(path, current); err != nil {
			result.Stages = append(result.Stages, StageResult{Name: stage, Status: "failed", Detail: "the journal could not be saved", Output: output})
			result.OK = false
			return result, fmt.Errorf("%s finished but the journal could not be saved: %w", stage, err)
		}
		result.Stages = append(result.Stages, StageResult{Name: stage, Status: "done", Output: output})
	}
	result.OK = true
	return result, nil
}

func enabled(options Options, stage string) bool {
	switch stage {
	case "dependencies":
		return options.Install
	case "services", "migrate":
		return options.Migrate
	case "admin":
		return options.Migrate && options.Manifest.Profile != "clean"
	case "frontend", "backend":
		return options.Build
	case "verify":
		return options.Verify
	}
	return false
}

func execute(ctx context.Context, options Options, stage string) (string, error) {
	dir := options.Dir
	switch stage {
	case "dependencies":
		if fileExists(filepath.Join(dir, "package.json")) {
			npm := "npm"
			if fileExists(filepath.Join(dir, "package-lock.json")) {
				if err := run(ctx, options, stage, npm, []string{"ci"}); err != nil {
					return "", err
				}
			} else if err := run(ctx, options, stage, npm, []string{"install"}); err != nil {
				return "", err
			}
		}
		if options.Manifest.Backend == "laravel-go" {
			return "", run(ctx, options, stage, "go", []string{"mod", "tidy"})
		}
		return "", run(ctx, options, stage, "cargo", []string{"fetch", "--locked"})
	case "services":
		options.Progress(stage, "provisioning "+options.Manifest.Database)
		_, err := services.Ensure(ctx, services.Options{
			Dir: dir, Identifier: options.Manifest.Backend + "-" + filepath.Base(dir),
			Database: options.Manifest.Database, Docker: options.Docker, Runner: options.Services,
		})
		return "", err
	case "migrate":
		if options.Manifest.Backend == "laravel-go" {
			return "", run(ctx, options, stage, "go", []string{"run", ".", "migrate"})
		}
		return "", run(ctx, options, stage, "cargo", []string{"run", "--locked", "--", "migrate"})
	case "admin":
		return runAdmin(ctx, options, stage)
	case "frontend":
		if !fileExists(filepath.Join(dir, "package.json")) {
			return "", nil
		}
		return "", run(ctx, options, stage, "npm", []string{"run", "build"})
	case "backend":
		if options.Manifest.Backend == "laravel-go" {
			return "", run(ctx, options, stage, "go", []string{"build", "./..."})
		}
		return "", run(ctx, options, stage, "cargo", []string{"build", "--locked"})
	case "verify":
		if options.Manifest.Backend == "laravel-go" {
			if err := run(ctx, options, stage, "go", []string{"test", "./..."}); err != nil {
				return "", err
			}
		} else if err := run(ctx, options, stage, "cargo", []string{"test", "--locked"}); err != nil {
			return "", err
		}
		if fileExists(filepath.Join(dir, "package.json")) {
			return "", run(ctx, options, stage, "npm", []string{"run", "types:check"})
		}
		return "", nil
	}
	return "", nil
}

func run(ctx context.Context, options Options, stage, name string, args []string) error {
	options.Progress(stage, "$ "+name+" "+strings.Join(args, " "))
	child, cancel := context.WithTimeout(ctx, options.CommandTimeout)
	defer cancel()
	output, err := options.Runner.Run(child, options.Dir, name, args, nil)
	if err != nil {
		detail := strings.TrimSpace(output)
		if len(detail) > 4000 {
			detail = detail[len(detail)-4000:]
		}
		if detail == "" {
			detail = err.Error()
		}
		return fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, detail)
	}
	return nil
}

func runAdmin(ctx context.Context, options Options, stage string) (string, error) {
	envPath := filepath.Join(options.Dir, ".env")
	values, err := readEnv(envPath)
	if err != nil {
		return "", err
	}
	name := firstNonEmpty(options.Admin.Name, values["STARTER_ADMIN_NAME"], os.Getenv("STARTER_ADMIN_NAME"))
	email := firstNonEmpty(options.Admin.Email, values["STARTER_ADMIN_EMAIL"], os.Getenv("STARTER_ADMIN_EMAIL"))
	password := firstNonEmpty(options.Admin.Password, values["STARTER_ADMIN_PASSWORD"], os.Getenv("STARTER_ADMIN_PASSWORD"))
	if password == "" && options.Admin.Prompt != nil {
		var promptErr error
		name, email, password, promptErr = options.Admin.Prompt()
		if promptErr != nil {
			return "", promptErr
		}
	}
	if name == "" || email == "" || password == "" {
		return "", errors.New("the admin profile needs STARTER_ADMIN_NAME, STARTER_ADMIN_EMAIL and STARTER_ADMIN_PASSWORD (or an interactive prompt)")
	}
	// The password is passed through the child environment only; it is never
	// written to .env or printed.
	updated := compose.SetEnv(mustRead(envPath), map[string]string{
		"STARTER_ADMIN_NAME": name, "STARTER_ADMIN_EMAIL": email,
	})
	if err := os.WriteFile(envPath, []byte(updated), 0o600); err != nil {
		return "", err
	}
	extra := []string{"STARTER_ADMIN_NAME=" + name, "STARTER_ADMIN_EMAIL=" + email, "STARTER_ADMIN_PASSWORD=" + password}
	var command string
	var args []string
	if options.Manifest.Backend == "laravel-go" {
		command, args = "go", []string{"run", ".", "starter:admin"}
	} else {
		command, args = "cargo", []string{"run", "--locked", "--", "starter:admin"}
	}
	options.Progress(stage, "$ "+command+" "+strings.Join(args, " "))
	child, cancel := context.WithTimeout(ctx, options.CommandTimeout)
	defer cancel()
	output, err := options.Runner.Run(child, options.Dir, command, args, extra)
	if err != nil {
		return output, fmt.Errorf("create the initial administrator: %w", err)
	}
	// The password only lives in .env; never echo it.
	return "", nil
}

func readEnv(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, value, found := strings.Cut(trimmed, "=")
		if found {
			values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"`)
		}
	}
	return values, nil
}

func mustRead(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func fileExists(name string) bool {
	info, err := os.Stat(name)
	return err == nil && !info.IsDir()
}

// upstreamRan reports whether this run already reran an upstream stage, so its
// dependents rerun even after the upstream mark was refreshed.
func upstreamRan(stage string, ran map[string]bool) bool {
	for _, dependency := range stageDeps[stage] {
		if ran[dependency] || upstreamRan(dependency, ran) {
			return true
		}
	}
	return false
}

// EnsureToolchains installs the missing user-space toolchains required by the
// selected backend and frontend. It is the default preflight wired by the CLI;
// the low-level Run tests leave it nil so they stay hermetic.
func EnsureToolchains(ctx context.Context, options Options) error {
	_ = envmgr.AddManagedPaths()
	frontend := fileExists(filepath.Join(options.Dir, "package.json"))
	plan := envmgr.PlanFor(options.Manifest.Backend, options.Manifest.Database, options.Docker, frontend)
	report := envmgr.Inspect(plan)
	if report.OK {
		return nil
	}
	missing := make([]string, 0, len(report.Checks))
	for _, check := range report.Checks {
		if check.Required && !check.OK {
			missing = append(missing, check.Tool)
		}
	}
	options.Progress("toolchains", "missing "+strings.Join(missing, ", "))
	consent := options.Consent
	if consent == nil {
		yes := options.Yes
		consent = func(envmgr.Requirement) bool { return yes }
	}
	actions, after, err := envmgr.Fix(ctx, plan, envmgr.FixOptions{Consent: consent})
	if err != nil {
		return fmt.Errorf("install toolchains: %w", err)
	}
	for _, action := range actions {
		options.Progress("toolchains", action.Tool+": "+action.Detail)
	}
	if !after.OK {
		remaining := make([]string, 0, len(after.Checks))
		for _, check := range after.Checks {
			if check.Required && !check.OK {
				remaining = append(remaining, check.Tool+": "+check.Fix)
			}
		}
		return fmt.Errorf("toolchains are still missing: %s", strings.Join(remaining, "; "))
	}
	return nil
}
