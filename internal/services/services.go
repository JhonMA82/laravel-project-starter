// Package services provisions only the data services an application selected.
//
// An explicitly configured external server is used as-is and is never replaced
// by a local container. A server managed by LPS runs with a bootstrap identity
// that only creates the database, a migrator identity that owns the schema and
// an application identity with DML rights and no RLS bypass. The journal that
// records managed resources is written before any external effect and its
// secrets never enter it.
package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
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

// Modes describe where the database comes from.
const (
	ModeSQLite    = "sqlite"
	ModeExternal  = "external"
	ModeContainer = "container"
	ModeAuto      = "auto"
)

// Options describes the selected service.
type Options struct {
	Dir        string
	Identifier string
	Database   string
	// Mode is sqlite, external, container or auto. Auto keeps the historical
	// behaviour: reuse a reachable server, otherwise start a container.
	Mode string
	// Docker allows starting a managed container. It is not required when an
	// external server is selected.
	Docker bool
	// Tenant reports whether the application enables tenancy. A PostgreSQL
	// runtime role is refused when it can bypass RLS and tenancy is on.
	Tenant bool
	Runner Runner
	Wait   func(address string) error
	// ReadEnv and WriteEnv exist for tests and for callers that keep the
	// environment in memory.
	ReadEnv  func(path string) (map[string]string, error)
	WriteEnv func(path string, values map[string]string) error
	// Probe validates a DSN. Tests inject it; production uses Probe.
	Probe func(ctx context.Context, database, dsn string) error
}

// Result reports what happened.
type Result struct {
	Database    string            `json:"database"`
	URL         string            `json:"url"`
	Mode        string            `json:"mode"`
	Created     bool              `json:"created"`
	Container   string            `json:"container,omitempty"`
	Detail      string            `json:"detail"`
	Env         map[string]string `json:"-"`
	MigratorURL string            `json:"-"`
}

// Resolution is the decision made before toolchains are planned.
type Resolution struct {
	Mode   string
	Detail string
}

// UnreachableError marks a server that refused TCP, the only failure that may
// fall back to a managed container for a generated local DSN.
type UnreachableError struct {
	Address string
	Err     error
}

func (e *UnreachableError) Error() string {
	return fmt.Sprintf("no server accepts connections at %s: %v", e.Address, e.Err)
}

func (e *UnreachableError) Unwrap() error { return e.Err }

// Resolve decides whether the application uses SQLite, an external server or a
// container. A DSN chosen through LPS_DATABASE_URL is authoritative: it never
// falls back to Docker. Authentication, database and privilege failures are
// reported instead of being masked by a local container.
func Resolve(ctx context.Context, options Options) (Resolution, error) {
	if options.Runner == nil {
		options.Runner = ExecRunner{}
	}
	switch options.Database {
	case "sqlite":
		return Resolution{Mode: ModeSQLite, Detail: "SQLite file"}, nil
	case "postgres", "mysql":
	default:
		return Resolution{}, fmt.Errorf("unsupported database %q", options.Database)
	}
	envPath := filepath.Join(options.Dir, ".env")
	values, err := readEnv(envPath)
	if err != nil {
		return Resolution{}, err
	}
	probe := options.Probe
	if probe == nil {
		probe = Probe
	}
	explicit := os.Getenv("LPS_DATABASE_URL")
	dsn := values["DATABASE_URL"]
	if explicit != "" {
		dsn = explicit
	}
	parsed, err := parseDSN(dsn, options.Database)
	if err != nil {
		return Resolution{}, err
	}
	address := databaseAddress(parsed, options.Database)
	if explicit != "" || !isLoopback(parsed.Hostname()) {
		if err := probe(ctx, options.Database, dsn); err != nil {
			if explicit != "" {
				return Resolution{}, fmt.Errorf("LPS_DATABASE_URL is not usable: %w", err)
			}
			return Resolution{}, fmt.Errorf("the external %s server at %s is not usable: %w. Fix the DSN or start the server; LPS will not provision a local container for a remote host", options.Database, address, err)
		}
		if explicit != "" {
			return Resolution{Mode: ModeExternal, Detail: "using LPS_DATABASE_URL"}, nil
		}
		return Resolution{Mode: ModeExternal, Detail: "using existing external server at " + address}, nil
	}
	if err := probe(ctx, options.Database, dsn); err == nil {
		return Resolution{Mode: ModeExternal, Detail: "using existing local server at " + address}, nil
	} else {
		var unreachable *UnreachableError
		if !errors.As(err, &unreachable) {
			// A reachable server rejected the generated credentials. Replacing it
			// with a container could hide a real external configuration, so fail.
			return Resolution{}, fmt.Errorf("the %s server at %s is reachable but rejected the generated connection: %w. Use LPS_DATABASE_URL for an explicit external server or stop it to let LPS provision one", options.Database, address, err)
		}
	}
	if !options.Docker {
		return Resolution{}, fmt.Errorf("%s at %s is not reachable and container provisioning is disabled; start the server, set LPS_DATABASE_URL, or choose SQLite", options.Database, address)
	}
	if !containerRuntimeAvailable(ctx, options.Runner) {
		return Resolution{}, fmt.Errorf("%s at %s is not reachable and Docker is not available; install and start Docker, set LPS_DATABASE_URL to an existing server, or choose SQLite", options.Database, address)
	}
	return Resolution{Mode: ModeContainer, Detail: "Docker will provision an isolated " + options.Database + " container"}, nil
}

// Ensure makes the selected database available. SQLite is a local file;
// PostgreSQL and MySQL reuse the selected external server or reconcile the
// managed container.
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
	if options.Probe == nil {
		options.Probe = Probe
	}
	envPath := filepath.Join(options.Dir, ".env")
	switch options.Database {
	case "sqlite":
		return ensureSQLite(options, envPath)
	case "postgres", "mysql":
		mode := options.Mode
		if mode == "" || mode == ModeAuto {
			resolution, err := Resolve(ctx, options)
			if err != nil {
				return Result{}, err
			}
			mode = resolution.Mode
		}
		switch mode {
		case ModeExternal:
			return useExternal(ctx, options, envPath)
		case ModeContainer:
			return ensureContainer(ctx, options, envPath)
		default:
			return Result{}, fmt.Errorf("unsupported service mode %q", mode)
		}
	default:
		return Result{}, fmt.Errorf("unsupported database %q", options.Database)
	}
}

func ensureSQLite(options Options, envPath string) (Result, error) {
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
	return Result{Database: "sqlite", Mode: ModeSQLite, URL: values["DATABASE_URL"], Created: created, Detail: "SQLite file ready", Env: values}, nil
}

// useExternal keeps the operator's server untouched. It validates the
// connection with the exact runtime DSN and refuses a privileged runtime role
// when tenancy is enabled.
func useExternal(ctx context.Context, options Options, envPath string) (Result, error) {
	values, err := options.ReadEnv(envPath)
	if err != nil {
		return Result{}, err
	}
	if explicit := os.Getenv("LPS_DATABASE_URL"); explicit != "" {
		values["DATABASE_URL"] = explicit
	}
	dsn := values["DATABASE_URL"]
	if _, err := parseDSN(dsn, options.Database); err != nil {
		return Result{}, err
	}
	if err := options.Probe(ctx, options.Database, dsn); err != nil {
		return Result{}, fmt.Errorf("external %s connection failed: %w", options.Database, err)
	}
	if options.Database == "postgres" && options.Tenant {
		if _, err := CheckPostgresRole(ctx, dsn); err != nil {
			return Result{}, fmt.Errorf("the PostgreSQL runtime role cannot be used for tenancy: %w", err)
		}
	}
	// Persist an explicitly supplied DSN, including the migrator channel, so a
	// later `lps setup` reuses the same identities. Neither value is logged.
	if err := options.WriteEnv(envPath, values); err != nil {
		return Result{}, err
	}
	migrator := os.Getenv("LPS_MIGRATION_DATABASE_URL")
	if migrator != "" {
		if _, err := parseDSN(migrator, options.Database); err != nil {
			return Result{}, fmt.Errorf("LPS_MIGRATION_DATABASE_URL is invalid: %w", err)
		}
		if err := writeEnvFile(filepath.Join(options.Dir, ".lps", "migrate.env"), map[string]string{"DATABASE_URL": migrator}); err != nil {
			return Result{}, fmt.Errorf("save the migration connection: %w", err)
		}
	}
	migratorURL, _ := readEnvValue(filepath.Join(options.Dir, ".lps", "migrate.env"), "DATABASE_URL")
	return Result{
		Database: options.Database, Mode: ModeExternal, URL: dsn,
		Detail: "existing external service is reachable", Env: values, MigratorURL: migratorURL,
	}, nil
}

// ensureContainer reconciles a journaled container or creates one. The intent
// journal is written before `docker run`, so a crash leaves an identifiable
// resource instead of an orphan.
func ensureContainer(ctx context.Context, options Options, envPath string) (Result, error) {
	values, err := options.ReadEnv(envPath)
	if err != nil {
		return Result{}, err
	}
	dsn := values["DATABASE_URL"]
	parsed, err := parseDSN(dsn, options.Database)
	if err != nil {
		return Result{}, err
	}
	project := projectID(options.Dir)
	journalPath := filepath.Join(options.Dir, ".lps", "services.json")
	entry, exists, err := loadJournal(journalPath)
	if err != nil {
		return Result{}, err
	}
	name := containerName(options.Identifier, options.Database, project)
	if exists && entry.Container != "" {
		name = entry.Container
	}
	running, found, err := inspectContainer(ctx, options.Runner, name, project)
	if err != nil {
		return Result{}, err
	}
	if !found {
		if err := refuseLegacyContainer(ctx, options.Runner, options.Identifier, options.Database); err != nil {
			return Result{}, err
		}
	}
	if found {
		if !running {
			if output, err := options.Runner.Run(ctx, options.Dir, "docker", []string{"start", name}); err != nil {
				return Result{}, fmt.Errorf("start the existing %s container: %v: %s", options.Database, err, strings.TrimSpace(output))
			}
		}
		port := entry.Port
		if port == 0 {
			port, err = publishedPort(ctx, options.Runner, name, options.Database)
			if err != nil {
				return Result{}, err
			}
		}
		return finishContainer(ctx, options, envPath, values, parsed, name, port, project, entry.Image, false)
	}
	port, err := freePort()
	if err != nil {
		return Result{}, err
	}
	if exists && entry.Port != 0 && portFree(entry.Port) {
		port = entry.Port
	}
	image, containerPort, volumePath := imageFor(options.Database)
	if exists && entry.Image != "" {
		image = entry.Image
	}
	intent := Journal{
		Schema: journalSchema, Project: project, Database: options.Database,
		Container: name, Port: port, Image: image, Status: "creating",
		AppUser: userFrom(parsed), AppDatabase: databaseFrom(parsed),
	}
	if err := saveJournal(journalPath, intent); err != nil {
		return Result{}, fmt.Errorf("record the service intent before creating it: %w", err)
	}
	bootstrapPassword, err := randomSecret(24)
	if err != nil {
		return Result{}, err
	}
	containerEnv := filepath.Join(options.Dir, ".lps", "container.env")
	migratorPassword, err := migratorSecret(options.Dir)
	if err != nil {
		return Result{}, err
	}
	containerSecrets := map[string]string{
		"POSTGRES_USER": "postgres", "POSTGRES_DB": "postgres", "POSTGRES_PASSWORD": bootstrapPassword,
	}
	if options.Database == "mysql" {
		containerSecrets = map[string]string{
			"MYSQL_ROOT_PASSWORD": bootstrapPassword,
			"MYSQL_DATABASE":      databaseFrom(parsed),
			"MYSQL_USER":          roleName(userFrom(parsed), "migrator"),
			"MYSQL_PASSWORD":      migratorPassword,
		}
	}
	if err := writeEnvFile(containerEnv, containerSecrets); err != nil {
		return Result{}, fmt.Errorf("write the container secrets file: %w", err)
	}
	args := []string{
		"run", "-d", "--name", name,
		"--label", "com.lps.managed=true",
		"--label", "com.lps.project=" + project,
		"--label", "com.lps.database=" + options.Database,
		"--env-file", containerEnv,
		"-p", "127.0.0.1:" + strconv.Itoa(port) + ":" + strconv.Itoa(containerPort),
		"-v", volumeName(project, options.Database) + ":" + volumePath,
		image,
	}
	if output, err := options.Runner.Run(ctx, options.Dir, "docker", args); err != nil {
		_ = saveJournal(journalPath, Journal{Schema: journalSchema, Project: project, Database: options.Database, Container: name, Port: port, Image: image, Status: "failed"})
		return Result{}, fmt.Errorf("start %s container: %v: %s", options.Database, err, strings.TrimSpace(output))
	}
	return finishContainer(ctx, options, envPath, values, parsed, name, port, project, image, true)
}

// finishContainer waits for readiness, applies least-privilege roles, verifies
// the application DSN and persists the journal and environment.
func finishContainer(ctx context.Context, options Options, envPath string, values map[string]string, parsed *url.URL, name string, port int, project, image string, created bool) (Result, error) {
	mysqlConfigRemote := ""
	if options.Database == "mysql" {
		rootConfig, err := mysqlClientConfig(options.Dir)
		if err != nil {
			return Result{}, err
		}
		defer os.Remove(rootConfig)
		mysqlConfigRemote = "/tmp/lps-root.cnf"
		if output, err := options.Runner.Run(ctx, options.Dir, "docker", []string{"cp", rootConfig, name + ":" + mysqlConfigRemote}); err != nil {
			return Result{}, fmt.Errorf("copy the MySQL client configuration: %v: %s", err, strings.TrimSpace(output))
		}
		defer func() {
			_, _ = options.Runner.Run(context.Background(), options.Dir, "docker", []string{"exec", name, "rm", "-f", mysqlConfigRemote})
		}()
	}
	if err := waitDatabase(ctx, options.Runner, options.Dir, name, options.Database, port, mysqlConfigRemote); err != nil {
		return Result{}, err
	}
	// The application DSN must point at the published port before the post-
	// provisioning probe; otherwise it would still dial the original address.
	parsed.Host = "127.0.0.1:" + strconv.Itoa(port)
	appURL := parsed.String()
	migratorURL, err := provisionRoles(ctx, options, name, parsed, port, mysqlConfigRemote)
	if err != nil {
		return Result{}, err
	}
	values["DATABASE_URL"] = appURL
	if err := options.WriteEnv(envPath, values); err != nil {
		return Result{}, err
	}
	if image == "" {
		image = imageForJournal(options.Database)
	}
	journalPath := filepath.Join(options.Dir, ".lps", "services.json")
	journal := Journal{
		Schema: journalSchema, Project: project, Database: options.Database,
		Container: name, Port: port, Image: image, Status: "running",
		AppUser: userFrom(parsed), AppDatabase: databaseFrom(parsed),
	}
	if err := saveJournal(journalPath, journal); err != nil {
		return Result{}, fmt.Errorf("persist the running service: %w", err)
	}
	// Keep the bootstrap credential in .lps/container.env (0600, ignored by
	// Git). A later resume needs it to reconcile the container and rotate the
	// migrator/application roles; it is never loaded by the application.
	return Result{
		Database: options.Database, Mode: ModeContainer, URL: appURL, Created: created,
		Container: name, Detail: "managed container is ready", Env: values, MigratorURL: migratorURL,
	}, nil
}

// provisionRoles creates the migrator and application identities. It is
// idempotent so a resume after a crash converges.
func provisionRoles(ctx context.Context, options Options, container string, app *url.URL, port int, mysqlConfigRemote string) (string, error) {
	migratorPassword, err := migratorSecret(options.Dir)
	if err != nil {
		return "", err
	}
	migratorUser := roleName(userFrom(app), "migrator")
	sql, err := provisionSQL(options.Database, userFrom(app), passwordFrom(app), migratorUser, migratorPassword, databaseFrom(app))
	if err != nil {
		return "", err
	}
	dir := filepath.Join(options.Dir, ".lps")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	sqlPath := filepath.Join(dir, "provision.sql")
	if err := writeFileAtomic(sqlPath, []byte(sql), 0o600); err != nil {
		return "", err
	}
	defer os.Remove(sqlPath)
	remote := "/tmp/lps-provision.sql"
	if output, err := options.Runner.Run(ctx, options.Dir, "docker", []string{"cp", sqlPath, container + ":" + remote}); err != nil {
		return "", fmt.Errorf("copy the provisioning script into the container: %v: %s", err, strings.TrimSpace(output))
	}
	defer func() {
		_, _ = options.Runner.Run(context.Background(), options.Dir, "docker", []string{"exec", container, "rm", "-f", remote})
	}()
	var output string
	if options.Database == "postgres" {
		pgpass, writeErr := postgresClientConfig(options.Dir)
		if writeErr != nil {
			return "", writeErr
		}
		defer os.Remove(pgpass)
		pgpassRemote := "/tmp/lps.pgpass"
		if output, err := options.Runner.Run(ctx, options.Dir, "docker", []string{"cp", pgpass, container + ":" + pgpassRemote}); err != nil {
			return "", fmt.Errorf("copy the PostgreSQL password file: %v: %s", err, strings.TrimSpace(output))
		}
		defer func() {
			_, _ = options.Runner.Run(context.Background(), options.Dir, "docker", []string{"exec", container, "rm", "-f", pgpassRemote})
		}()
		output, err = options.Runner.Run(ctx, options.Dir, "docker", []string{
			"exec", "-e", "PGPASSFILE=" + pgpassRemote, container, "psql",
			"-h", "127.0.0.1", "-U", "postgres", "-d", "postgres", "-w", "-v", "ON_ERROR_STOP=1", "-f", remote,
		})
	} else {
		if mysqlConfigRemote == "" {
			return "", errors.New("the MySQL client configuration is missing")
		}
		// The mysql client treats a bare final argument as a database name.
		// Feed the script through the shell's stdin instead.
		output, err = options.Runner.Run(ctx, options.Dir, "docker", []string{
			"exec", container, "sh", "-c", "mysql --defaults-extra-file=" + mysqlConfigRemote + " -f < " + remote,
		})
	}
	if err != nil {
		return "", fmt.Errorf("apply the %s role provisioning: %v: %s", options.Database, err, redactOutput(output))
	}
	migratorDSN := *app
	migratorDSN.User = url.UserPassword(migratorUser, migratorPassword)
	migratorDSN.Host = "127.0.0.1:" + strconv.Itoa(port)
	if err := writeEnvFile(filepath.Join(options.Dir, ".lps", "migrate.env"), map[string]string{"DATABASE_URL": migratorDSN.String()}); err != nil {
		return "", fmt.Errorf("save the migration connection: %w", err)
	}
	// Verify the exact application DSN before declaring success. A container
	// that starts but rejects the app credentials is a failed provision.
	deadline := time.Now().Add(30 * time.Second)
	var last error
	for time.Now().Before(deadline) {
		if last = options.Probe(ctx, options.Database, app.String()); last == nil {
			return migratorDSN.String(), nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return "", fmt.Errorf("the application DSN was installed but does not connect: %w", last)
}

func imageFor(database string) (image string, port int, volume string) {
	if database == "mysql" {
		return "mysql:8.4", 3306, "/var/lib/mysql"
	}
	return "postgres:16-alpine", 5432, "/var/lib/postgresql/data"
}

func imageForJournal(database string) string {
	image, _, _ := imageFor(database)
	return image
}

func waitDatabase(ctx context.Context, runner Runner, dir, container, database string, port int, mysqlConfigRemote string) error {
	deadline := time.Now().Add(90 * time.Second)
	var last error
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			return err
		}
		var args []string
		if database == "postgres" {
			args = []string{"exec", container, "pg_isready", "-h", "127.0.0.1", "-U", "postgres", "-d", "postgres"}
		} else {
			if mysqlConfigRemote == "" {
				return errors.New("the MySQL client configuration is missing")
			}
			// The image starts a temporary server with networking disabled while
			// it initializes. A socket ping succeeds there, before the root
			// password exists, so wait for the final server over TCP.
			args = []string{"exec", container, "mysqladmin", "--defaults-extra-file=" + mysqlConfigRemote, "--protocol=TCP", "--host=127.0.0.1", "--port=3306", "ping", "--silent"}
		}
		if output, err := runner.Run(ctx, dir, "docker", args); err == nil {
			return nil
		} else {
			last = fmt.Errorf("%v: %s", err, strings.TrimSpace(output))
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("%s container did not become ready at 127.0.0.1:%d: %w", database, port, last)
}

// refuseLegacyContainer detects a container created before the project hash and
// labels existed. Creating a new container beside it would orphan its volume
// and silently abandon the project's data, so the operator must remediate it.
func refuseLegacyContainer(ctx context.Context, runner Runner, identifier, database string) error {
	name := legacyContainerName(identifier, database)
	output, err := runner.Run(ctx, "", "docker", []string{"inspect", "--format", `{{index .Config.Labels "com.lps.managed"}}|{{index .Config.Labels "com.lps.project"}}`, name})
	if err != nil {
		if strings.Contains(strings.ToLower(output), "no such") {
			return nil
		}
		return nil
	}
	parts := strings.Split(strings.TrimSpace(output), "|")
	if len(parts) == 2 && parts[0] == "true" && parts[1] == "" {
		return fmt.Errorf("found the legacy managed container %s without project identity; follow docs/upgrades/postgres-roles.md to migrate its volume and credentials before creating a new one", name)
	}
	return nil
}

func legacyContainerName(identifier, database string) string {
	slug := sanitizeName(identifier)
	if slug == "" {
		slug = "app"
	}
	name := "lps-" + slug + "-" + database
	if len(name) > 63 {
		name = name[:63]
	}
	return strings.TrimRight(name, "-")
}

func inspectContainer(ctx context.Context, runner Runner, name, project string) (running, found bool, err error) {
	format := `{{.State.Running}}|{{index .Config.Labels "com.lps.project"}}|{{index .Config.Labels "com.lps.managed"}}`
	output, runErr := runner.Run(ctx, "", "docker", []string{"inspect", "--format", format, name})
	if runErr != nil {
		trimmed := strings.TrimSpace(output)
		if strings.Contains(strings.ToLower(trimmed), "no such") {
			return false, false, nil
		}
		return false, false, fmt.Errorf("inspect the managed container: %v: %s", runErr, redactOutput(trimmed))
	}
	parts := strings.Split(strings.TrimSpace(output), "|")
	if len(parts) != 3 {
		return false, false, fmt.Errorf("unexpected docker inspect output for %s", name)
	}
	if parts[2] != "true" {
		return false, false, fmt.Errorf("a container named %s exists but is not managed by LPS; refusing to touch it", name)
	}
	if parts[1] != project {
		return false, false, fmt.Errorf("a container named %s exists for another LPS project; refusing to touch it", name)
	}
	return parts[0] == "true", true, nil
}

func publishedPort(ctx context.Context, runner Runner, name, database string) (int, error) {
	port := "5432/tcp"
	if database == "mysql" {
		port = "3306/tcp"
	}
	output, err := runner.Run(ctx, "", "docker", []string{"port", name, port})
	if err != nil {
		return 0, fmt.Errorf("read the published port of %s: %v: %s", name, err, redactOutput(output))
	}
	value := strings.TrimSpace(output)
	if index := strings.LastIndex(value, ":"); index >= 0 {
		value = value[index+1:]
	}
	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		return 0, fmt.Errorf("unexpected published port %q for %s", strings.TrimSpace(output), name)
	}
	return number, nil
}

func containerRuntimeAvailable(ctx context.Context, runner Runner) bool {
	if _, err := runner.LookPath("docker"); err != nil {
		return false
	}
	probe, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := runner.Run(probe, "", "docker", []string{"info", "--format", "{{.ServerVersion}}"})
	return err == nil
}

func migratorSecret(dir string) (string, error) {
	if value, _ := readEnvValue(filepath.Join(dir, ".lps", "migrate.env"), "DATABASE_URL"); value != "" {
		parsed, err := url.Parse(value)
		if err == nil && parsed.User != nil {
			if password, ok := parsed.User.Password(); ok && password != "" {
				return password, nil
			}
		}
	}
	password, err := randomSecret(24)
	if err != nil {
		return "", err
	}
	return password, nil
}

func postgresClientConfig(dir string) (string, error) {
	values, err := readEnv(filepath.Join(dir, ".lps", "container.env"))
	if err != nil {
		return "", err
	}
	password := values["POSTGRES_PASSWORD"]
	if password == "" {
		return "", errors.New("the managed PostgreSQL bootstrap password is missing from .lps/container.env")
	}
	path := filepath.Join(dir, ".lps", "pgpass")
	content := "127.0.0.1:5432:postgres:postgres:" + password + "\n"
	if err := writeFileAtomic(path, []byte(content), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func mysqlClientConfig(dir string) (string, error) {
	values, err := readEnv(filepath.Join(dir, ".lps", "container.env"))
	if err != nil {
		return "", err
	}
	password := values["MYSQL_ROOT_PASSWORD"]
	if password == "" {
		return "", errors.New("the managed MySQL root password is missing from .lps/container.env")
	}
	path := filepath.Join(dir, ".lps", "client.cnf")
	content := "[client]\nuser=root\npassword=" + password + "\n"
	if err := writeFileAtomic(path, []byte(content), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func readEnvValue(path, key string) (string, error) {
	values, err := readEnv(path)
	if err != nil {
		return "", err
	}
	return values[key], nil
}

func parseDSN(dsn, database string) (*url.URL, error) {
	parsed, err := url.Parse(dsn)
	if err != nil || parsed.Host == "" || parsed.Scheme == "" {
		return nil, fmt.Errorf("DATABASE_URL is not a valid %s URL", database)
	}
	if database == "postgres" && parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return nil, fmt.Errorf("DATABASE_URL must use the postgres scheme")
	}
	if database == "mysql" && parsed.Scheme != "mysql" {
		return nil, fmt.Errorf("DATABASE_URL must use the mysql scheme")
	}
	return parsed, nil
}

func databaseAddress(parsed *url.URL, database string) string {
	address := parsed.Host
	if !strings.Contains(address, ":") {
		if database == "postgres" {
			address += ":5432"
		} else {
			address += ":3306"
		}
	}
	return address
}

func isLoopback(host string) bool {
	switch strings.ToLower(host) {
	case "127.0.0.1", "localhost", "::1", "":
		return true
	}
	return false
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

func portFree(port int) bool {
	listener, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		return false
	}
	_ = listener.Close()
	return true
}

func projectID(dir string) string {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		absolute = dir
	}
	sum := sha256.Sum256([]byte(filepath.Clean(absolute)))
	return hex.EncodeToString(sum[:8])
}

func containerName(identifier, database, project string) string {
	slug := sanitizeName(identifier)
	if slug == "" {
		slug = "app"
	}
	suffix := "-" + project[:8] + "-" + database
	max := 63 - len(suffix)
	if len(slug) > max {
		slug = slug[:max]
	}
	return strings.TrimRight("lps-"+slug+suffix, "-")
}

func volumeName(project, database string) string {
	return "lps-" + project[:12] + "-" + database + "-data"
}

func sanitizeName(value string) string {
	value = strings.ToLower(value)
	var builder strings.Builder
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9', char == '-', char == '_', char == '.':
			builder.WriteRune(char)
		default:
			builder.WriteByte('-')
		}
	}
	return strings.Trim(builder.String(), "-.")
}

func roleName(user, suffix string) string {
	limit := 63 - len(suffix) - 1
	if len(user) > limit {
		user = user[:limit]
	}
	return user + "_" + suffix
}

func randomSecret(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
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

func userFrom(dsn *url.URL) string {
	if dsn.User == nil {
		return "app"
	}
	return dsn.User.Username()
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
			lines[index] = key + "=" + quoteEnvValue(value)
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
		lines = append(lines, key+"="+quoteEnvValue(values[key]))
	}
	return writeFileAtomic(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

// quoteEnvValue keeps dotenv values that contain whitespace or comment
// characters from being rewritten as invalid lines. Docker --env-file files do
// not use this helper.
func quoteEnvValue(value string) string {
	if value == "" {
		return ""
	}
	if strings.ContainsAny(value, " \t#\"") {
		return `"` + strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), `"`, `\"`) + `"`
	}
	return value
}

func writeEnvFile(path string, values map[string]string) error {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+"="+quoteEnvValue(values[key]))
	}
	return writeFileAtomic(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

func redactOutput(value string) string {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) > 2000 {
		trimmed = trimmed[len(trimmed)-2000:]
	}
	return trimmed
}

// Journal is the durable record of one managed data service. It never stores
// passwords or DSNs.
type Journal struct {
	Schema      int    `json:"schema"`
	Project     string `json:"project"`
	Database    string `json:"database"`
	Container   string `json:"container,omitempty"`
	Port        int    `json:"port,omitempty"`
	Image       string `json:"image,omitempty"`
	Status      string `json:"status"`
	AppUser     string `json:"appUser,omitempty"`
	AppDatabase string `json:"appDatabase,omitempty"`
	UpdatedAt   string `json:"updatedAt"`
}

const journalSchema = 1

func loadJournal(path string) (Journal, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Journal{}, false, nil
	}
	if err != nil {
		return Journal{}, false, fmt.Errorf("read the service journal: %w", err)
	}
	var entry Journal
	if err := json.Unmarshal(data, &entry); err != nil {
		return Journal{}, false, fmt.Errorf("the service journal %s is corrupt; inspect it and remove it explicitly before retrying: %w", path, err)
	}
	if entry.Schema == 0 {
		return Journal{}, false, fmt.Errorf("the service journal %s was written by an older LPS release; follow docs/upgrades/postgres-roles.md before creating a new container", path)
	}
	if entry.Schema != journalSchema {
		return Journal{}, false, fmt.Errorf("the service journal %s uses unsupported schema %d; migrate or remove it explicitly", path, entry.Schema)
	}
	return entry, true, nil
}

func saveJournal(path string, entry Journal) error {
	entry.Schema = journalSchema
	entry.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(data, '\n'), 0o600)
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".lps-*.tmp")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if err := temp.Chmod(perm); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
