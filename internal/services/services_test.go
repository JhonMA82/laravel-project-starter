package services

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeRunner struct {
	calls [][]string
	fail  bool
}

func (f *fakeRunner) Run(_ context.Context, dir, name string, args []string) (string, error) {
	f.calls = append(f.calls, append([]string{name}, args...))
	if f.fail {
		return "boom", os.ErrPermission
	}
	return "container-id", nil
}

func (f *fakeRunner) LookPath(name string) (string, error) {
	if name == "docker" {
		return "/usr/bin/docker", nil
	}
	return "", os.ErrNotExist
}

func writeApp(t *testing.T, dsn string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_KEY=base64:x\nDATABASE_URL="+dsn+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSQLiteCreatesFile(t *testing.T) {
	dir := writeApp(t, "sqlite:storage/database.sqlite")
	result, err := Ensure(context.Background(), Options{Dir: dir, Database: "sqlite"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Created {
		t.Fatal("expected the empty file to be reported as created")
	}
	if _, err := os.Stat(filepath.Join(dir, "storage", "database.sqlite")); err != nil {
		t.Fatal(err)
	}
}

func TestExistingPostgresIsReused(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:5432/app_db")
	runner := &fakeRunner{}
	result, err := Ensure(context.Background(), Options{
		Dir: dir, Database: "postgres", Runner: runner,
		Wait: func(string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Created || len(runner.calls) != 0 {
		t.Fatalf("existing service should not start a container: %#v", result)
	}
}

func TestPostgresStartsIsolatedContainerAndRewritesEnv(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:59999/app_db")
	runner := &fakeRunner{}
	result, err := Ensure(context.Background(), Options{
		Dir: dir, Identifier: "demo-app", Database: "postgres", Docker: true, Runner: runner,
		Wait: func(address string) error {
			if strings.HasSuffix(address, ":59999") {
				return os.ErrDeadlineExceeded
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Created || !strings.HasPrefix(result.Container, "lps-demo-app-postgres") {
		t.Fatalf("result = %#v", result)
	}
	if len(runner.calls) != 1 || runner.calls[0][0] != "docker" || runner.calls[0][1] != "run" {
		t.Fatalf("calls = %#v", runner.calls)
	}
	args := strings.Join(runner.calls[0], " ")
	for _, expected := range []string{"postgres:16-alpine", "POSTGRES_PASSWORD=secret", "127.0.0.1:"} {
		if !strings.Contains(args, expected) {
			t.Fatalf("docker args missing %q: %s", expected, args)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "59999") || !strings.Contains(string(data), "postgres://app_user:secret@127.0.0.1:") {
		t.Fatalf(".env was not rewritten: %s", data)
	}
	if _, err := os.Stat(filepath.Join(dir, ".lps", "services.json")); err != nil {
		t.Fatal("service journal missing")
	}
}

func TestMySQLStartsIsolatedContainerAndWaitsForQueries(t *testing.T) {
	dir := writeApp(t, "mysql://app_user:secret@127.0.0.1:59999/app_db")
	runner := &fakeRunner{}
	result, err := Ensure(context.Background(), Options{
		Dir: dir, Identifier: "demo-app", Database: "mysql", Docker: true, Runner: runner,
		Wait: func(address string) error {
			if strings.HasSuffix(address, ":59999") {
				return os.ErrDeadlineExceeded
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Created || !strings.HasPrefix(result.Container, "lps-demo-app-mysql") {
		t.Fatalf("result = %#v", result)
	}
	if len(runner.calls) != 2 || runner.calls[0][1] != "run" || runner.calls[1][1] != "exec" {
		t.Fatalf("calls = %#v", runner.calls)
	}
	run := strings.Join(runner.calls[0], " ")
	for _, expected := range []string{"mysql:8.4", "MYSQL_USER=app_user", "MYSQL_PASSWORD=secret", "MYSQL_DATABASE=app_db"} {
		if !strings.Contains(run, expected) {
			t.Fatalf("docker args missing %q: %s", expected, run)
		}
	}
	probe := strings.Join(runner.calls[1], " ")
	for _, expected := range []string{"--protocol=tcp", "-u app_user", "-psecret", "select 1", "app_db"} {
		if !strings.Contains(probe, expected) {
			t.Fatalf("readiness probe missing %q: %s", expected, probe)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "59999") || !strings.Contains(string(data), "mysql://app_user:secret@127.0.0.1:") {
		t.Fatalf(".env was not rewritten: %s", data)
	}
}

func TestPostgresWithoutDockerFailsActionably(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:59999/app_db")
	_, err := Ensure(context.Background(), Options{
		Dir: dir, Database: "postgres", Runner: &fakeRunner{},
		Wait: func(string) error { return os.ErrDeadlineExceeded },
	})
	if err == nil || !strings.Contains(err.Error(), "Docker") {
		t.Fatalf("error = %v", err)
	}
}
