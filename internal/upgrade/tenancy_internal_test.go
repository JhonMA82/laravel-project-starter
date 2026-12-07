package upgrade

import (
	"context"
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
	_, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust"}, &DataInventory{}, "")
	if err == nil || !strings.Contains(err.Error(), "storage-inventory") {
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
	inventory, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust"}, &DataInventory{}, "")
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
	_, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust"}, &DataInventory{}, "")
	if err == nil || !strings.Contains(err.Error(), "inspect private storage") {
		t.Fatalf("error = %v", err)
	}
}

func TestReviewedS3InventoryCountsUnownedObjects(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	body := `{"disk":"s3","prefix":"scopes/0/","unowned":[{"key":"scopes/0/a.pdf","bytes":1},{"key":"scopes/0/b.pdf","bytes":2}]}`
	if err := os.WriteFile(inventoryPath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	inventory, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust"}, &DataInventory{}, inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Total != 2 || len(inventory.Tables) != 1 || inventory.Tables[0].Count != 2 {
		t.Fatalf("inventory = %#v", inventory)
	}
}

func TestReviewedS3InventoryEmptyAllowsActivation(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	if err := os.WriteFile(inventoryPath, []byte(`{"disk":"s3","prefix":"scopes/0/","unowned":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	inventory, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust"}, &DataInventory{}, inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Total != 0 {
		t.Fatalf("inventory = %#v", inventory)
	}
}

func TestReviewedS3InventoryRejectsMalformedFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	if err := os.WriteFile(inventoryPath, []byte(`{"disk":"local","unowned":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust"}, &DataInventory{}, inventoryPath); err == nil || !strings.Contains(err.Error(), "expected s3") {
		t.Fatalf("error = %v", err)
	}
}
