package starter

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Dashboard(r *web.Request) *web.Response {
	user := r.User[models.User]()
	metrics := []map[string]any{}
	activity := []map[string]any{}
	has := func(permission string) bool {
		allowed, err := Can(r, user.ID, permission)
		return err == nil && allowed
	}
	if has("users.read") || has("users.manage") {
		if count, err := db.Table("users").Count(r); err == nil {
			metrics = append(metrics, map[string]any{"label": "Users", "value": count, "href": "/admin/users"})
		}
	}
	if has("roles.manage") {
		if count, err := db.Table("access_roles").Count(r); err == nil {
			metrics = append(metrics, map[string]any{"label": "Roles", "value": count, "href": "/admin/roles"})
		}
	}
	if has("audit.read") {
		if count, err := db.Table("audit_events").Count(r); err == nil {
			metrics = append(metrics, map[string]any{"label": "Audit events", "value": count, "href": "/audit"})
		}
		entries, err := db.Table("audit_events").OrderByDesc("occurred_at").Limit(6).Get[models.AuditEvent](r)
		if err == nil {
			for _, entry := range entries {
				activity = append(activity, map[string]any{
					"action": entry.Action, "resource": entry.Resource, "created_at": entry.OccurredAt,
				})
			}
		}
	}
	if has("documents.read") {
		if count, err := db.Table("starter_documents").Count(r); err == nil {
			metrics = append(metrics, map[string]any{"label": "Documents", "value": count, "href": "/documents"})
		}
	}
	return inertia.Render("Starter/Dashboard", inertia.Props{"metrics": metrics, "activity": activity})
}

func ShowComponents(r *web.Request) *web.Response {
	return inertia.Render("Starter/Components", inertia.Props{})
}
