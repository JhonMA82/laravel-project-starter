// Package compose turns a catalog resolution into a deterministic file plan and
// publishes it atomically. It never mutates an existing target.
package compose

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
)

// File is one file the plan will create.
type File struct {
	Source string `json:"source"`
	Path   string `json:"path"`
	Mode   uint32 `json:"mode"`
	Size   int64  `json:"size"`
	Hash   string `json:"hash,omitempty"`
}

// Patch is one typed mutation applied after copying.
type Patch struct {
	Kind   string            `json:"kind"`
	Path   string            `json:"path"`
	Values map[string]string `json:"values,omitempty"`
	Note   string            `json:"note,omitempty"`
}

// Manifest is written to starter.json. It contains no secrets.
type Manifest struct {
	Schema           int               `json:"schema"`
	StarterVersion   string            `json:"starter_version"`
	Backend          string            `json:"backend"`
	FrameworkVersion string            `json:"framework_version"`
	Template         string            `json:"template"`
	TemplateVersion  string            `json:"template_version"`
	Profile          string            `json:"profile"`
	Capabilities     []string          `json:"capabilities"`
	Database         string            `json:"database"`
	Locale           string            `json:"locale"`
	Theme            string            `json:"theme"`
	Storage          string            `json:"storage"`
	Tenancy          bool              `json:"tenancy"`
	ManagedFiles     map[string]string `json:"managed_files"`
	Provenance       map[string]string `json:"provenance"`
}

// SecretRef names a value that only exists after Apply. Plans and JSON never
// carry the value itself, so a preview, log or CI artifact cannot leak it.
type SecretRef struct {
	Key  string `json:"key"`
	Kind string `json:"kind"`
}

// Plan is the complete, previewable result of composition.
type Plan struct {
	Resolution catalog.Resolution `json:"resolution"`
	Files      []File             `json:"files"`
	Patches    []Patch            `json:"patches"`
	Env        map[string]string  `json:"env"`     // public values only
	Secrets    []SecretRef        `json:"secrets"` // key names only, never values
	Manifest   Manifest           `json:"manifest"`
	Steps      []string           `json:"steps"`
	Warnings   []string           `json:"warnings,omitempty"`
	Target     string             `json:"target"`
}

// Result is the observable outcome of Apply.
type Result struct {
	Target    string `json:"target"`
	Files     int    `json:"files"`
	Manifest  string `json:"manifest"`
	EnvPath   string `json:"env"`
	Published bool   `json:"published"`
}

// Build creates a plan without writing anything.
func Build(res catalog.Resolution, starterVersion string) (*Plan, error) {
	normalized := res.Request
	root := catalog.TemplateRoot(normalized.Backend, res.Tree)
	base := assets.FS

	files := map[string]File{}
	if res.Template.ID == "studio-admin" {
		shared, err := collect(base, "templates/_shared/studio", res, normalized)
		if err != nil {
			return nil, err
		}
		for path, file := range shared {
			files[path] = file
		}
	}
	own, err := collect(base, root, res, normalized)
	if err != nil {
		return nil, err
	}
	for path, file := range own {
		files[path] = file
	}
	if normalized.Examples && normalized.Template == "studio-admin" {
		extra, err := collect(base, "profiles/examples", res, normalized)
		if err != nil {
			return nil, err
		}
		for p, f := range extra {
			if _, exists := files[p]; !exists {
				files[p] = f
			}
		}
	}
	patches, err := plannedPatches(res, normalized, starterVersion, files)
	if err != nil {
		return nil, err
	}
	target := normalized.Target
	if target == "" {
		target = normalized.Identifier
	}
	env, secrets, err := buildEnv(res, normalized)
	if err != nil {
		return nil, err
	}
	manifest := Manifest{
		Schema:           1,
		StarterVersion:   starterVersion,
		Backend:          normalized.Backend,
		FrameworkVersion: res.Framework.Version,
		Template:         res.Template.ID,
		TemplateVersion:  res.Template.Version,
		Profile:          normalized.Profile,
		Capabilities:     res.Capabilities,
		Database:         normalized.Database,
		Locale:           normalized.Locale,
		Theme:            normalized.Theme,
		Storage:          normalized.Storage,
		Tenancy:          res.Tenancy,
		ManagedFiles:     map[string]string{},
		Provenance: map[string]string{
			"framework": res.Framework.Source,
			"docs":      res.Framework.Docs,
			"template":  firstNonEmpty(res.Template.Provenance, res.Template.ID),
		},
	}
	for p, f := range files {
		if p == ".env" {
			continue
		}
		manifest.ManagedFiles[p] = f.Hash
	}
	steps := []string{
		fmt.Sprintf("copy %s %s template", res.Framework.Name, res.Template.ID),
		"generate .env with project-local secrets and write starter.json",
		"install frontend dependencies (npm ci)",
		"configure database and run migrations",
		"build backend and frontend",
	}
	return &Plan{
		Resolution: res,
		Files:      sortedFiles(files),
		Patches:    patches,
		Env:        env,
		Secrets:    secrets,
		Manifest:   manifest,
		Steps:      steps,
		Warnings:   res.Warnings,
		Target:     target,
	}, nil
}

func collect(base fs.FS, root string, res catalog.Resolution, req catalog.Request) (map[string]File, error) {
	out := map[string]File{}
	err := fs.WalkDir(base, root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if skipDir(entry.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "go.mod.tmpl" {
			rel = "go.mod"
		}
		if skipFile(rel) || !included(rel, res, req) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := fs.ReadFile(base, name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		out[rel] = File{
			Source: name,
			Path:   rel,
			Mode:   0o644,
			Size:   info.Size(),
			Hash:   hex.EncodeToString(sum[:]),
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("compose: collect %s: %w", root, err)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("compose: template tree %s is empty", root)
	}
	return out, nil
}

func skipDir(name string) bool {
	switch name {
	case ".git", "node_modules", "target", "__pycache__", "test-results", "playwright-report", ".vite", "build":
		return true
	}
	return false
}

func skipFile(rel string) bool {
	switch rel {
	case ".env", "app", ".DS_Store", ".starter-generate.lock":
		return true
	}
	if strings.HasPrefix(rel, "public/build/") || strings.HasPrefix(rel, "public/hot/") ||
		strings.HasPrefix(rel, "bootstrap/ssr/") || strings.HasPrefix(rel, "storage/framework/") {
		return true
	}
	return strings.HasSuffix(rel, ".pyc") || strings.HasSuffix(rel, ".sqlite") ||
		strings.HasSuffix(rel, ".sqlite-shm") || strings.HasSuffix(rel, ".sqlite-wal") ||
		strings.HasSuffix(rel, ".log")
}

func included(rel string, res catalog.Resolution, req catalog.Request) bool {
	if res.Template.ID != "studio-admin" {
		return true
	}
	if res.Request.Backend == "laravel-rust" {
		if !req.Customers {
			switch rel {
			case "database/migrations/0002_01_01_000041_create_customers.rs",
				"resources/js/pages/Starter/Customer.tsx":
				return false
			}
		}
		if !req.Docker {
			switch rel {
			case "Dockerfile", "compose.yaml", "compose.yml", ".dockerignore", ".env.compose.example":
				return false
			}
		}
	}
	return true
}

func plannedPatches(res catalog.Resolution, req catalog.Request, starterVersion string, files map[string]File) ([]Patch, error) {
	patches := []Patch{}
	if _, ok := files["Cargo.toml"]; ok {
		patches = append(patches, Patch{Kind: "cargo", Path: "Cargo.toml", Values: map[string]string{
			"name":     req.Identifier,
			"features": cargoFeatures(res, req),
		}})
	}
	if _, ok := files["Cargo.lock"]; ok {
		patches = append(patches, Patch{Kind: "cargo-lock", Path: "Cargo.lock", Values: map[string]string{
			"name": req.Identifier,
		}})
	}
	if _, ok := files["package.json"]; ok {
		patches = append(patches, Patch{Kind: "package-json", Path: "package.json", Values: map[string]string{"name": req.Identifier}})
	}
	if _, ok := files["package-lock.json"]; ok {
		patches = append(patches, Patch{Kind: "package-lock", Path: "package-lock.json", Values: map[string]string{"name": req.Identifier}})
	}
	if _, ok := files["bootstrap/app.go"]; ok {
		patches = append(patches, Patch{Kind: "go-driver", Path: "bootstrap/app.go", Values: map[string]string{"database": req.Database}})
	}
	if _, ok := files[".env.example"]; ok {
		patches = append(patches, Patch{Kind: "env", Path: ".env.example", Note: "application identity and database"})
	}
	return patches, nil
}

func cargoFeatures(res catalog.Resolution, req catalog.Request) string {
	if res.Template.ID == "clean" {
		return ""
	}
	features := []string{}
	if res.Tenancy {
		features = append(features, "tenancy")
	}
	if req.Profile == "enterprise" {
		features = append(features, "enterprise")
	}
	if req.Customers {
		features = append(features, "customers")
	}
	if req.Examples {
		features = append(features, "studio-examples")
	}
	if req.Storage == "s3" {
		features = append(features, "s3")
	}
	quoted := make([]string, len(features))
	for i, f := range features {
		quoted[i] = `"` + f + `"`
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func buildEnv(res catalog.Resolution, req catalog.Request) (map[string]string, []SecretRef, error) {
	dbURL := ""
	switch req.Database {
	case "sqlite":
		if req.Backend == "laravel-go" {
			dbURL = "sqlite:storage/database.sqlite"
		} else {
			dbURL = "sqlite://database/database.sqlite?mode=rwc"
		}
	case "postgres", "mysql":
		// The DSN is materialized by Apply with credentials unique to this
		// project. A plan or log only ever names the key.
	default:
		return nil, nil, fmt.Errorf("compose: unsupported database %q", req.Database)
	}
	env := map[string]string{
		"APP_NAME":          req.Name,
		"APP_BINARY":        req.Identifier,
		"APP_ENV":           "local",
		"APP_DEBUG":         "true",
		"APP_URL":           "http://localhost:8000",
		"STARTER_PROFILE":   req.Profile,
		"STARTER_LOCALE":    req.Locale,
		"STARTER_THEME":     req.Theme,
		"STARTER_TENANCY":   boolString(res.Tenancy),
		"STARTER_CUSTOMERS": boolString(req.Customers),
	}
	if dbURL != "" {
		env["DATABASE_URL"] = dbURL
	}
	if req.Backend == "laravel-rust" {
		env["DB_CONNECTION"] = req.Database
	}
	if req.Storage != "" {
		env["FILESYSTEM_DISK"] = req.Storage
	}
	secrets := []SecretRef{{Key: "APP_KEY", Kind: "generated"}}
	if res.Template.ID == "studio-admin" {
		secrets = append(secrets, SecretRef{Key: "HEALTH_SECRET_TOKEN", Kind: "generated"})
	}
	if req.Database != "sqlite" {
		secrets = append(secrets, SecretRef{Key: "DATABASE_URL", Kind: "generated"})
	}
	return env, secrets, nil
}

// Credentials is the project-local database identity materialized into .env.
type Credentials struct {
	User     string
	Password string
	Database string
}

// DatabaseCredentials derives a stable database identity for one project. The
// password is random; the user and database embed a random suffix so two
// projects with the same name never collide.
func DatabaseCredentials(req catalog.Request) (Credentials, error) {
	user, err := randomHex(4)
	if err != nil {
		return Credentials{}, err
	}
	password, err := randomHex(24)
	if err != nil {
		return Credentials{}, err
	}
	suffix, err := randomHex(3)
	if err != nil {
		return Credentials{}, err
	}
	base := strings.ReplaceAll(req.Identifier, "-", "_")
	if len(base) > 40 {
		base = base[:40]
	}
	return Credentials{
		User:     "app_" + base + "_" + user,
		Password: password,
		Database: "app_" + base + "_" + suffix,
	}, nil
}

func randomHex(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("compose: generate secret: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// materializeSecrets creates the values named by the plan. It runs only on
// Apply, never on Build, a dry run or JSON output.
func materializeSecrets(plan *Plan) (map[string]string, error) {
	values := map[string]string{}
	req := plan.Resolution.Request
	for _, secret := range plan.Secrets {
		switch secret.Key {
		case "APP_KEY":
			key := make([]byte, 32)
			if _, err := rand.Read(key); err != nil {
				return nil, fmt.Errorf("compose: generate app key: %w", err)
			}
			values["APP_KEY"] = "base64:" + base64.StdEncoding.EncodeToString(key)
		case "DATABASE_URL":
			creds, err := DatabaseCredentials(req)
			if err != nil {
				return nil, err
			}
			values["DATABASE_URL"] = databaseURL(req.Database, creds)
		case "HEALTH_SECRET_TOKEN":
			token, err := randomHex(32)
			if err != nil {
				return nil, err
			}
			values["HEALTH_SECRET_TOKEN"] = token
		default:
			return nil, fmt.Errorf("compose: unknown secret %q", secret.Key)
		}
	}
	return values, nil
}

func databaseURL(database string, creds Credentials) string {
	switch database {
	case "postgres":
		return fmt.Sprintf("postgres://%s:%s@127.0.0.1:5432/%s", creds.User, creds.Password, creds.Database)
	case "mysql":
		return fmt.Sprintf("mysql://%s:%s@127.0.0.1:3306/%s", creds.User, creds.Password, creds.Database)
	}
	return ""
}

// ExampleEnv returns the documented placeholders written to .env.example. It
// intentionally contains no generated value.
func ExampleEnv(plan *Plan) map[string]string {
	values := map[string]string{}
	for _, secret := range plan.Secrets {
		switch secret.Key {
		case "APP_KEY":
			values["APP_KEY"] = ""
		case "HEALTH_SECRET_TOKEN":
			values["HEALTH_SECRET_TOKEN"] = "APP_HEALTH_TOKEN"
		case "DATABASE_URL":
			switch plan.Resolution.Request.Database {
			case "postgres":
				values["DATABASE_URL"] = "postgres://APP_DB_USER:APP_DB_PASSWORD@127.0.0.1:5432/APP_DB_NAME"
			case "mysql":
				values["DATABASE_URL"] = "mysql://APP_DB_USER:APP_DB_PASSWORD@127.0.0.1:3306/APP_DB_NAME"
			}
		}
	}
	return values
}

func boolString(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

// safeJoin resolves a plan path inside root and refuses traversal or absolute
// paths, so a malformed template cannot write outside the new project.
func safeJoin(root, rel string) (string, error) {
	if filepath.IsAbs(rel) || strings.Contains(rel, "\x00") {
		return "", fmt.Errorf("compose: unsafe path %q", rel)
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("compose: path escapes the target: %q", rel)
	}
	joined := filepath.Join(root, clean)
	relative, err := filepath.Rel(root, joined)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("compose: path escapes the target: %q", rel)
	}
	return joined, nil
}

func sortedFiles(files map[string]File) []File {
	out := make([]File, 0, len(files))
	for _, f := range files {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// Apply writes the plan into a temporary directory and publishes it at the
// target. The target is never overwritten.
func Apply(plan *Plan) (*Result, error) {
	target, err := filepath.Abs(plan.Target)
	if err != nil {
		return nil, err
	}
	if _, err := os.Lstat(target); err == nil {
		return nil, fmt.Errorf("compose: target already exists: %s", target)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	parent := filepath.Dir(target)
	if info, err := os.Stat(parent); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("compose: target parent is not a directory: %s", parent)
	}
	tmp, err := os.MkdirTemp(parent, ".lps-new-")
	if err != nil {
		return nil, fmt.Errorf("compose: create temporary directory: %w", err)
	}
	published := false
	defer func() {
		if !published {
			_ = os.RemoveAll(tmp)
		}
	}()

	for _, file := range plan.Files {
		data, err := fs.ReadFile(assets.FS, file.Source)
		if err != nil {
			return nil, fmt.Errorf("compose: read %s: %w", file.Source, err)
		}
		dest, err := safeJoin(tmp, file.Path)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dest, data, os.FileMode(file.Mode)); err != nil {
			return nil, err
		}
	}
	for _, patch := range plan.Patches {
		if err := applyPatch(tmp, patch, plan); err != nil {
			return nil, err
		}
	}
	secrets, err := materializeSecrets(plan)
	if err != nil {
		return nil, err
	}
	if err := writeEnv(tmp, plan, secrets); err != nil {
		return nil, err
	}
	if err := refreshManifest(tmp, &plan.Manifest); err != nil {
		return nil, err
	}
	manifest, err := json.MarshalIndent(plan.Manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	manifest = append(manifest, '\n')
	if err := os.WriteFile(filepath.Join(tmp, "starter.json"), manifest, 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, target); err != nil {
		return nil, fmt.Errorf("compose: publish %s: %w", target, err)
	}
	published = true
	return &Result{
		Target:    target,
		Files:     len(plan.Files) + 2,
		Manifest:  filepath.Join(target, "starter.json"),
		EnvPath:   filepath.Join(target, ".env"),
		Published: true,
	}, nil
}

func writeEnv(dir string, plan *Plan, secrets map[string]string) error {
	example, err := os.ReadFile(filepath.Join(dir, ".env.example"))
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		example = []byte{}
	}
	// .env.example documents the shape of the application, never a value this
	// project actually uses.
	documented := map[string]string{}
	for key, value := range plan.Env {
		documented[key] = value
	}
	for key, value := range ExampleEnv(plan) {
		documented[key] = value
	}
	exampleText := updateEnvLines(string(example), documented)
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte(exampleText), 0o644); err != nil {
		return err
	}
	private := map[string]string{}
	for key, value := range plan.Env {
		private[key] = value
	}
	for key, value := range secrets {
		private[key] = value
	}
	envText := updateEnvLines(exampleText, private)
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(envText), 0o600); err != nil {
		return err
	}
	// writeEnv is also used on platforms where the process umask could widen
	// the mode; enforce it explicitly.
	return os.Chmod(filepath.Join(dir, ".env"), 0o600)
}

// SetEnv returns text with each key replaced in place or appended once. Keys
// that do not appear are appended in sorted order. It never drops comments or
// unrelated values.
func SetEnv(text string, values map[string]string) string {
	return updateEnvLines(text, values)
}

func updateEnvLines(text string, values map[string]string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	seen := map[string]bool{}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if key, _, ok := strings.Cut(trimmed, "="); ok {
			key = strings.TrimSpace(key)
			if value, exists := values[key]; exists {
				lines[i] = key + "=" + quoteEnv(value)
				seen[key] = true
			}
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
		lines = append(lines, key+"="+quoteEnv(values[key]))
	}
	return strings.Join(lines, "\n") + "\n"
}

func quoteEnv(value string) string {
	if value == "" {
		return ""
	}
	if strings.ContainsAny(value, " #\"$\\") {
		return `"` + strings.ReplaceAll(value, `"`, `\"`) + `"`
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// refreshManifest recomputes managed-file hashes from the written tree, so the
// manifest describes what was actually published, not the pre-patch sources.
func refreshManifest(dir string, manifest *Manifest) error {
	manifest.ManagedFiles = map[string]string{}
	err := filepath.WalkDir(dir, func(name string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == ".env" || rel == "starter.json" {
			return nil
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		manifest.ManagedFiles[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	return err
}

// DryRunFiles returns the plan's paths without hashes for human output.
func DryRunFiles(plan *Plan) []string {
	out := make([]string, 0, len(plan.Files)+2)
	for _, f := range plan.Files {
		out = append(out, f.Path)
	}
	out = append(out, ".env", "starter.json")
	sort.Strings(out)
	return out
}
