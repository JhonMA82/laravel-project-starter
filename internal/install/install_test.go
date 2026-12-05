package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JhonMA82/laravel-project-starter/internal/compose"
)

type fakeRunner struct {
	calls   [][]string
	envs    [][]string
	failOn  string
	outputs map[string]string
}

func (f *fakeRunner) Run(_ context.Context, dir, name string, args []string, env []string) (string, error) {
	call := append([]string{name}, args...)
	f.calls = append(f.calls, call)
	f.envs = append(f.envs, append([]string{}, env...))
	joined := strings.Join(call, " ")
	if f.failOn != "" && strings.Contains(joined, f.failOn) {
		return "boom", errors.New("boom")
	}
	return f.outputs[joined], nil
}

func app(t *testing.T, backend, profile string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_KEY=base64:x\nDATABASE_URL=sqlite:storage/database.sqlite\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "starter.json"), []byte(`{"backend":"`+backend+`","profile":"`+profile+`","database":"sqlite"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"scripts":{"build":"x","types:check":"x"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestStagesRunInOrderAndResumeSkips(t *testing.T) {
	dir := app(t, "laravel-rust", "admin")
	runner := &fakeRunner{}
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-rust", Profile: "admin", Database: "sqlite", StarterVersion: "test"},
		Runner:   runner, Install: true, Migrate: true, Build: true, Verify: true,
		Admin: AdminOptions{Name: "Admin", Email: "admin@example.test", Password: strings.Repeat("x", 16)},
	}
	result, err := Run(context.Background(), options)
	if err != nil {
		t.Fatalf("run: %v (%#v)", err, result.Stages)
	}
	if len(result.Stages) != 7 {
		t.Fatalf("stages = %#v", result.Stages)
	}
	adminEnv := false
	for _, call := range runner.calls {
		if strings.Contains(strings.Join(call, " "), strings.Repeat("x", 16)) {
			t.Fatal("the admin password leaked into the command line")
		}
	}
	for _, env := range runner.envs {
		for _, entry := range env {
			if strings.HasPrefix(entry, "STARTER_ADMIN_PASSWORD=") {
				adminEnv = true
			}
		}
	}
	if !adminEnv {
		t.Fatal("the admin password was not passed through the environment")
	}
	// The admin stage must have been invoked with env vars, never argv.
	second := &fakeRunner{}
	options.Runner = second
	resumed, err := Run(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range resumed.Stages {
		if stage.Status != "skipped" {
			t.Fatalf("stage %s = %s, expected skipped", stage.Name, stage.Status)
		}
	}
	if len(second.calls) != 0 {
		t.Fatalf("resume executed commands: %#v", second.calls)
	}
}

func TestFailureKeepsCompletedStages(t *testing.T) {
	dir := app(t, "laravel-go", "clean")
	runner := &fakeRunner{failOn: "npm run build"}
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-go", Profile: "clean", Database: "sqlite", StarterVersion: "test"},
		Runner:   runner, Install: true, Migrate: true, Build: true,
	}
	if _, err := Run(context.Background(), options); err == nil {
		t.Fatal("expected the build to fail")
	}
	state := loadState(filepath.Join(dir, ".lps", "install.json"))
	if state.Failed != "frontend" {
		t.Fatalf("failed stage = %q", state.Failed)
	}
	if _, ok := state.Completed["dependencies"]; !ok {
		t.Fatal("completed stages were lost")
	}
}

func TestAdminRequiresCredentials(t *testing.T) {
	dir := app(t, "laravel-go", "admin")
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-go", Profile: "admin", Database: "sqlite", StarterVersion: "test"},
		Runner:   &fakeRunner{}, Migrate: true,
	}
	if _, err := Run(context.Background(), options); err == nil {
		t.Fatal("expected missing admin credentials to fail")
	}
}
