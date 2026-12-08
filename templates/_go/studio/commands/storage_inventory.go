package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/storage"
)

// StorageInventory lists the configured disk and reports objects that have no
// starter_documents row. It is read-only and used by `lps capabilities add
// tenancy` before switching a project with S3-backed private storage.
type StorageInventory struct{}

type inventoryObject struct {
	Key string `json:"key"`
}

type inventoryOutput struct {
	Disk        string            `json:"disk"`
	Prefix      string            `json:"prefix"`
	Complete    bool              `json:"complete"`
	GeneratedAt string            `json:"generated_at"`
	Objects     []string          `json:"objects"`
	Unowned     []inventoryObject `json:"unowned"`
	Missing     []string          `json:"missing,omitempty"`
}

func (*StorageInventory) Name() string { return "starter:storage:inventory" }
func (*StorageInventory) Description() string {
	return "List private-storage objects without a document row (read-only, for tenancy activation)"
}

func (*StorageInventory) Run(ctx context.Context, _ *console.Console) error {
	diskName := config.From(ctx).Filesystems.Default
	if diskName != "s3" {
		return fmt.Errorf("starter:storage:inventory only inspects the s3 disk; the configured disk is %q", diskName)
	}
	disk := storage.Use(diskName)
	keys := []string{}
	for key, err := range disk.AllFiles(ctx, "") {
		if err != nil {
			return fmt.Errorf("list the %s disk: %w", diskName, err)
		}
		keys = append(keys, key)
	}
	owned, err := db.Select[string](ctx, "select path from starter_documents")
	if err != nil {
		return fmt.Errorf("read starter_documents: %w", err)
	}
	sort.Strings(keys)
	ownedSet := make(map[string]bool, len(owned))
	for _, path := range owned {
		ownedSet[path] = true
	}
	present := make(map[string]bool, len(keys))
	unowned := []inventoryObject{}
	for _, key := range keys {
		present[key] = true
		if !ownedSet[key] {
			unowned = append(unowned, inventoryObject{Key: key})
		}
	}
	missing := []string{}
	for _, path := range owned {
		if !present[path] {
			missing = append(missing, path)
		}
	}
	sort.Strings(missing)
	output := inventoryOutput{
		Disk:        diskName,
		Prefix:      "",
		Complete:    true,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Objects:     keys,
		Unowned:     unowned,
		Missing:     missing,
	}
	encoder := json.NewEncoder(os.Stdout)
	return encoder.Encode(output)
}
