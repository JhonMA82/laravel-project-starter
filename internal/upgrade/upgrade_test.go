package upgrade_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
	"github.com/JhonMA82/laravel-project-starter/internal/compose"
	"github.com/JhonMA82/laravel-project-starter/internal/upgrade"

	_ "modernc.org/sqlite"
)

func loadCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	cat, err := catalog.Load(assets.FS)
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return cat
}

func generate(t *testing.T, cat *catalog.Catalog, backend, template, profile, database string) string {
	t.Helper()
	target := filepath.Join(t.TempDir(), "app")
	res, err := cat.Resolve(catalog.Request{
		Name: "Upgrade Demo", Backend: backend, Template: template,
		Profile: profile, Database: database, Target: target,
	})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	plan, err := compose.Build(res, "test")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if _, err := compose.Apply(plan); err != nil {
		t.Fatalf("apply: %v", err)
	}
	return target
}

func manifestOf(t *testing.T, dir string) compose.Manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "starter.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest compose.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest
}

func TestAddTenancyToGoAdmin(t *testing.T) {
	cat := loadCatalog(t)
	dir := generate(t, cat, "go", "studio-admin", "admin", "sqlite")
	plan, err := upgrade.Build(cat, dir, []string{"tenancy"})
	if err != nil {
		t.Fatalf("build upgrade: %v", err)
	}
	if plan.TargetProfile != "saas" {
		t.Fatalf("target profile = %q, want saas", plan.TargetProfile)
	}
	if !contains(plan.Added, "tenancy") || !contains(plan.Added, "organizations") {
		t.Fatalf("added = %v", plan.Added)
	}
	if len(plan.Warnings) != 1 || !strings.Contains(plan.Warnings[0], "preflight found no rows") {
		t.Fatalf("warnings = %v", plan.Warnings)
	}
	for _, change := range plan.Changes {
		if change.Path == "Cargo.toml" {
			t.Fatal("Go upgrade must not patch Cargo.toml")
		}
	}
	result, err := plan.Apply()
	if err != nil {
		t.Fatalf("apply upgrade: %v", err)
	}
	if !result.Applied {
		t.Fatal("expected the upgrade to be applied")
	}
	manifest := manifestOf(t, dir)
	if manifest.Profile != "saas" || !manifest.Tenancy {
		t.Fatalf("manifest = %#v", manifest)
	}
	if !contains(manifest.Capabilities, "tenancy") {
		t.Fatalf("capabilities = %v", manifest.Capabilities)
	}
	example, err := os.ReadFile(filepath.Join(dir, ".env.example"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(example)
	if manifest.ManagedFiles[".env.example"] != hex.EncodeToString(sum[:]) {
		t.Fatalf("managed hash for .env.example is stale")
	}
	env, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"STARTER_PROFILE=saas", "STARTER_TENANCY=true"} {
		if !strings.Contains(string(env), line) {
			t.Fatalf(".env missing %q:\n%s", line, env)
		}
	}
	again, err := upgrade.Build(cat, dir, []string{"tenancy"})
	if err != nil {
		t.Fatalf("rebuild upgrade: %v", err)
	}
	if len(again.Changes) != 0 {
		t.Fatalf("second plan changed files: %v", again.Changes)
	}
	if !contains(again.Already, "tenancy") {
		t.Fatalf("already = %v", again.Already)
	}
}

func TestAddEnterpriseToRustAdmin(t *testing.T) {
	cat := loadCatalog(t)
	dir := generate(t, cat, "rust", "studio-admin", "admin", "sqlite")
	plan, err := upgrade.Build(cat, dir, []string{"approvals"})
	if err != nil {
		t.Fatalf("build upgrade: %v", err)
	}
	if plan.TargetProfile != "enterprise" {
		t.Fatalf("target profile = %q, want enterprise", plan.TargetProfile)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatalf("apply upgrade: %v", err)
	}
	cargo, err := os.ReadFile(filepath.Join(dir, "Cargo.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, feature := range []string{`"tenancy"`, `"enterprise"`} {
		if !strings.Contains(string(cargo), feature) {
			t.Fatalf("Cargo.toml missing %s:\n%s", feature, cargo)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, upgradeMigrationPath)); err != nil {
		t.Fatal("enterprise upgrade must add the forward tenancy migration")
	}
	manifest := manifestOf(t, dir)
	if manifest.Profile != "enterprise" {
		t.Fatalf("profile = %q", manifest.Profile)
	}
}

func TestAddTenancyToRustAdminAddsForwardMigration(t *testing.T) {
	cat := loadCatalog(t)
	dir := generate(t, cat, "rust", "studio-admin", "admin", "sqlite")
	plan, err := upgrade.Build(cat, dir, []string{"organizations"})
	if err != nil {
		t.Fatalf("build upgrade: %v", err)
	}
	found := false
	for _, change := range plan.Changes {
		if change.Path == upgradeMigrationPath && change.Action == "create" {
			found = true
		}
	}
	if !found {
		t.Fatalf("changes = %#v", plan.Changes)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatalf("apply upgrade: %v", err)
	}
	migration, err := os.ReadFile(filepath.Join(dir, upgradeMigrationPath))
	if err != nil {
		t.Fatalf("migration: %v", err)
	}
	if !strings.Contains(string(migration), "pub async fn migrate") || !strings.Contains(string(migration), "has_table") {
		t.Fatalf("unexpected migration:\n%s", migration)
	}
	sum := sha256.Sum256(migration)
	manifest := manifestOf(t, dir)
	if manifest.ManagedFiles[upgradeMigrationPath] != hex.EncodeToString(sum[:]) {
		t.Fatalf("managed hash for the tenancy migration is missing")
	}
}

func TestBuildWritesNothing(t *testing.T) {
	cat := loadCatalog(t)
	dir := generate(t, cat, "go", "studio-admin", "admin", "sqlite")
	before, err := os.ReadFile(filepath.Join(dir, "starter.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := upgrade.Build(cat, dir, []string{"tenancy"}); err != nil {
		t.Fatalf("build upgrade: %v", err)
	}
	after, err := os.ReadFile(filepath.Join(dir, "starter.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("building a plan rewrote starter.json")
	}
}

func TestCleanTemplateIsRefused(t *testing.T) {
	cat := loadCatalog(t)
	dir := generate(t, cat, "go", "clean", "clean", "sqlite")
	_, err := upgrade.Build(cat, dir, []string{"audit"})
	if err == nil {
		t.Fatal("expected the clean template to be refused")
	}
	var typed *catalog.Error
	if !errors.As(err, &typed) || typed.Code != "unsupported" {
		t.Fatalf("error = %#v", err)
	}
}

func TestUnknownCapabilityIsRefused(t *testing.T) {
	cat := loadCatalog(t)
	dir := generate(t, cat, "go", "studio-admin", "admin", "sqlite")
	_, err := upgrade.Build(cat, dir, []string{"telepathy"})
	if err == nil {
		t.Fatal("expected an unknown capability to be refused")
	}
	var typed *catalog.Error
	if !errors.As(err, &typed) || typed.Code != "unsupported" {
		t.Fatalf("error = %#v", err)
	}
}

func TestCargoWithoutADefaultLineIsAConflict(t *testing.T) {
	cat := loadCatalog(t)
	dir := generate(t, cat, "rust", "studio-admin", "admin", "sqlite")
	cargoPath := filepath.Join(dir, "Cargo.toml")
	cargo, err := os.ReadFile(cargoPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(cargo), "default = []", "", 1)
	if updated == string(cargo) {
		t.Fatalf("expected a default line:\n%s", cargo)
	}
	if err := os.WriteFile(cargoPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = upgrade.Build(cat, dir, []string{"approvals"})
	if err == nil {
		t.Fatal("expected a conflict")
	}
	var typed *catalog.Error
	if !errors.As(err, &typed) || typed.Code != "conflict" {
		t.Fatalf("error = %#v", err)
	}
}

func TestConcurrentEditAbortsBeforeWriting(t *testing.T) {
	cat := loadCatalog(t)
	dir := generate(t, cat, "go", "studio-admin", "admin", "sqlite")
	plan, err := upgrade.Build(cat, dir, []string{"tenancy"})
	if err != nil {
		t.Fatalf("build upgrade: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("STARTER_PROFILE=admin\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err == nil {
		t.Fatal("expected the stale plan to be refused")
	}
	manifest := manifestOf(t, dir)
	if manifest.Profile != "admin" {
		t.Fatalf("manifest changed after a refused upgrade: %#v", manifest)
	}
}

func TestTenancyPreflightRefusesUnownedRows(t *testing.T) {
	cat := loadCatalog(t)
	dir := generate(t, cat, "go", "studio-admin", "admin", "sqlite")
	envBytes, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	dsn := ""
	for _, line := range strings.Split(string(envBytes), "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "DATABASE_URL="); ok {
			dsn = strings.Trim(value, `"'`)
		}
	}
	if dsn == "" {
		t.Fatalf(".env has no DATABASE_URL:\n%s", envBytes)
	}
	path := strings.TrimPrefix(strings.TrimPrefix(dsn, "sqlite://"), "sqlite:")
	if before, _, ok := strings.Cut(path, "?"); ok {
		path = before
	}
	path = filepath.Join(dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`create table starter_notifications (id integer primary key, organization_id integer not null default 0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`insert into starter_notifications (organization_id) values (0)`); err != nil {
		t.Fatal(err)
	}

	_, err = upgrade.Build(cat, dir, []string{"tenancy"})
	var typed *catalog.Error
	if !errors.As(err, &typed) || typed.Code != "conflict" {
		t.Fatalf("error = %#v", err)
	}
	if !strings.Contains(strings.Join(typed.Details, " "), "starter_notifications") {
		t.Fatalf("details = %v", typed.Details)
	}

	if _, err := db.Exec(`update starter_notifications set organization_id = 1`); err != nil {
		t.Fatal(err)
	}
	plan, err := upgrade.Build(cat, dir, []string{"tenancy"})
	if err != nil {
		t.Fatalf("expected assigned rows to pass: %v", err)
	}
	if len(plan.Warnings) == 0 || !strings.Contains(plan.Warnings[0], "preflight found no rows") {
		t.Fatalf("warnings = %v", plan.Warnings)
	}
}

const upgradeMigrationPath = "database/migrations/0006_01_01_000000_add_tenancy_tables.rs"

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
