package install

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	if err := os.MkdirAll(filepath.Join(dir, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "public", "build"), 0o755); err != nil {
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
	current, err := loadState(filepath.Join(dir, ".lps", "install.json"))
	if err != nil {
		t.Fatal(err)
	}
	if current.Failed != "frontend" {
		t.Fatalf("failed stage = %q", current.Failed)
	}
	if _, ok := current.Completed["dependencies"]; !ok {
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

func stageStatus(result Result, name string) string {
	for _, stage := range result.Stages {
		if stage.Name == name {
			return stage.Status
		}
	}
	return ""
}

func TestFrontendChangeRerunsOnlyDownstream(t *testing.T) {
	dir := app(t, "laravel-rust", "admin")
	if err := os.MkdirAll(filepath.Join(dir, "resources", "js"), 0o755); err != nil {
		t.Fatal(err)
	}
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-rust", Profile: "admin", Database: "sqlite", StarterVersion: "test"},
		Runner:   &fakeRunner{}, Install: true, Migrate: true, Build: true, Verify: true,
		Admin: AdminOptions{Name: "Admin", Email: "admin@example.test", Password: strings.Repeat("x", 16)},
	}
	if _, err := Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "resources", "js", "app.tsx"), []byte("export {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := Run(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"frontend", "verify"} {
		if got := stageStatus(result, name); got != "done" {
			t.Fatalf("%s = %s, want done", name, got)
		}
	}
	for _, name := range []string{"dependencies", "backend", "migrate"} {
		if got := stageStatus(result, name); got != "skipped" {
			t.Fatalf("%s = %s, want skipped", name, got)
		}
	}
}

func TestLockfileChangeInvalidatesDependentStages(t *testing.T) {
	dir := app(t, "laravel-go", "clean")
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-go", Profile: "clean", Database: "sqlite", StarterVersion: "test"},
		Runner:   &fakeRunner{}, Install: true, Migrate: true, Build: true, Verify: true,
	}
	if _, err := Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte(`{"changed":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := Run(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"dependencies", "frontend", "backend", "verify"} {
		if got := stageStatus(result, name); got != "done" {
			t.Fatalf("%s = %s, want done", name, got)
		}
	}
}

func TestMissingOutputRerunsStage(t *testing.T) {
	dir := app(t, "laravel-go", "clean")
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-go", Profile: "clean", Database: "sqlite", StarterVersion: "test"},
		Runner:   &fakeRunner{}, Install: true, Build: true, Verify: true,
	}
	if _, err := Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "public", "build")); err != nil {
		t.Fatal(err)
	}
	result, err := Run(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	if got := stageStatus(result, "frontend"); got != "done" {
		t.Fatalf("frontend = %s, want done", got)
	}
	if got := stageStatus(result, "verify"); got != "done" {
		t.Fatalf("verify = %s, want done", got)
	}
	if got := stageStatus(result, "dependencies"); got != "skipped" {
		t.Fatalf("dependencies = %s, want skipped", got)
	}
}

func TestJournalSaveFailureIsReported(t *testing.T) {
	dir := app(t, "laravel-go", "clean")
	if err := os.MkdirAll(filepath.Join(dir, ".lps", "install.json.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-go", Profile: "clean", Database: "sqlite", StarterVersion: "test"},
		Runner:   &fakeRunner{}, Install: true,
	}
	_, err := Run(context.Background(), options)
	if err == nil || !strings.Contains(err.Error(), "journal could not be saved") {
		t.Fatalf("error = %v", err)
	}
}

func TestConcurrentInstallIsRefused(t *testing.T) {
	dir := app(t, "laravel-go", "clean")
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-go", Profile: "clean", Database: "sqlite", StarterVersion: "test"},
		Runner:   &fakeRunner{}, Install: true,
	}
	release, err := acquireLock(statePath(options))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Run(context.Background(), options); err == nil || !strings.Contains(err.Error(), "another install") {
		t.Fatalf("error = %v", err)
	}
	// A live owner keeps exclusivity regardless of the lock file's age.
	old := time.Now().Add(-7 * time.Hour)
	if err := os.Chtimes(statePath(options)+".lock", old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(context.Background(), options); err == nil || !strings.Contains(err.Error(), "another install") {
		t.Fatalf("an old lock with a live owner was stolen: %v", err)
	}
	release()
	if _, err := Run(context.Background(), options); err != nil {
		t.Fatalf("released lock was not acquired: %v", err)
	}
}

func TestCorruptInstallJournalIsExplicit(t *testing.T) {
	dir := app(t, "laravel-go", "clean")
	if err := os.MkdirAll(filepath.Join(dir, ".lps"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".lps", "install.json"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-go", Profile: "clean", Database: "sqlite", StarterVersion: "test"},
		Runner:   &fakeRunner{}, Install: true,
	}
	_, err := Run(context.Background(), options)
	if err == nil || !strings.Contains(err.Error(), "corrupt") {
		t.Fatalf("error = %v", err)
	}
}

type timeoutRunner struct{}

func (timeoutRunner) Run(ctx context.Context, _, _ string, _ []string, _ []string) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}

func TestCommandTimeoutFailsTheStage(t *testing.T) {
	dir := app(t, "laravel-go", "clean")
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-go", Profile: "clean", Database: "sqlite", StarterVersion: "test"},
		Runner:   timeoutRunner{}, Install: true,
		CommandTimeout: 10 * time.Millisecond,
	}
	_, err := Run(context.Background(), options)
	if err == nil || !strings.Contains(err.Error(), "deadline exceeded") {
		t.Fatalf("error = %v", err)
	}
}

func TestAdminNameWithSpacesIsQuoted(t *testing.T) {
	dir := app(t, "laravel-rust", "admin")
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-rust", Profile: "admin", Database: "sqlite", StarterVersion: "test"},
		Runner:   &fakeRunner{}, Migrate: true,
		Admin: AdminOptions{Name: "Rust Admin", Email: "rust@example.test", Password: strings.Repeat("x", 16)},
	}
	if _, err := Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `STARTER_ADMIN_NAME="Rust Admin"`) {
		t.Fatalf("the admin name is not quoted for the Rust dotenv parser: %s", data)
	}
}

func TestSkipAdminOmitsTheFirstAdministrator(t *testing.T) {
	dir := app(t, "laravel-go", "admin")
	options := Options{
		Dir:       dir,
		Manifest:  compose.Manifest{Backend: "laravel-go", Profile: "admin", Database: "sqlite", StarterVersion: "test"},
		Runner:    &fakeRunner{},
		Install:   true,
		Migrate:   true,
		SkipAdmin: true,
	}
	result, err := Run(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range result.Stages {
		if stage.Name == "admin" {
			t.Fatal("the admin stage ran despite --skip-admin")
		}
	}
}

type cancelledRunner struct{}

func (cancelledRunner) Run(ctx context.Context, _, _ string, _ []string, _ []string) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}

func TestCancelledInstallFailsWithoutCompletingStages(t *testing.T) {
	dir := app(t, "laravel-go", "clean")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	options := Options{
		Dir:      dir,
		Manifest: compose.Manifest{Backend: "laravel-go", Profile: "clean", Database: "sqlite", StarterVersion: "test"},
		Runner:   cancelledRunner{}, Install: true,
	}
	if _, err := Run(ctx, options); err == nil {
		t.Fatal("a cancelled install was reported as successful")
	}
	current, err := loadState(filepath.Join(dir, ".lps", "install.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := current.Completed["dependencies"]; ok {
		t.Fatal("a cancelled dependency stage was marked complete")
	}
}

func TestLockHolderHelper(t *testing.T) {
	if os.Getenv("LPS_LOCK_HELPER") != "1" {
		return
	}
	release, err := acquireLock(os.Getenv("LPS_LOCK_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if err := os.WriteFile(os.Getenv("LPS_LOCK_READY"), []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(60 * time.Second)
}

func TestAbruptProcessReleaseReleasesTheLock(t *testing.T) {
	if testing.Short() {
		t.Skip("spawns a helper process")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, ".lps", "install.json")
	ready := filepath.Join(dir, "lock-ready")
	command := exec.Command(os.Args[0], "-test.run=TestLockHolderHelper", "-test.timeout=2m")
	command.Env = append(os.Environ(),
		"LPS_LOCK_HELPER=1",
		"LPS_LOCK_PATH="+path,
		"LPS_LOCK_READY="+ready,
	)
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	}()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := os.Stat(ready); err != nil {
		t.Fatalf("helper did not take the lock: %v", err)
	}
	if _, err := acquireLock(path); err == nil {
		t.Fatal("the lock was stolen while its owner was alive")
	}
	if err := command.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = command.Wait()
	release, err := acquireLock(path)
	if err != nil {
		t.Fatalf("the kernel did not release the lock after the kill: %v", err)
	}
	release()
}
