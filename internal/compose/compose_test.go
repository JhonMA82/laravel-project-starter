package compose_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
	"github.com/JhonMA82/laravel-project-starter/internal/compose"
)

func resolve(t *testing.T, req catalog.Request) catalog.Resolution {
	t.Helper()
	cat, err := catalog.Load(assets.FS)
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	res, err := cat.Resolve(req)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	return res
}

func TestBuildGoCleanPlan(t *testing.T) {
	res := resolve(t, catalog.Request{
		Name: "Demo App", Backend: "go", Template: "clean", Profile: "clean",
		Database: "sqlite", Target: filepath.Join(t.TempDir(), "app"),
	})
	plan, err := compose.Build(res, "test")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	paths := compose.DryRunFiles(plan)
	if !contains(paths, "go.mod") || !contains(paths, ".env.example") || !contains(paths, "main.go") {
		t.Fatalf("missing core files: %v", paths)
	}
	for _, file := range plan.Files {
		if file.Path == ".env" {
			t.Fatal(".env must be generated, not copied")
		}
	}
	if plan.Env["DATABASE_URL"] != "sqlite:storage/database.sqlite" {
		t.Fatalf("DATABASE_URL = %q", plan.Env["DATABASE_URL"])
	}
	if plan.Manifest.Template != "clean" || plan.Manifest.Profile != "clean" {
		t.Fatalf("manifest = %#v", plan.Manifest)
	}
}

func TestApplyPublishesAtomicallyAndRenamesPackage(t *testing.T) {
	target := filepath.Join(t.TempDir(), "demo")
	res := resolve(t, catalog.Request{
		Name: "Demo App", Backend: "go", Template: "clean", Profile: "clean",
		Database: "sqlite", Target: target,
	})
	plan, err := compose.Build(res, "test")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	result, err := compose.Apply(plan)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !result.Published {
		t.Fatal("expected publication")
	}
	if _, err := os.Stat(filepath.Join(target, "go.mod")); err != nil {
		t.Fatalf("go.mod: %v", err)
	}
	info, err := os.Stat(filepath.Join(target, ".env"))
	if err != nil {
		t.Fatalf(".env: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf(".env mode = %o", info.Mode().Perm())
	}
	manifestData, err := os.ReadFile(filepath.Join(target, "starter.json"))
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	var manifest compose.Manifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatalf("manifest json: %v", err)
	}
	if manifest.Backend != "laravel-go" || len(manifest.ManagedFiles) == 0 {
		t.Fatalf("manifest = %#v", manifest)
	}
	packageJSON, err := os.ReadFile(filepath.Join(target, "package.json"))
	if err != nil {
		t.Fatalf("package.json: %v", err)
	}
	if !strings.Contains(string(packageJSON), `"name": "demo-app"`) {
		t.Fatalf("package.json name missing: %s", packageJSON)
	}
}

func TestApplyRefusesAnExistingTarget(t *testing.T) {
	target := t.TempDir()
	res := resolve(t, catalog.Request{
		Name: "Demo App", Backend: "rust", Template: "clean", Profile: "clean",
		Database: "sqlite", Target: target,
	})
	plan, err := compose.Build(res, "test")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if _, err := compose.Apply(plan); err == nil {
		t.Fatal("expected an existing target to be refused")
	}
}

func TestGoStudioIncludesAdminModule(t *testing.T) {
	res := resolve(t, catalog.Request{
		Name: "Demo App", Backend: "go", Template: "studio-admin", Profile: "admin",
		Database: "sqlite", Target: filepath.Join(t.TempDir(), "app"),
	})
	plan, err := compose.Build(res, "test")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	paths := compose.DryRunFiles(plan)
	for _, required := range []string{"starter/access.go", "starter/account.go", "starter/audit.go", "resources/js/pages/Starter/Users.tsx"} {
		if !contains(paths, required) {
			t.Fatalf("missing %s", required)
		}
	}
}

func TestRustStudioAppliesProfileFeatures(t *testing.T) {
	res := resolve(t, catalog.Request{
		Name: "Demo App", Backend: "rust", Template: "studio-admin", Profile: "enterprise",
		Database: "sqlite", Customers: true, Target: filepath.Join(t.TempDir(), "app"),
	})
	plan, err := compose.Build(res, "test")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	found := false
	for _, patch := range plan.Patches {
		if patch.Kind == "cargo" {
			found = true
			for _, feature := range []string{"tenancy", "enterprise", "customers"} {
				if !strings.Contains(patch.Values["features"], feature) {
					t.Fatalf("features %q missing %q", patch.Values["features"], feature)
				}
			}
		}
	}
	if !found {
		t.Fatal("missing cargo patch")
	}
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
