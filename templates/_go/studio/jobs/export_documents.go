package jobs

import (
	"bytes"
	"context"
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/models"
	"app/tenant"
)

// ExportDocuments writes a tenant-scoped documents CSV and marks the export
// ready. It is queued by the enterprise export endpoint.
type ExportDocuments struct {
	ExportID       int64
	OrganizationID int64
}

func (j ExportDocuments) Handle(ctx context.Context) error {
	return tenant.WithDBTenant(ctx, j.OrganizationID, j.handle)
}

func (j ExportDocuments) handle(ctx context.Context) error {
	export, err := db.Table("starter_exports").Find[models.Export](ctx, j.ExportID)
	if err != nil {
		return err
	}
	query := db.Table("starter_documents")
	if j.OrganizationID != 0 {
		query = query.Where("organization_id", "=", j.OrganizationID)
	}
	documents, err := query.OrderBy("id").Limit(5001).Get[models.Document](ctx)
	if err != nil {
		return j.fail(ctx, err)
	}
	truncated := len(documents) > 5000
	if truncated {
		documents = documents[:5000]
	}
	buffer := &bytes.Buffer{}
	writer := csv.NewWriter(buffer)
	if err := writer.Write([]string{"id", "name", "mime", "size", "created_at"}); err != nil {
		return j.fail(ctx, err)
	}
	for _, document := range documents {
		if err := writer.Write([]string{
			strconv.FormatInt(document.ID, 10), document.Name, document.Mime,
			strconv.FormatInt(document.Size, 10), document.CreatedAt.UTC().Format(time.RFC3339),
		}); err != nil {
			return j.fail(ctx, err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return j.fail(ctx, err)
	}
	relative := "exports/" + strconv.FormatInt(export.ID, 10) + ".csv"
	absolute := filepath.Join(config.Root(), "storage", "app", "private", filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(absolute), 0o750); err != nil {
		return j.fail(ctx, err)
	}
	if err := os.WriteFile(absolute, buffer.Bytes(), 0o640); err != nil {
		return j.fail(ctx, err)
	}
	_, err = db.Table("starter_exports").Where("id", "=", export.ID).Update(ctx, db.Values{
		"status": "ready", "path": relative, "row_count": int64(len(documents)),
		"truncated": truncated, "updated_at": time.Now().UTC(),
	})
	return err
}

func (j ExportDocuments) fail(ctx context.Context, cause error) error {
	_, _ = db.Table("starter_exports").Where("id", "=", j.ExportID).Update(ctx, db.Values{
		"status": "failed", "updated_at": time.Now().UTC(),
	})
	return cause
}
