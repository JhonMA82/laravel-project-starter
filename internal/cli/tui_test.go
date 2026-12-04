package cli

import (
	"strings"
	"testing"

	assets "github.com/JhonMA82/laravel-project-starter"
	"github.com/JhonMA82/laravel-project-starter/internal/catalog"
)

func tuiCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	cat, err := catalog.Load(assets.FS)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	return cat
}

func TestTUIStateDefaultsAndApply(t *testing.T) {
	opts := &newOptions{}
	state := newTUIState(opts)
	if state.backend != "go" || state.template != "studio-admin" || state.profile != "admin" || state.database != "sqlite" {
		t.Fatalf("defaults = %+v", state)
	}
	if !state.confirmed {
		t.Fatal("the confirmation should default to yes")
	}
	state.name = "  Inventory  "
	state.target = " /tmp/inventory "
	state.docker = true
	state.apply(opts)
	if opts.name != "Inventory" || opts.target != "/tmp/inventory" || !opts.yes || !opts.docker {
		t.Fatalf("applied = %+v", opts)
	}
}

func TestTUIOptionsRespectTemplateAndBackend(t *testing.T) {
	cat := tuiCatalog(t)
	state := &tuiState{backend: "go", template: "studio-admin"}
	if got := len(tuiTemplateOptions(cat, state)); got != 2 {
		t.Fatalf("templates = %d, want 2", got)
	}
	profiles := tuiProfileOptions(cat, state)
	if len(profiles) != 3 {
		t.Fatalf("studio profiles = %d, want 3", len(profiles))
	}
	state.template = "clean"
	profiles = tuiProfileOptions(cat, state)
	if len(profiles) != 1 || profiles[0].Value != "clean" {
		t.Fatalf("clean profiles = %+v", profiles)
	}
}

func TestTUIPrepareNormalizesProfileAndTarget(t *testing.T) {
	cat := tuiCatalog(t)
	state := tuiState{name: "My App", backend: "go", template: "clean", database: "sqlite", profile: "admin"}
	if err := state.prepare(cat); err != nil {
		t.Fatalf("prepare: %v", err)
	}
	if state.profile != "clean" || state.resolvedTarget != "my-app" || state.backend != "laravel-go" {
		t.Fatalf("prepared = %+v", state)
	}
	state = tuiState{name: "My App", identifier: "inv", backend: "go", template: "studio-admin", database: "sqlite", profile: "admin"}
	if err := state.prepare(cat); err != nil {
		t.Fatalf("prepare identifier: %v", err)
	}
	if state.resolvedTarget != "inv" {
		t.Fatalf("resolved target = %q, want inv", state.resolvedTarget)
	}
}

func TestTUIReviewNamesTheSelection(t *testing.T) {
	cat := tuiCatalog(t)
	review := tuiReview(cat, &tuiState{
		name: "inventory", target: "/tmp/inventory", backend: "go",
		template: "studio-admin", database: "sqlite", profile: "admin",
	})
	for _, expected := range []string{"Laravel Go", "Studio Admin", "Admin", "SQLite", "/tmp/inventory"} {
		if !strings.Contains(review, expected) {
			t.Fatalf("review %q does not contain %q", review, expected)
		}
	}
}
