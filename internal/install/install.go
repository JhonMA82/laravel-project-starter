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
	"github.com/JhonMA82/laravel-project-starter/internal/oslock"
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
	Dir      string
	Manifest compose.Manifest
	Runner   Runner
	Services services.Runner
	Docker   bool
	// ServiceMode is resolved by Run before toolchains are planned: sqlite,
	// external or container. An empty value keeps the historical auto mode.
	ServiceMode    string
	Install        bool
	Migrate        bool
	Build          bool
	Verify         bool
	Force          bool
	SkipAdmin      bool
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

var stages = []string{"dependencies", "services", "migrate", "secure", "admin", "frontend", "backend", "verify"}

// stageDeps lists the stages whose inputs a stage depends on. A changed upstream
// fingerprint reruns every downstream stage even when its own inputs did not move.
var stageDeps = map[string][]string{
	"dependencies": nil,
	"services":     {"dependencies"},
	"migrate":      {"services"},
	"secure":       {"migrate"},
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
	if stage == "services" || stage == "migrate" || stage == "secure" || stage == "admin" {
		fmt.Fprintf(digest, "database=%s|docker=%t|mode=%s\n", logicalDatabase(options.Dir), options.Docker, options.ServiceMode)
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
	case "secure":
		return []string{".env", "starter.json"}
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

func loadState(path string) (state, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return state{Schema: 1, Completed: map[string]string{}}, nil
	}
	if err != nil {
		return state{}, fmt.Errorf("read the install journal %s: %w", path, err)
	}
	var current state
	if err := json.Unmarshal(data, &current); err != nil {
		return state{}, fmt.Errorf("the install journal %s is corrupt; inspect it and remove it explicitly before retrying: %w", path, err)
	}
	if current.Schema != 1 {
		return state{}, fmt.Errorf("the install journal %s uses unsupported schema %d", path, current.Schema)
	}
	if current.Completed == nil {
		current.Completed = map[string]string{}
	}
	return current, nil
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

// acquireLock is implemented per platform with an operating-system lock. A
// lock is never stolen because of its age: the kernel releases it when its
// owner exits, so a live slow install keeps exclusivity.
func acquireLock(path string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	release, err := oslock.Acquire(path + ".lock")
	if err != nil {
		return nil, fmt.Errorf("another install is running for this project (%s): %w", path, err)
	}
	return release, nil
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
	// The project lock protects the journal and every file a stage writes. It
	// is taken before the toolchain preflight, which may mutate shared
	// toolchains under its own per-resource locks.
	release, err := acquireLock(path)
	if err != nil {
		return Result{Target: options.Dir, Stages: []StageResult{}, State: path}, err
	}
	defer release()
	if options.ServiceMode == "" && options.Manifest.Database != "" && options.Manifest.Database != "sqlite" {
		resolution, err := services.Resolve(ctx, services.Options{
			Dir:        options.Dir,
			Identifier: options.Manifest.Backend + "-" + filepath.Base(options.Dir),
			Database:   options.Manifest.Database,
			Docker:     options.Docker,
			Runner:     options.Services,
		})
		if err != nil {
			return Result{Target: options.Dir, Stages: []StageResult{}, State: path}, err
		}
		options.ServiceMode = resolution.Mode
		options.Progress("services", resolution.Detail)
	}
	if options.Preflight != nil {
		options.Progress("toolchains", "checking")
		if err := options.Preflight(ctx, options); err != nil {
			return Result{Target: options.Dir, Stages: []StageResult{}, State: path}, err
		}
	}
	current, err := loadState(path)
	if err != nil {
		return Result{Target: options.Dir, Stages: []StageResult{}, State: path}, err
	}
	result := Result{Target: options.Dir, Stages: []StageResult{}, State: path}
	ran := map[string]bool{}
	for _, stage := range stages {
		if !enabled(options, stage) {
			continue
		}
		if !options.Force && !upstreamRan(stage, ran) && completed(current, options, stage) {
			if stage == "services" {
				// A completed journal does not prove the service is still running.
				// Reconcile it before trusting the skip; a changed port invalidates
				// the stored fingerprint below.
				if _, err := ensureService(ctx, options); err != nil {
					result.Stages = append(result.Stages, StageResult{Name: stage, Status: "failed", Detail: err.Error()})
					result.OK = false
					return result, fmt.Errorf("%s: %w", stage, err)
				}
			}
			if completed(current, options, stage) {
				result.Stages = append(result.Stages, StageResult{Name: stage, Status: "skipped", Detail: "already completed"})
				options.Progress(stage, "already completed; skipped")
				continue
			}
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
	case "secure":
		return options.Migrate && options.Manifest.Database == "postgres"
	case "admin":
		return options.Migrate && options.Manifest.Profile != "clean" && !options.SkipAdmin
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
		_, err := ensureService(ctx, options)
		return "", err
	case "migrate":
		// Migrations run through the dedicated migrator identity when the
		// provisioner or the operator provided one. The runtime .env keeps the
		// restricted application DSN.
		env := migrationEnv(dir)
		if options.Manifest.Backend == "laravel-go" {
			return "", runWithEnv(ctx, options, stage, "go", []string{"run", ".", "migrate"}, env)
		}
		return "", runWithEnv(ctx, options, stage, "cargo", []string{"run", "--locked", "--", "migrate"}, env)
	case "secure":
		detail, err := verifyPostgresRuntime(ctx, options.Dir, options.Manifest)
		if err != nil {
			return "", err
		}
		options.Progress(stage, detail)
		return detail, nil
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
		env := VerificationEnv(dir)
		if options.Manifest.Backend == "laravel-go" {
			if err := runWithEnv(ctx, options, stage, "go", []string{"test", "./..."}, env); err != nil {
				return "", err
			}
		} else if err := runWithEnv(ctx, options, stage, "cargo", []string{"test", "--locked"}, env); err != nil {
			return "", err
		}
		if fileExists(filepath.Join(dir, "package.json")) {
			return "", run(ctx, options, stage, "npm", []string{"run", "types:check"})
		}
		return "", nil
	}
	return "", nil
}

func ensureService(ctx context.Context, options Options) (services.Result, error) {
	return services.Ensure(ctx, services.Options{
		Dir: options.Dir, Identifier: options.Manifest.Backend + "-" + filepath.Base(options.Dir),
		Database: options.Manifest.Database, Mode: options.ServiceMode,
		Docker: options.Docker, Tenant: options.Manifest.Tenancy, Runner: options.Services,
	})
}

func run(ctx context.Context, options Options, stage, name string, args []string) error {
	return runWithEnv(ctx, options, stage, name, args, nil)
}

func runWithEnv(ctx context.Context, options Options, stage, name string, args, env []string) error {
	options.Progress(stage, "$ "+name+" "+strings.Join(args, " "))
	child, cancel := context.WithTimeout(ctx, options.CommandTimeout)
	defer cancel()
	output, err := options.Runner.Run(child, options.Dir, name, args, env)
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

// migrationEnv reads the migrator DSN kept outside .env. The runtime server
// never loads this file, and the value is only passed to the migration child.
// VerificationEnv points the generated test suite at the migrator connection
// when one is available. Test helpers create and rebuild their own database,
// which the runtime role must not be allowed to do; the runtime DSN stays in
// .env and is checked separately by the secure stage.
func VerificationEnv(dir string) []string {
	env := migrationEnv(dir)
	if len(env) == 0 {
		return nil
	}
	dsn := strings.TrimPrefix(env[0], "DATABASE_URL=")
	return append(env, "STARTER_TEST_DATABASE_URL="+dsn)
}

func migrationEnv(dir string) []string {
	values, err := readEnv(filepath.Join(dir, ".lps", "migrate.env"))
	if err != nil {
		return nil
	}
	dsn := values["DATABASE_URL"]
	if dsn == "" {
		return nil
	}
	return []string{"DATABASE_URL=" + dsn}
}

// VerifyRuntime re-runs the security gate from `lps verify` using the exact
// runtime DSN. SQLite and MySQL are covered by their application predicates.
func VerifyRuntime(ctx context.Context, dir string, manifest compose.Manifest) error {
	if manifest.Database != "postgres" {
		return nil
	}
	_, err := verifyPostgresRuntime(ctx, dir, manifest)
	return err
}

// verifyPostgresRuntime verifies the exact runtime DSN after migrations. A role
// that can bypass RLS or own protected tables fails instead of producing a
// false "secure SaaS" state.
func verifyPostgresRuntime(ctx context.Context, dir string, manifest compose.Manifest) (string, error) {
	values, err := readEnv(filepath.Join(dir, ".env"))
	if err != nil {
		return "", err
	}
	dsn := values["DATABASE_URL"]
	if dsn == "" {
		return "", errors.New("the PostgreSQL runtime DSN is missing from .env")
	}
	requireTenant := manifest.Tenancy || strings.EqualFold(values["STARTER_TENANCY"], "true") || manifest.Profile == "saas" || manifest.Profile == "enterprise"
	report, err := services.VerifyPostgresWithOptions(ctx, dsn, services.PostgresOptions{
		RequireTenant: requireTenant,
		Backend:       manifest.Backend,
		Capabilities:  manifest.Capabilities,
	})
	if err != nil {
		return "", fmt.Errorf("verify the PostgreSQL runtime connection: %w", err)
	}
	if len(report.Problems) > 0 {
		return "", fmt.Errorf("the PostgreSQL runtime role is not safe: %s", strings.Join(report.Problems, "; "))
	}
	return fmt.Sprintf("runtime role %s is restricted; %d protected tables verified", report.User, len(report.Tables)), nil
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
	plan := envmgr.PlanFor(options.Manifest.Backend, options.Manifest.Database, options.ServiceMode == services.ModeContainer, frontend)
	plan.Dir = options.Dir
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
	actions, after, err := envmgr.Fix(ctx, plan, envmgr.FixOptions{Dir: options.Dir, Consent: consent})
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
