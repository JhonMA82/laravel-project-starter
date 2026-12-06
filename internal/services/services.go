// Package services provisions only the data services an application selected.
// It prefers an existing reachable server, otherwise it starts an isolated
// container and journals what it created. It never deletes user data.
package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Runner executes external commands. Tests inject a fake.
type Runner interface {
	Run(ctx context.Context, dir, name string, args []string) (string, error)
	LookPath(name string) (string, error)
}

// ExecRunner runs real processes.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, dir, name string, args []string) (string, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Dir = dir
	output, err := command.CombinedOutput()
	return string(output), err
}

func (ExecRunner) LookPath(name string) (string, error) { return exec.LookPath(name) }

// Options describes the selected service.
type Options struct {
	Dir        string
	Identifier string
	Database   string
	Docker     bool
	Runner     Runner
	Wait       func(address string) error
	ReadEnv    func(path string) (map[string]string, error)
	WriteEnv   func(path string, values map[string]string) error
}

// Result reports what happened.
type Result struct {
	Database  string            `json:"database"`
	URL       string            `json:"url"`
	Created   bool              `json:"created"`
	Container string            `json:"container,omitempty"`
	Detail    string            `json:"detail"`
	Env       map[string]string `json:"-"`
}

// Ensure makes the selected database available. SQLite is a local file;
// PostgreSQL and MySQL reuse a reachable server or start a pinned container.
func Ensure(ctx context.Context, options Options) (Result, error) {
	if options.Runner == nil {
		options.Runner = ExecRunner{}
	}
	if options.Wait == nil {
		options.Wait = waitTCP
	}
	if options.ReadEnv == nil {
		options.ReadEnv = readEnv
	}
	if options.WriteEnv == nil {
		options.WriteEnv = writeEnv
	}
	envPath := filepath.Join(options.Dir, ".env")
	switch options.Database {
	case "sqlite":
		values, err := options.ReadEnv(envPath)
		if err != nil {
			return Result{}, err
		}
		path := sqlitePath(values["DATABASE_URL"])
		if path == "" {
			return Result{}, errors.New("DATABASE_URL does not name a SQLite file")
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(options.Dir, path)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return Result{}, err
		}
		file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			return Result{}, err
		}
		info, _ := file.Stat()
		created := info != nil && info.Size() == 0
		file.Close()
		return Result{Database: "sqlite", URL: values["DATABASE_URL"], Created: created, Detail: "SQLite file ready", Env: values}, nil
	case "postgres", "mysql":
		return ensureServer(ctx, options, envPath)
	default:
		return Result{}, fmt.Errorf("unsupported database %q", options.Database)
	}
}

func ensureServer(ctx context.Context, options Options, envPath string) (Result, error) {
	values, err := options.ReadEnv(envPath)
	if err != nil {
		return Result{}, err
	}
	// An explicitly authorized existing server wins over provisioning.
	if explicit := os.Getenv("LPS_DATABASE_URL"); explicit != "" {
		values["DATABASE_URL"] = explicit
		if err := options.WriteEnv(envPath, values); err != nil {
			return Result{}, err
		}
	}
	dsn := values["DATABASE_URL"]
	if dsn == "" {
		return Result{}, errors.New(".env has no DATABASE_URL")
	}
	parsed, err := url.Parse(dsn)
	if err != nil || parsed.Host == "" {
		return Result{}, fmt.Errorf("DATABASE_URL is not a valid %s URL", options.Database)
	}
	address := parsed.Host
	if !strings.Contains(address, ":") {
		if options.Database == "postgres" {
			address += ":5432"
		} else {
			address += ":3306"
		}
	}
	if err := options.Wait(address); err == nil {
		return Result{Database: options.Database, URL: dsn, Detail: "existing service is reachable", Env: values}, nil
	}
	if !options.Docker {
		return Result{}, fmt.Errorf("%s at %s is not reachable; start it or rerun with Docker enabled", options.Database, address)
	}
	if _, err := options.Runner.LookPath("docker"); err != nil {
		return Result{}, fmt.Errorf("Docker is required to provision %s but was not found on PATH", options.Database)
	}
	port, err := freePort()
	if err != nil {
		return Result{}, err
	}
	name := containerName(options.Identifier, options.Database)
	image := "postgres:16-alpine"
	containerPort := 5432
	envArgs := []string{
		"-e", "POSTGRES_USER=" + userFrom(dsn),
		"-e", "POSTGRES_PASSWORD=" + passwordFrom(parsed),
		"-e", "POSTGRES_DB=" + databaseFrom(parsed),
	}
	volume := "/var/lib/postgresql/data"
	if options.Database == "mysql" {
		image = "mysql:8.4"
		containerPort = 3306
		envArgs = []string{
			"-e", "MYSQL_USER=" + userFrom(dsn),
			"-e", "MYSQL_PASSWORD=" + passwordFrom(parsed),
			"-e", "MYSQL_DATABASE=" + databaseFrom(parsed),
			"-e", "MYSQL_RANDOM_ROOT_PASSWORD=yes",
		}
		volume = "/var/lib/mysql"
	}
	args := []string{
		"run", "-d", "--name", name,
		"--label", "com.lps.managed=true",
		"-p", "127.0.0.1:" + strconv.Itoa(port) + ":" + strconv.Itoa(containerPort),
	}
	args = append(args, envArgs...)
	args = append(args, "-v", name+"-data:"+volume, image)
	if output, err := options.Runner.Run(ctx, options.Dir, "docker", args); err != nil {
		return Result{}, fmt.Errorf("start %s container: %v: %s", options.Database, err, strings.TrimSpace(output))
	}
	newAddress := "127.0.0.1:" + strconv.Itoa(port)
	if err := waitUntil(ctx, options.Wait, newAddress, 60*time.Second); err != nil {
		return Result{}, fmt.Errorf("%s container did not become ready at %s: %w", options.Database, newAddress, err)
	}
	if options.Database == "mysql" {
		if err := waitMySQL(ctx, options.Runner, options.Dir, name, userFrom(dsn), passwordFrom(parsed), databaseFrom(parsed)); err != nil {
			return Result{}, fmt.Errorf("mysql container did not accept queries: %w", err)
		}
	}
	parsed.Host = newAddress
	values["DATABASE_URL"] = parsed.String()
	if err := options.WriteEnv(envPath, values); err != nil {
		return Result{}, err
	}
	journal := map[string]any{
		"database": options.Database, "container": name, "port": port,
		"image": image, "createdAt": time.Now().UTC().Format(time.RFC3339),
	}
	journalPath := filepath.Join(options.Dir, ".lps", "services.json")
	if err := os.MkdirAll(filepath.Dir(journalPath), 0o755); err == nil {
		if data, err := json.MarshalIndent(journal, "", "  "); err == nil {
			_ = os.WriteFile(journalPath, append(data, '\n'), 0o644)
		}
	}
	return Result{Database: options.Database, URL: parsed.String(), Created: true, Container: name, Detail: "isolated container started", Env: values}, nil
}

func waitUntil(ctx context.Context, wait func(string) error, address string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var last error
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if last = wait(address); last == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	if last == nil {
		last = errors.New("timeout")
	}
	return last
}

// waitMySQL waits until the container accepts an authenticated query for the
// application's database. An open port alone is not readiness: MySQL accepts
// TCP before the entrypoint has created the user and database.
func waitMySQL(ctx context.Context, runner Runner, dir, container, user, password, database string) error {
	deadline := time.Now().Add(60 * time.Second)
	var last error
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			return err
		}
		output, err := runner.Run(ctx, dir, "docker", []string{
			"exec", container, "mysql", "--protocol=tcp", "-h", "127.0.0.1",
			"-u", user, "-p" + password, "-e", "select 1", database,
		})
		if err == nil {
			return nil
		}
		last = fmt.Errorf("%v: %s", err, strings.TrimSpace(output))
		time.Sleep(500 * time.Millisecond)
	}
	return last
}

func waitTCP(address string) error {
	connection, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		return err
	}
	return connection.Close()
}

func freePort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

func containerName(identifier, database string) string {
	name := "lps-" + strings.ReplaceAll(identifier, "_", "-") + "-" + database
	name = strings.ToLower(name)
	if len(name) > 63 {
		name = name[:63]
	}
	return strings.TrimRight(name, "-")
}

func sqlitePath(dsn string) string {
	for _, prefix := range []string{"sqlite://", "sqlite:"} {
		if strings.HasPrefix(dsn, prefix) {
			value := strings.TrimPrefix(dsn, prefix)
			value = strings.TrimPrefix(value, "/")
			if index := strings.Index(value, "?"); index >= 0 {
				value = value[:index]
			}
			return value
		}
	}
	return ""
}

func userFrom(dsn string) string {
	parsed, err := url.Parse(dsn)
	if err != nil || parsed.User == nil {
		return "app"
	}
	return parsed.User.Username()
}

func passwordFrom(parsed *url.URL) string {
	if parsed.User == nil {
		return ""
	}
	password, _ := parsed.User.Password()
	return password
}

func databaseFrom(parsed *url.URL) string {
	return strings.TrimPrefix(parsed.Path, "/")
}

func readEnv(path string) (map[string]string, error) {
	values := map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"`)
	}
	return values, nil
}

func writeEnv(path string, values map[string]string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, _, found := strings.Cut(trimmed, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		if value, ok := values[key]; ok {
			lines[index] = key + "=" + value
			seen[key] = true
		}
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		if !seen[key] {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		lines = append(lines, key+"="+values[key])
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}
