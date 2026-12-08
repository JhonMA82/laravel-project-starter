package upgrade

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"github.com/JhonMA82/laravel-project-starter/internal/compose"
)

// TableCount is one table whose rows have no organization yet.
type TableCount struct {
	Table string `json:"table"`
	Count int64  `json:"count"`
}

// DataInventory lists the rows that enabling tenancy would leave orphaned.
type DataInventory struct {
	Database string       `json:"database"`
	Tables   []TableCount `json:"tables"`
	Total    int64        `json:"total"`
}

// dataInspector is replaceable in tests so the planner does not need a live server.
var dataInspector = inspectTenancyData

var identifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// inspectTenancyData reads the generated application's .env and counts rows
// whose tenancy column is still zero. A missing SQLite file or an unset
// DATABASE_URL means there is no data yet.
func inspectTenancyData(ctx context.Context, dir string, manifest compose.Manifest, storageInventory string) (*DataInventory, error) {
	values, err := readEnvFile(filepath.Join(dir, ".env"))
	if err != nil {
		return nil, err
	}
	database := values["DB_CONNECTION"]
	if database == "" {
		database = manifest.Database
	}
	dsn := values["DATABASE_URL"]
	if dsn == "" {
		return finishInventory(ctx, dir, manifest, &DataInventory{Database: database}, storageInventory)
	}
	driver, dsn, path, err := databaseConnection(database, dsn, dir)
	if err != nil {
		return nil, err
	}
	if driver == "sqlite" {
		if _, statErr := os.Stat(path); os.IsNotExist(statErr) {
			return finishInventory(ctx, dir, manifest, &DataInventory{Database: "sqlite"}, storageInventory)
		}
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	column := "scope_id"
	if manifest.Backend == "laravel-go" {
		column = "organization_id"
	}
	tables, err := tenancyTables(ctx, db, driver, column)
	if err != nil {
		return nil, err
	}
	inventory := &DataInventory{Database: database}
	for _, table := range tables {
		if table == "audit_events" {
			continue
		}
		count, err := zeroRows(ctx, db, driver, table, column)
		if err != nil {
			return nil, fmt.Errorf("count unowned rows in %s: %w", table, err)
		}
		if count > 0 {
			inventory.Tables = append(inventory.Tables, TableCount{Table: table, Count: count})
			inventory.Total += count
		}
	}
	return finishInventory(ctx, dir, manifest, inventory, storageInventory)
}

type storageInventoryFile struct {
	Disk          string    `json:"disk"`
	Prefix        string    `json:"prefix"`
	Complete      bool      `json:"complete"`
	GeneratedAt   string    `json:"generated_at,omitempty"`
	GeneratedUnix int64     `json:"generated_at_unix,omitempty"`
	Objects       *[]string `json:"objects,omitempty"`
	Unowned       []struct {
		Key   string `json:"key"`
		Bytes int64  `json:"bytes,omitempty"`
	} `json:"unowned"`
	Missing []string `json:"missing"`
}

// storageInventoryMaxAge bounds how old a reviewed inspection may be. A
// listing produced before the last write cannot certify the current bucket.
const storageInventoryMaxAge = 24 * time.Hour

// mergeStorageInventory adds the reviewed S3 objects that have no owner and
// the document rows whose object is missing. It never lists a bucket itself
// and never chooses an owner: an operator produces the file with a read-only,
// prefix-scoped credential.
func mergeStorageInventory(inventory *DataInventory, path string) (*DataInventory, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the S3 inventory %s: %w", path, err)
	}
	var listing storageInventoryFile
	if err := json.Unmarshal(data, &listing); err != nil {
		return nil, fmt.Errorf("the S3 inventory %s is not valid JSON: %w", path, err)
	}
	return mergeStorageInventoryData(inventory, listing, nil, false)
}

// mergeStorageInventoryData validates the shared contract. When certifiedOwned
// is supplied, the object list is mandatory and both discrepancies are
// recomputed from the authoritative document keys: rows hidden by RLS cannot
// shrink the missing set.
func mergeStorageInventoryData(inventory *DataInventory, listing storageInventoryFile, certifiedOwned []string, certified bool) (*DataInventory, error) {
	prefix, listedUnowned, listedMissing, err := validateStorageInventory(listing, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	unowned := listedUnowned
	missing := listedMissing
	if certified {
		if listing.Objects == nil {
			return nil, errors.New("the application inventory did not include the complete object list; update the generated app or pass a reviewed --storage-inventory")
		}
		objects := *listing.Objects
		if err := validateStorageKeys("objects", objects, prefix); err != nil {
			return nil, err
		}
		present := make(map[string]bool, len(objects))
		for _, key := range objects {
			if present[key] {
				return nil, fmt.Errorf("the S3 inventory lists object %q more than once", key)
			}
			present[key] = true
		}
		owned := make(map[string]bool, len(certifiedOwned))
		for _, key := range certifiedOwned {
			owned[key] = true
		}
		unowned = unowned[:0]
		for _, key := range objects {
			if !owned[key] {
				unowned = append(unowned, key)
			}
		}
		missing = missing[:0]
		for key := range owned {
			if !present[key] {
				missing = append(missing, key)
			}
		}
		sort.Strings(unowned)
		sort.Strings(missing)
		// The app's own lists are advisory under RLS; they must at least be
		// subsets of the authoritative sets, never contradictory.
		for _, key := range listedUnowned {
			if !present[key] {
				return nil, fmt.Errorf("the application inventory reports unowned object %q that it did not list as present", key)
			}
		}
		for _, key := range listedMissing {
			if present[key] {
				return nil, fmt.Errorf("the application inventory reports missing object %q that it also listed as present", key)
			}
		}
	}
	label := "s3 objects"
	missingLabel := "s3 document records missing"
	if prefix != "" {
		label += " " + prefix
		missingLabel += " " + prefix
	}
	if len(unowned) > 0 {
		inventory.Tables = append(inventory.Tables, TableCount{Table: label, Count: int64(len(unowned))})
		inventory.Total += int64(len(unowned))
	}
	if len(missing) > 0 {
		inventory.Tables = append(inventory.Tables, TableCount{Table: missingLabel, Count: int64(len(missing))})
		inventory.Total += int64(len(missing))
	}
	return inventory, nil
}

// validateStorageInventory enforces the shared contract before either the app
// or a reviewed file can prove an empty bucket. An absent complete flag or an
// old timestamp asks for regeneration instead of guessing.
func validateStorageInventory(listing storageInventoryFile, now time.Time) (string, []string, []string, error) {
	if listing.Disk != "s3" {
		return "", nil, nil, fmt.Errorf("the S3 inventory declares disk %q; expected s3", listing.Disk)
	}
	if !listing.Complete {
		return "", nil, nil, errors.New(`the S3 inventory does not certify a complete inspection; regenerate it with "complete": true using the application command or scripts/s3-inventory.sh`)
	}
	generated, err := storageInventoryTime(listing)
	if err != nil {
		return "", nil, nil, err
	}
	if generated.After(now.Add(5 * time.Minute)) {
		return "", nil, nil, errors.New("the S3 inventory was generated in the future; regenerate it")
	}
	if now.Sub(generated) > storageInventoryMaxAge {
		return "", nil, nil, fmt.Errorf("the S3 inventory is older than %s; regenerate it", storageInventoryMaxAge)
	}
	prefix, err := normalizeStoragePrefix(listing.Prefix)
	if err != nil {
		return "", nil, nil, err
	}
	unowned := make([]string, 0, len(listing.Unowned))
	for _, object := range listing.Unowned {
		unowned = append(unowned, object.Key)
	}
	if err := validateStorageKeys("unowned", unowned, prefix); err != nil {
		return "", nil, nil, err
	}
	if err := validateStorageKeys("missing", listing.Missing, prefix); err != nil {
		return "", nil, nil, err
	}
	listed := make(map[string]string, len(unowned)+len(listing.Missing))
	for _, key := range unowned {
		if previous, ok := listed[key]; ok {
			return "", nil, nil, fmt.Errorf("the S3 inventory lists %q as both %s and unowned", key, previous)
		}
		listed[key] = "unowned"
	}
	for _, key := range listing.Missing {
		if previous, ok := listed[key]; ok {
			return "", nil, nil, fmt.Errorf("the S3 inventory lists %q as both %s and missing", key, previous)
		}
		listed[key] = "missing"
	}
	return prefix, unowned, listing.Missing, nil
}

func storageInventoryTime(listing storageInventoryFile) (time.Time, error) {
	if listing.GeneratedAt != "" {
		parsed, err := time.Parse(time.RFC3339, listing.GeneratedAt)
		if err != nil {
			return time.Time{}, fmt.Errorf("the S3 inventory generated_at is not RFC3339: %w", err)
		}
		return parsed.UTC(), nil
	}
	if listing.GeneratedUnix > 0 {
		return time.Unix(listing.GeneratedUnix, 0).UTC(), nil
	}
	return time.Time{}, errors.New("the S3 inventory has no generated_at or generated_at_unix; regenerate it")
}

func normalizeStoragePrefix(prefix string) (string, error) {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return "", nil
	}
	prefix = strings.TrimSuffix(prefix, "/") + "/"
	if !strings.HasSuffix(prefix, "scopes/0/") {
		return "", fmt.Errorf("the S3 inventory prefix %q does not cover the scopes/0 private storage this activation migrates; use a whole-disk inventory or a prefix ending in scopes/0/", prefix)
	}
	return prefix, nil
}

func validateStorageKeys(kind string, keys []string, prefix string) error {
	seen := make(map[string]bool, len(keys))
	for _, key := range keys {
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("the S3 inventory has a %s object with an empty key", kind)
		}
		if strings.TrimSpace(key) != key || strings.HasPrefix(key, "/") {
			return fmt.Errorf("the S3 inventory has an invalid %s key %q", kind, key)
		}
		if prefix != "" && !strings.HasPrefix(key, prefix) {
			return fmt.Errorf("the S3 inventory has a %s key %q outside prefix %q", kind, key, prefix)
		}
		if seen[key] {
			return fmt.Errorf("the S3 inventory lists %s key %q more than once", kind, key)
		}
		seen[key] = true
	}
	return nil
}

// migratorDocumentKeys reads every document key through the migrator
// connection kept outside .env. The runtime role is subject to RLS; using it
// here would hide rows and undercount missing objects. SQLite has no RLS, so
// the app's own query is authoritative there.
func migratorDocumentKeys(ctx context.Context, dir string, manifest compose.Manifest) ([]string, bool, error) {
	if manifest.Database == "sqlite" {
		return nil, false, nil
	}
	values, err := readEnvFile(filepath.Join(dir, ".lps", "migrate.env"))
	if err != nil {
		return nil, false, fmt.Errorf("the S3 preflight needs the migrator connection to certify every document row: %w; run `lps setup` or pass a reviewed --storage-inventory", err)
	}
	dsn := values["DATABASE_URL"]
	if dsn == "" {
		return nil, false, errors.New("the migrator connection is empty; run `lps setup` or pass a reviewed --storage-inventory")
	}
	driver, source, _, err := databaseConnection(manifest.Database, dsn, dir)
	if err != nil {
		return nil, false, err
	}
	db, err := sql.Open(driver, source)
	if err != nil {
		return nil, false, err
	}
	defer db.Close()
	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	column := "object_key"
	if manifest.Backend == "laravel-go" {
		column = "path"
	}
	rows, err := db.QueryContext(queryCtx, "select "+column+" from starter_documents order by "+column)
	if err != nil {
		return nil, false, fmt.Errorf("read the document keys with the migrator connection: %w", err)
	}
	defer rows.Close()
	keys := []string{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, false, err
		}
		if strings.TrimSpace(key) == "" {
			return nil, false, errors.New("starter_documents contains an empty storage key; repair the row before enabling tenancy")
		}
		keys = append(keys, key)
	}
	return keys, true, rows.Err()
}

// appStorageInventory asks the generated application to list its own
// configured disk. Reusing the app's storage driver keeps credentials,
// path-style settings and pagination in the framework instead of the CLI.
func appStorageInventory(ctx context.Context, dir string, manifest compose.Manifest) (storageInventoryFile, error) {
	var command string
	var args []string
	switch manifest.Backend {
	case "laravel-go":
		command, args = "go", []string{"run", ".", "starter:storage:inventory"}
	case "laravel-rust":
		command, args = "cargo", []string{"run", "--locked", "--", "starter:storage:inventory"}
	default:
		return storageInventoryFile{}, fmt.Errorf("no storage inventory command for backend %q", manifest.Backend)
	}
	runCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	child := exec.CommandContext(runCtx, command, args...)
	child.Dir = dir
	child.Env = os.Environ()
	var stderr bytes.Buffer
	child.Stderr = &stderr
	output, err := child.Output()
	if err != nil {
		detail := strings.TrimSpace(stderr.String())
		if len(detail) > 2000 {
			detail = detail[len(detail)-2000:]
		}
		return storageInventoryFile{}, fmt.Errorf("%s %s: %w: %s", command, strings.Join(args, " "), err, detail)
	}
	line := lastJSONLine(string(output))
	if line == "" {
		return storageInventoryFile{}, errors.New("the application inventory printed no JSON")
	}
	var listing storageInventoryFile
	if err := json.Unmarshal([]byte(line), &listing); err != nil {
		return storageInventoryFile{}, fmt.Errorf("parse the application inventory: %w", err)
	}
	return listing, nil
}

func lastJSONLine(output string) string {
	lines := strings.Split(output, "\n")
	for index := len(lines) - 1; index >= 0; index-- {
		line := strings.TrimSpace(lines[index])
		if strings.HasPrefix(line, "{") && json.Valid([]byte(line)) {
			return line
		}
	}
	return ""
}

func readEnvFile(path string) (map[string]string, error) {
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
		key, value, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
	}
	return values, nil
}

func databaseConnection(database, dsn, dir string) (driver, source, path string, err error) {
	switch database {
	case "sqlite":
		path = strings.TrimPrefix(dsn, "sqlite://")
		path = strings.TrimPrefix(path, "sqlite:")
		if before, _, ok := strings.Cut(path, "?"); ok {
			path = before
		}
		if path == "" {
			return "", "", "", fmt.Errorf("empty SQLite path")
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, filepath.FromSlash(path))
		}
		return "sqlite", path, path, nil
	case "postgres":
		return "pgx", dsn, "", nil
	case "mysql":
		parsed, parseErr := url.Parse(dsn)
		if parseErr != nil {
			return "", "", "", parseErr
		}
		if parsed.Host != "" {
			user := ""
			if parsed.User != nil {
				user = parsed.User.Username()
				if password, ok := parsed.User.Password(); ok {
					user += ":" + password
				}
			}
			host := parsed.Host
			if parsed.Port() == "" {
				host += ":3306"
			}
			query := parsed.RawQuery
			if !strings.Contains(query, "parseTime=") {
				if query != "" {
					query += "&"
				}
				query += "parseTime=true"
			}
			return "mysql", fmt.Sprintf("%s@tcp(%s)/%s?%s", user, host, strings.TrimPrefix(parsed.Path, "/"), query), "", nil
		}
		return "mysql", dsn, "", nil
	default:
		return "", "", "", fmt.Errorf("unknown database %q", database)
	}
}

func tenancyTables(ctx context.Context, db *sql.DB, driver, column string) ([]string, error) {
	var query string
	switch driver {
	case "pgx":
		query = "select table_name from information_schema.columns where table_schema = 'public' and column_name = $1 order by table_name"
	case "mysql":
		query = "select table_name from information_schema.columns where table_schema = database() and column_name = ? order by table_name"
	case "sqlite":
		query = "select name from sqlite_master where type = 'table' and name not like 'sqlite_%' order by name"
	}
	rows, err := db.QueryContext(ctx, query, columnOrValue(driver, column)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tables := make([]string, 0, 16)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		if driver == "sqlite" {
			has, err := sqliteHasColumn(ctx, db, name, column)
			if err != nil {
				return nil, err
			}
			if !has {
				continue
			}
		}
		if !identifier.MatchString(name) {
			continue
		}
		tables = append(tables, name)
	}
	return tables, rows.Err()
}

func columnOrValue(driver, column string) []any {
	if driver == "sqlite" {
		return nil
	}
	return []any{column}
}

func sqliteHasColumn(ctx context.Context, db *sql.DB, table, column string) (bool, error) {
	if !identifier.MatchString(table) {
		return false, nil
	}
	rows, err := db.QueryContext(ctx, fmt.Sprintf("pragma table_info(%q)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return false, err
	}
	values := make([]any, len(columns))
	pointers := make([]any, len(columns))
	for i := range values {
		pointers[i] = &values[i]
	}
	for rows.Next() {
		if err := rows.Scan(pointers...); err != nil {
			return false, err
		}
		for i, name := range columns {
			if name == "name" && fmt.Sprint(values[i]) == column {
				return true, nil
			}
		}
	}
	return false, rows.Err()
}

func zeroRows(ctx context.Context, db *sql.DB, driver, table, column string) (int64, error) {
	if !identifier.MatchString(table) || !identifier.MatchString(column) {
		return 0, fmt.Errorf("invalid identifier %q", table)
	}
	quoted := `"` + table + `"`
	if driver == "mysql" {
		quoted = "`" + table + "`"
	}
	query := fmt.Sprintf("select count(*) from %s where coalesce(%s, 0) = 0", quoted, `"`+column+`"`)
	if driver == "mysql" {
		query = fmt.Sprintf("select count(*) from %s where coalesce(%s, 0) = 0", quoted, "`"+column+"`")
	}
	var count int64
	err := db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

// finishInventory adds private objects that a tenant switch would orphan. The
// configured disk decides where to look: local files under scopes/0, or the
// S3 prefix. A disk this preflight cannot inspect fails closed instead of
// being treated as empty.
func finishInventory(ctx context.Context, dir string, manifest compose.Manifest, inventory *DataInventory, storageInventory string) (*DataInventory, error) {
	values, err := readEnvFile(filepath.Join(dir, ".env"))
	if err != nil {
		return nil, err
	}
	disk := strings.ToLower(strings.TrimSpace(values["FILESYSTEM_DISK"]))
	if disk == "" {
		disk = "local"
	}
	switch disk {
	case "local":
		if manifest.Backend != "laravel-rust" {
			// Go documents are row-scoped; the S3 path below is shared by both
			// backends because the app owns the disk listing.
			return inventory, nil
		}
	case "s3":
		if storageInventory != "" {
			return mergeStorageInventory(inventory, storageInventory)
		}
		listing, err := appStorageInventory(ctx, dir, manifest)
		if err != nil {
			return nil, fmt.Errorf("the application could not inventory its S3 disk; tenancy activation is blocked: %w. Install the app dependencies, keep the S3 credentials in .env reachable, or pass a reviewed --storage-inventory <file>", err)
		}
		owned, certified, err := migratorDocumentKeys(ctx, dir, manifest)
		if err != nil {
			return nil, err
		}
		return mergeStorageInventoryData(inventory, listing, owned, certified)
	default:
		return nil, fmt.Errorf("private storage uses the %q disk, which this preflight cannot inspect; verify its objects or switch to a supported disk before enabling tenancy", disk)
	}
	root := filepath.Join(dir, "storage", "app", "private", "scopes", "0")
	var files int64
	if err := filepath.WalkDir(root, func(_ string, entry os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !entry.IsDir() {
			files++
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("inspect private storage: %w", err)
	}
	if files > 0 {
		inventory.Tables = append(inventory.Tables, TableCount{Table: "storage scopes/0 files", Count: files})
		inventory.Total += files
	}
	return inventory, nil
}
