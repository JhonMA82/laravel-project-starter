package upgrade

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JhonMA82/laravel-project-starter/internal/compose"
)

func TestTenancyPreflightBlocksUninspectableS3Storage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := finishInventory(dir, compose.Manifest{Backend: "laravel-rust"}, &DataInventory{})
	if err == nil || !strings.Contains(err.Error(), "S3") {
		t.Fatalf("error = %v", err)
	}
}

func TestTenancyPreflightCountsLocalUnscopedFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	scope := filepath.Join(dir, "storage", "app", "private", "scopes", "0")
	if err := os.MkdirAll(scope, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scope, "orphan.pdf"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventory, err := finishInventory(dir, compose.Manifest{Backend: "laravel-rust"}, &DataInventory{})
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Total != 1 || len(inventory.Tables) != 1 {
		t.Fatalf("inventory = %#v", inventory)
	}
}

func TestTenancyPreflightFailsOnUnreadableStorage(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission checks do not apply to root")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	scope := filepath.Join(dir, "storage", "app", "private", "scopes", "0")
	if err := os.MkdirAll(scope, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scope, "orphan.pdf"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(scope, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(scope, 0o700) })
	_, err := finishInventory(dir, compose.Manifest{Backend: "laravel-rust"}, &DataInventory{})
	if err == nil || !strings.Contains(err.Error(), "inspect private storage") {
		t.Fatalf("error = %v", err)
	}
}
