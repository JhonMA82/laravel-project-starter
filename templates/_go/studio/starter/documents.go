package starter

import (
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

const maxDocumentSize = 8 << 20

var allowedMimeTypes = map[string]bool{
	"application/pdf": true,
	"image/png":       true,
	"image/jpeg":      true,
	"image/webp":      true,
}

type documentRecord struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	Mime      string `json:"mime"`
	SizeBytes int64  `json:"size_bytes"`
	Status    string `json:"status"`
}

func ShowDocuments(r *web.Request) *web.Response {
	user := r.User[models.User]()
	read, err := Can(r, user.ID, "documents.read")
	if err != nil {
		return web.Fail(err)
	}
	if !read {
		return web.Abort(403)
	}
	manage, err := Can(r, user.ID, "documents.manage")
	if err != nil {
		return web.Fail(err)
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	query := db.Table("starter_documents")
	if TenancyEnabled() {
		query = query.Where("organization_id", "=", TenantID(r))
	}
	if !manage {
		query = query.Where("user_id", "=", user.ID)
	}
	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := query.OrderByDesc("id").ForPage(page, 20).Get[models.Document](r)
	if err != nil {
		return web.Fail(err)
	}
	items := make([]documentRecord, 0, len(rows))
	for _, row := range rows {
		items = append(items, documentRecord{
			ID: strconv.FormatInt(row.ID, 10), Filename: row.Name, Mime: row.Mime,
			SizeBytes: row.Size, Status: "ready",
		})
	}
	return inertia.Render("Starter/Documents", inertia.Props{
		"documents":  map[string]any{"items": items, "page": page, "per_page": 20, "total": total},
		"can_upload": true, "can_delete": manage,
	})
}

func StoreDocument(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := Require(r, user.ID, "documents.manage"); err != nil {
		return web.Fail(err)
	}
	var form struct {
		File *web.Upload `json:"file"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.File == nil {
		return web.Invalid("file", "Select a PDF, PNG, JPEG or WebP file up to 8 MB.")
	}
	if form.File.Size > maxDocumentSize {
		return web.Invalid("file", "The file is larger than 8 MB.")
	}
	mime := form.File.ContentType()
	if !allowedMimeTypes[mime] {
		return web.Invalid("file", "Only PDF, PNG, JPEG and WebP files are allowed.")
	}
	name := filepath.Base(form.File.Name)
	if name == "." || name == "/" || name == "" {
		name = "document"
	}
	storedName := newID() + "-" + strings.ReplaceAll(name, " ", "_")
	path, err := form.File.StoreAs(r, storage.Use("local"), "documents", storedName)
	if err != nil {
		return web.Fail(err)
	}
	if TenancyEnabled() && TenantID(r) == 0 {
		return web.Abort(403)
	}
	documentID, err := db.Table("starter_documents").InsertGetID(r, db.Values{
		"user_id": user.ID, "organization_id": TenantID(r), "name": name, "path": path,
		"mime": mime, "size": form.File.Size, "created_at": time.Now().UTC(),
	})
	if err != nil {
		return web.Fail(err)
	}
	_ = DispatchWebhook(r, TenantID(r), "document.uploaded", map[string]any{"document_id": documentID, "name": name})
	_ = Audit(r, user.ID, "document.upload", "document", 0, "success", `{"name":"`+name+`"}`)
	Flash(r, "Document uploaded.")
	return web.Back()
}

func DownloadDocument(r *web.Request) *web.Response {
	user := r.User[models.User]()
	id, err := r.PathInt("document")
	if err != nil {
		return web.Fail(err)
	}
	document, err := db.Table("starter_documents").Find[models.Document](r, id)
	if err != nil {
		return web.Fail(err)
	}
	manage, err := Can(r, user.ID, "documents.manage")
	if err != nil {
		return web.Fail(err)
	}
	if document.UserID != user.ID && !manage {
		return web.Abort(404)
	}
	if TenancyEnabled() && document.OrganizationID != TenantID(r) {
		return web.Abort(404)
	}
	return web.DiskDownload(storage.Use("local"), document.Path, document.Name)
}

func DeleteDocument(r *web.Request) *web.Response {
	user := r.User[models.User]()
	id, err := r.PathInt("document")
	if err != nil {
		return web.Fail(err)
	}
	document, err := db.Table("starter_documents").Find[models.Document](r, id)
	if err != nil {
		return web.Fail(err)
	}
	manage, err := Can(r, user.ID, "documents.manage")
	if err != nil {
		return web.Fail(err)
	}
	if document.UserID != user.ID && !manage {
		return web.Abort(404)
	}
	if TenancyEnabled() && document.OrganizationID != TenantID(r) {
		return web.Abort(404)
	}
	if _, err := db.Table("starter_documents").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	_ = storage.Use("local").Delete(r, document.Path)
	_ = Audit(r, user.ID, "document.delete", "document", id, "success", `{}`)
	Flash(r, "Document removed.")
	return web.Back()
}
