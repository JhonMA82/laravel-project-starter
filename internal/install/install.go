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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/JhonMA82/laravel-project-starter/internal/compose"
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

// Fingerprint binds a stage to the inputs that affect it, so a resumable run
// reruns only what changed.
func fingerprint(options Options, stage string) string {
	value := strings.Join([]string{
		stage, options.Manifest.Backend, options.Manifest.Template, options.Manifest.Profile,
		options.Manifest.Database, options.Manifest.StarterVersion, options.Manifest.Locale,
		options.Manifest.Theme, options.Manifest.Storage,
	}, "|")
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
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
	if err := os.WriteFile(temp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(temp, path)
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
	current := loadState(path)
	result := Result{Target: options.Dir, Stages: []StageResult{}, State: path}
	for _, stage := range stages {
		if !enabled(options, stage) {
			continue
		}
		mark := fingerprint(options, stage)
		if !options.Force && current.Completed[stage] == mark {
			result.Stages = append(result.Stages, StageResult{Name: stage, Status: "skipped", Detail: "already completed"})
			options.Progress(stage, "already completed; skipped")
			continue
		}
		options.Progress(stage, "running")
		output, err := execute(ctx, options, stage)
		if err != nil {
			current.Failed = stage
			_ = saveState(path, current)
			result.Stages = append(result.Stages, StageResult{Name: stage, Status: "failed", Detail: err.Error(), Output: output})
			result.OK = false
			return result, fmt.Errorf("%s: %w", stage, err)
		}
		current.Completed[stage] = mark
		current.Failed = ""
		_ = saveState(path, current)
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
