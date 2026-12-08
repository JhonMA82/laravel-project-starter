package upgrade

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func writeReviewedInventory(t *testing.T, path, prefix string, unowned, missing []string) {
	t.Helper()
	objects := make([]map[string]any, 0, len(unowned))
	for _, key := range unowned {
		objects = append(objects, map[string]any{"key": key, "bytes": 1})
	}
	body, err := json.Marshal(map[string]any{
		"disk":         "s3",
		"prefix":       prefix,
		"complete":     true,
		"generated_at": time.Now().UTC().Format(time.RFC3339),
		"unowned":      objects,
		"missing":      missing,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReviewedS3InventoryCountsUnownedObjects(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	writeReviewedInventory(t, inventoryPath, "scopes/0/", []string{"scopes/0/a.pdf", "scopes/0/b.pdf"}, nil)
	inventory, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust", Database: "sqlite"}, &DataInventory{}, inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Total != 2 || len(inventory.Tables) != 1 || inventory.Tables[0].Count != 2 {
		t.Fatalf("inventory = %#v", inventory)
	}
}

func TestReviewedS3InventoryCountsMissingRecords(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	writeReviewedInventory(t, inventoryPath, "scopes/0/", nil, []string{"scopes/0/gone.pdf"})
	inventory, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust", Database: "sqlite"}, &DataInventory{}, inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Total != 1 || len(inventory.Tables) != 1 || !strings.Contains(inventory.Tables[0].Table, "missing") {
		t.Fatalf("inventory = %#v", inventory)
	}
}

func TestReviewedS3InventoryEmptyCompleteAllowsActivation(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	writeReviewedInventory(t, inventoryPath, "scopes/0/", nil, nil)
	inventory, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust", Database: "sqlite"}, &DataInventory{}, inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Total != 0 {
		t.Fatalf("inventory = %#v", inventory)
	}
}

func TestReviewedS3InventoryRequiresCompleteEvidence(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	if err := os.WriteFile(inventoryPath, []byte(`{"disk":"s3","prefix":"scopes/0/","unowned":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust", Database: "sqlite"}, &DataInventory{}, inventoryPath)
	if err == nil || !strings.Contains(err.Error(), "complete inspection") {
		t.Fatalf("error = %v", err)
	}
}

func TestReviewedS3InventoryRejectsStaleFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	body, _ := json.Marshal(map[string]any{
		"disk": "s3", "prefix": "scopes/0/", "complete": true,
		"generated_at": time.Now().Add(-25 * time.Hour).UTC().Format(time.RFC3339),
		"unowned":      []any{},
	})
	if err := os.WriteFile(inventoryPath, body, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust", Database: "sqlite"}, &DataInventory{}, inventoryPath)
	if err == nil || !strings.Contains(err.Error(), "older than") {
		t.Fatalf("error = %v", err)
	}
}

func TestReviewedS3InventoryRejectsAnotherPrefix(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	writeReviewedInventory(t, inventoryPath, "scopes/1/", nil, nil)
	_, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust", Database: "sqlite"}, &DataInventory{}, inventoryPath)
	if err == nil || !strings.Contains(err.Error(), "scopes/0") {
		t.Fatalf("error = %v", err)
	}
}

func TestReviewedS3InventoryRejectsOverlap(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	writeReviewedInventory(t, inventoryPath, "scopes/0/", []string{"scopes/0/a.pdf"}, []string{"scopes/0/a.pdf"})
	_, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust", Database: "sqlite"}, &DataInventory{}, inventoryPath)
	if err == nil || !strings.Contains(err.Error(), "both") {
		t.Fatalf("error = %v", err)
	}
}

func TestReviewedS3InventoryRejectsMalformedFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("FILESYSTEM_DISK=s3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inventoryPath := filepath.Join(dir, "s3-inventory.json")
	body, _ := json.Marshal(map[string]any{
		"disk": "local", "prefix": "", "complete": true,
		"generated_at": time.Now().UTC().Format(time.RFC3339), "unowned": []any{},
	})
	if err := os.WriteFile(inventoryPath, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := finishInventory(context.Background(), dir, compose.Manifest{Backend: "laravel-rust", Database: "sqlite"}, &DataInventory{}, inventoryPath); err == nil || !strings.Contains(err.Error(), "expected s3") {
		t.Fatalf("error = %v", err)
	}
}

func TestAppS3InventoryRecomputesMissingFromAuthoritativeRows(t *testing.T) {
	objects := []string{"scopes/0/visible.pdf"}
	listing := storageInventoryFile{
		Disk: "s3", Prefix: "scopes/0/", Complete: true,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Objects:     &objects,
	}
	inventory, err := mergeStorageInventoryData(&DataInventory{}, listing, []string{"scopes/0/visible.pdf", "scopes/0/hidden.pdf"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Total != 1 || len(inventory.Tables) != 1 || !strings.Contains(inventory.Tables[0].Table, "missing") {
		t.Fatalf("inventory = %#v", inventory)
	}
}

func TestAppS3InventoryRemovesHiddenOwnedObjectFromUnowned(t *testing.T) {
	objects := []string{"scopes/0/hidden.pdf", "scopes/0/orphan.pdf"}
	listing := storageInventoryFile{
		Disk: "s3", Prefix: "scopes/0/", Complete: true,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Objects:     &objects,
		Unowned: []struct {
			Key   string `json:"key"`
			Bytes int64  `json:"bytes,omitempty"`
		}{{Key: "scopes/0/hidden.pdf"}, {Key: "scopes/0/orphan.pdf"}},
	}
	inventory, err := mergeStorageInventoryData(&DataInventory{}, listing, []string{"scopes/0/hidden.pdf"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Total != 1 || len(inventory.Tables) != 1 || inventory.Tables[0].Count != 1 {
		t.Fatalf("inventory = %#v", inventory)
	}
}

func TestAppS3InventoryRequiresObjectList(t *testing.T) {
	listing := storageInventoryFile{
		Disk: "s3", Prefix: "scopes/0/", Complete: true,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
	}
	_, err := mergeStorageInventoryData(&DataInventory{}, listing, nil, true)
	if err == nil || !strings.Contains(err.Error(), "complete object list") {
		t.Fatalf("error = %v", err)
	}
}
