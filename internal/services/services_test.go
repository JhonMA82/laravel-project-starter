package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeRunner struct {
	dir      string
	calls    [][]string
	docker   bool
	probe    func(ctx context.Context, database, dsn string) error
	captured map[string]string
	failRun  bool
	inspect  func(args []string) (string, error)
}

func newFakeRunner() *fakeRunner {
	return &fakeRunner{docker: true, captured: map[string]string{}}
}

func (f *fakeRunner) LookPath(name string) (string, error) {
	if name == "docker" && f.docker {
		return "/usr/bin/docker", nil
	}
	return "", os.ErrNotExist
}

func (f *fakeRunner) Run(_ context.Context, _ string, name string, args []string) (string, error) {
	f.calls = append(f.calls, append([]string{name}, args...))
	if name != "docker" {
		return "", os.ErrPermission
	}
	if len(args) == 0 {
		return "", errors.New("empty docker command")
	}
	switch args[0] {
	case "inspect":
		if f.inspect != nil {
			return f.inspect(args)
		}
		return "Error: No such object: " + args[len(args)-1], errors.New("exit status 1")
	case "run":
		for index, arg := range args {
			if arg == "--env-file" && index+1 < len(args) {
				data, _ := os.ReadFile(args[index+1])
				f.captured["envfile"] = string(data)
			}
		}
		data, _ := os.ReadFile(filepath.Join(f.dir, ".lps", "services.json"))
		f.captured["journal-before-run"] = string(data)
		if f.failRun {
			return "boom", errors.New("run failed")
		}
		return "container-id", nil
	case "cp":
		if len(args) < 3 {
			return "", errors.New("bad cp")
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			return "", err
		}
		f.captured[args[2]] = string(data)
		return "", nil
	case "exec":
		if len(args) < 2 {
			return "", errors.New("bad exec")
		}
		command := ""
		for _, arg := range args[1:] {
			if !strings.HasPrefix(arg, "-") && !strings.Contains(arg, "=") && command == "" {
				command = arg
				break
			}
		}
		switch command {
		case "psql", "mysql", "pg_isready", "mysqladmin", "rm":
			return "", nil
		}
		return "", nil
	case "port":
		return "127.0.0.1:55432", nil
	case "start":
		return "", nil
	case "info":
		if !f.docker {
			return "", errors.New("daemon unavailable")
		}
		return "29.0.0", nil
	}
	return "", nil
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
	if !result.Created || result.Mode != ModeSQLite {
		t.Fatalf("result = %#v", result)
	}
	if _, err := os.Stat(filepath.Join(dir, "storage", "database.sqlite")); err != nil {
		t.Fatal(err)
	}
}

func TestExternalPostgresIsReusedWithoutDocker(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:5432/app_db")
	runner := &fakeRunner{docker: false}
	result, err := Ensure(context.Background(), Options{
		Dir: dir, Database: "postgres", Mode: ModeExternal, Runner: runner,
		Probe: func(context.Context, string, string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Created || result.Mode != ModeExternal || len(runner.calls) != 0 {
		t.Fatalf("existing service should not start a container: %#v calls=%#v", result, runner.calls)
	}
}

func TestExternalPostgresFailureNeverFallsBackToDocker(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:5432/app_db")
	runner := newFakeRunner()
	_, err := Ensure(context.Background(), Options{
		Dir: dir, Database: "postgres", Mode: ModeExternal, Docker: true, Runner: runner,
		Probe: func(context.Context, string, string) error { return errors.New("authentication failed") },
	})
	if err == nil || !strings.Contains(err.Error(), "connection failed") {
		t.Fatalf("error = %v", err)
	}
	for _, call := range runner.calls {
		if len(call) > 1 && call[1] == "run" {
			t.Fatalf("an explicit external DSN must not start a container: %#v", call)
		}
	}
}

func TestResolveExplicitDSNNeverFallsBack(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:5432/app_db")
	t.Setenv("LPS_DATABASE_URL", "postgres://external:secret@db.internal:5432/app_db")
	runner := newFakeRunner()
	_, err := Resolve(context.Background(), Options{
		Dir: dir, Database: "postgres", Docker: true, Runner: runner,
		Probe: func(context.Context, string, string) error {
			return &UnreachableError{Address: "db.internal:5432", Err: errors.New("refused")}
		},
	})
	if err == nil || !strings.Contains(err.Error(), "LPS_DATABASE_URL") {
		t.Fatalf("error = %v", err)
	}
}

func TestResolveGeneratedLocalDSNMayUseContainer(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:59999/app_db")
	runner := newFakeRunner()
	resolution, err := Resolve(context.Background(), Options{
		Dir: dir, Database: "postgres", Docker: true, Runner: runner,
		Probe: func(context.Context, string, string) error {
			return &UnreachableError{Address: "127.0.0.1:59999", Err: errors.New("refused")}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Mode != ModeContainer {
		t.Fatalf("resolution = %#v", resolution)
	}
}

func TestResolveAuthFailureDoesNotFallBack(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:5432/app_db")
	runner := newFakeRunner()
	_, err := Resolve(context.Background(), Options{
		Dir: dir, Database: "postgres", Docker: true, Runner: runner,
		Probe: func(context.Context, string, string) error {
			return errors.New("password authentication failed")
		},
	})
	if err == nil || !strings.Contains(err.Error(), "reachable but rejected") {
		t.Fatalf("error = %v", err)
	}
}

func TestResolveUnreachableWithoutDockerFails(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:59999/app_db")
	_, err := Resolve(context.Background(), Options{
		Dir: dir, Database: "postgres", Docker: true, Runner: &fakeRunner{docker: false},
		Probe: func(context.Context, string, string) error {
			return &UnreachableError{Address: "127.0.0.1:59999", Err: errors.New("refused")}
		},
	})
	if err == nil || !strings.Contains(err.Error(), "Docker is not available") {
		t.Fatalf("error = %v", err)
	}
}

func TestPostgresContainerSeparatesRoles(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:app-secret@127.0.0.1:5432/app_db")
	runner := newFakeRunner()
	runner.dir = dir
	probed := []string{}
	result, err := Ensure(context.Background(), Options{
		Dir: dir, Identifier: "demo-app", Database: "postgres", Mode: ModeContainer, Docker: true,
		Runner: runner, Probe: func(_ context.Context, _, dsn string) error {
			probed = append(probed, dsn)
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Created || result.Mode != ModeContainer {
		t.Fatalf("result = %#v", result)
	}
	var runArgs string
	var journalBeforeRun string
	for _, call := range runner.calls {
		if len(call) > 1 && call[1] == "run" {
			runArgs = strings.Join(call, " ")
		}
		if len(call) > 1 && call[1] == "run" {
			journalBeforeRun = runner.captured["journal-before-run"]
		}
	}
	if runArgs == "" {
		t.Fatal("docker run was not called")
	}
	for _, forbidden := range []string{"POSTGRES_USER=app_user", "app-secret", "POSTGRES_PASSWORD=app-secret"} {
		if strings.Contains(runArgs, forbidden) {
			t.Fatalf("docker run leaks %q: %s", forbidden, runArgs)
		}
	}
	for _, expected := range []string{"--env-file", "--label com.lps.project=", "-p 127.0.0.1:"} {
		if !strings.Contains(runArgs, expected) {
			t.Fatalf("docker run missing %q: %s", expected, runArgs)
		}
	}
	if !strings.Contains(runner.captured["envfile"], "POSTGRES_USER=postgres") {
		t.Fatalf("bootstrap identity is not separate: %s", runner.captured["envfile"])
	}
	var provision string
	for remote, content := range runner.captured {
		if strings.HasSuffix(remote, "lps-provision.sql") {
			provision = content
		}
	}
	for _, expected := range []string{
		`alter role "app_user"`, "nosuperuser", "nobypassrls", "nocreaterole",
		`create database`, `owner to "app_user_migrator"`, "reassign owned by", "alter default privileges",
	} {
		if !strings.Contains(provision, expected) {
			t.Fatalf("provisioning SQL missing %q:\n%s", expected, provision)
		}
	}
	migrateEnv, err := os.ReadFile(filepath.Join(dir, ".lps", "migrate.env"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(migrateEnv), "app_user_migrator") {
		t.Fatalf("migrator DSN missing: %s", migrateEnv)
	}
	info, err := os.Stat(filepath.Join(dir, ".lps", "migrate.env"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("migrate.env mode = %v err=%v", info, err)
	}
	appEnv, _ := os.ReadFile(filepath.Join(dir, ".env"))
	parsed, err := url.Parse(valueOf(string(appEnv), "DATABASE_URL"))
	if err != nil || parsed.User.Username() != "app_user" || parsed.Host == "127.0.0.1:5432" {
		t.Fatalf("app DSN was not rewritten: %s", appEnv)
	}
	var journal Journal
	data, _ := os.ReadFile(filepath.Join(dir, ".lps", "services.json"))
	if err := json.Unmarshal(data, &journal); err != nil {
		t.Fatal(err)
	}
	if journal.Status != "running" || journal.Container == "" {
		t.Fatalf("journal = %#v", journal)
	}
	if strings.Contains(string(data), "secret") {
		t.Fatalf("journal leaked a secret: %s", data)
	}
	psqlArgs := ""
	for _, call := range runner.calls {
		joined := strings.Join(call, " ")
		if strings.Contains(joined, "psql") {
			psqlArgs = joined
		}
	}
	for _, expected := range []string{"-h 127.0.0.1", "PGPASSFILE=/tmp/lps.pgpass", "-w"} {
		if !strings.Contains(psqlArgs, expected) {
			t.Fatalf("psql did not use the protected TCP channel (%q): %s", expected, psqlArgs)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ".lps", "pgpass")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the PostgreSQL password file was not removed: %v", err)
	}
	if !strings.Contains(journalBeforeRun, `"status": "creating"`) {
		t.Fatalf("intent journal was not written before docker run: %s", journalBeforeRun)
	}
	containerEnv, err := os.Stat(filepath.Join(dir, ".lps", "container.env"))
	if err != nil {
		t.Fatalf("the PostgreSQL bootstrap secret was not kept: %v", err)
	}
	if containerEnv.Mode().Perm() != 0o600 {
		t.Fatalf("the PostgreSQL bootstrap secret has mode %v", containerEnv.Mode().Perm())
	}
	if len(probed) == 0 {
		t.Fatal("the application DSN was not probed")
	}
	appHost := result.URL
	if index := strings.Index(appHost, "://"); index >= 0 {
		appHost = appHost[index+3:]
	}
	appHost = appHost[strings.Index(appHost, "@")+1:]
	appHost = appHost[:strings.Index(appHost, "/")]
	if !strings.Contains(probed[len(probed)-1], "@"+appHost+"/") {
		t.Fatalf("the probe used the wrong port: %s (want host %s)", probed[len(probed)-1], appHost)
	}
}

func TestMySQLContainerUsesDefaultsFile(t *testing.T) {
	dir := writeApp(t, "mysql://app_user:app-secret@127.0.0.1:3306/app_db")
	runner := newFakeRunner()
	_, err := Ensure(context.Background(), Options{
		Dir: dir, Identifier: "demo-app", Database: "mysql", Mode: ModeContainer, Docker: true,
		Runner: runner, Probe: func(context.Context, string, string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	var execArgs string
	var provision string
	for _, call := range runner.calls {
		joined := strings.Join(call, " ")
		if strings.Contains(joined, "mysql") && !strings.Contains(joined, "mysql:8.4") {
			execArgs += joined + "\n"
		}
	}
	for remote, content := range runner.captured {
		if strings.HasSuffix(remote, "lps-provision.sql") {
			provision = content
		}
	}
	if strings.Contains(execArgs, "app-secret") || strings.Contains(execArgs, " -p") {
		t.Fatalf("MySQL command leaks the password: %s", execArgs)
	}
	if !strings.Contains(execArgs, "--defaults-extra-file=/tmp/lps-root.cnf") {
		t.Fatalf("MySQL commands do not use the protected defaults file: %s", execArgs)
	}
	for _, expected := range []string{"CREATE USER IF NOT EXISTS", "REVOKE ALL PRIVILEGES", "GRANT SELECT, INSERT, UPDATE, DELETE", "GRANT ALL PRIVILEGES"} {
		if !strings.Contains(provision, expected) {
			t.Fatalf("MySQL provisioning missing %q:\n%s", expected, provision)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ".lps", "container.env")); err != nil {
		t.Fatalf("MySQL root secret file missing: %v", err)
	}
}

func TestMySQLProvisioningScopesTestCopiesToMigrator(t *testing.T) {
	sql := mysqlProvisionSQL("app", "app-secret", "app_migrator", "migrator-secret", "app_demo")
	for _, expected := range []string{
		"GRANT SELECT, INSERT, UPDATE, DELETE ON `app_demo`.* TO `app`@'%';",
		"GRANT ALL PRIVILEGES ON `app\\_demo%`.* TO `app_migrator`@'%';",
	} {
		if !strings.Contains(sql, expected) {
			t.Fatalf("MySQL provisioning missing %q:\n%s", expected, sql)
		}
	}
	if strings.Contains(sql, "`app\\_demo%`.* TO `app`@'%'") {
		t.Fatalf("the runtime role received privileges on test copies:\n%s", sql)
	}
}

func TestMySQLDatabasePatternEscapesWildcards(t *testing.T) {
	if got, want := myDatabasePattern("a_b%c"), "`a\\_b\\%c%`"; got != want {
		t.Fatalf("pattern = %q, want %q", got, want)
	}
}

func TestCorruptServiceJournalIsExplicit(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:5432/app_db")
	if err := os.MkdirAll(filepath.Join(dir, ".lps"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".lps", "services.json"), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	runner := newFakeRunner()
	_, err := Ensure(context.Background(), Options{
		Dir: dir, Database: "postgres", Mode: ModeContainer, Runner: runner,
		Probe: func(context.Context, string, string) error { return nil },
	})
	if err == nil || !strings.Contains(err.Error(), "corrupt") {
		t.Fatalf("error = %v", err)
	}
	for _, call := range runner.calls {
		if len(call) > 1 && call[1] == "run" {
			t.Fatal("a corrupt journal must not be overwritten by a new container")
		}
	}
}

func TestJournalWriteFailureAbortsBeforeDockerRun(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission checks do not apply to root")
	}
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:5432/app_db")
	lps := filepath.Join(dir, ".lps")
	if err := os.MkdirAll(lps, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(lps, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(lps, 0o700) })
	runner := newFakeRunner()
	_, err := Ensure(context.Background(), Options{
		Dir: dir, Database: "postgres", Mode: ModeContainer, Runner: runner,
		Probe: func(context.Context, string, string) error { return nil },
	})
	if err == nil || !strings.Contains(err.Error(), "intent") {
		t.Fatalf("error = %v", err)
	}
	for _, call := range runner.calls {
		if len(call) > 1 && call[1] == "run" {
			t.Fatal("docker run must not start when the journal cannot be written")
		}
	}
}

func TestSameNameDifferentPathsDoNotCollide(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	one := containerName("demo-app", "postgres", projectID(first))
	two := containerName("demo-app", "postgres", projectID(second))
	if one == two {
		t.Fatalf("container names collide: %s", one)
	}
	if len(one) > 63 {
		t.Fatalf("container name is too long: %s", one)
	}
}

func TestReconcileStartsExistingContainer(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:55432/app_db")
	project := projectID(dir)
	name := containerName("demo-app", "postgres", project)
	journal := Journal{Schema: journalSchema, Project: project, Database: "postgres", Container: name, Port: 55432, Image: "postgres:16-alpine", Status: "running"}
	if err := saveJournal(filepath.Join(dir, ".lps", "services.json"), journal); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".lps"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".lps", "container.env"), []byte("POSTGRES_USER=postgres\nPOSTGRES_DB=postgres\nPOSTGRES_PASSWORD=reconcile\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runner := newFakeRunner()
	runner.inspect = func(args []string) (string, error) {
		return "false|" + project + "|true", nil
	}
	result, err := Ensure(context.Background(), Options{
		Dir: dir, Database: "postgres", Mode: ModeContainer, Runner: runner,
		Probe: func(context.Context, string, string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Created {
		t.Fatal("a reconciled container is not newly created")
	}
	started := false
	for _, call := range runner.calls {
		if len(call) > 1 && call[1] == "start" {
			started = true
		}
	}
	if !started {
		t.Fatalf("stopped container was not started: %#v", runner.calls)
	}
}

func valueOf(content, key string) string {
	for _, line := range strings.Split(content, "\n") {
		if prefix := key + "="; strings.HasPrefix(line, prefix) {
			return strings.TrimPrefix(line, prefix)
		}
	}
	return ""
}

func TestLegacyManagedContainerIsNotDuplicated(t *testing.T) {
	dir := writeApp(t, "postgres://app_user:secret@127.0.0.1:5432/app_db")
	runner := newFakeRunner()
	legacy := legacyContainerName("demo-app", "postgres")
	runner.inspect = func(args []string) (string, error) {
		name := args[len(args)-1]
		if name == legacy {
			return "true|", nil
		}
		return "Error: No such object: " + name, errors.New("exit status 1")
	}
	_, err := Ensure(context.Background(), Options{
		Dir: dir, Identifier: "demo-app", Database: "postgres", Mode: ModeContainer, Runner: runner,
		Probe: func(context.Context, string, string) error { return nil },
	})
	if err == nil || !strings.Contains(err.Error(), "legacy") {
		t.Fatalf("error = %v", err)
	}
	for _, call := range runner.calls {
		if len(call) > 1 && call[1] == "run" {
			t.Fatal("a legacy container must not be shadowed by a new one")
		}
	}
}

func TestWriteEnvQuotesValuesWithSpaces(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte("STARTER_ADMIN_NAME=old\nDATABASE_URL=sqlite:x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeEnv(path, map[string]string{"STARTER_ADMIN_NAME": "Rust Admin", "DATABASE_URL": "sqlite:x"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `STARTER_ADMIN_NAME="Rust Admin"`) {
		t.Fatalf("value was not quoted: %s", data)
	}
	values, err := readEnv(path)
	if err != nil || values["STARTER_ADMIN_NAME"] != "Rust Admin" {
		t.Fatalf("round trip = %#v err=%v", values, err)
	}
}

func TestPostgresProvisionSQLUsesThePasswordOnce(t *testing.T) {
	sql := postgresProvisionSQL("app", "secret", "app_migrator", "migsecret", "db")
	if strings.Contains(sql, "'''secret'''") || strings.Contains(sql, "'''migsecret'''") {
		t.Fatalf("the provisioning SQL double-quotes a password:\n%s", sql)
	}
	for _, expected := range []string{"'app'", "'secret'", "'app_migrator'", "'migsecret'"} {
		if !strings.Contains(sql, expected) {
			t.Fatalf("provisioning SQL missing %q", expected)
		}
	}
}
