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
	if TenancyEnabled() {
		organizations, err := OrganizationsFor(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		metrics = append(metrics, map[string]any{"label": "Organizations", "value": len(organizations), "href": "/organizations"})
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
		auditBase := db.Table("audit_events")
		if TenancyEnabled() && TenantID(r) != 0 {
			auditBase = auditBase.Where("organization_id", "=", TenantID(r))
		}
		if count, err := auditBase.Count(r); err == nil {
			metrics = append(metrics, map[string]any{"label": "Audit events", "value": count, "href": "/audit"})
		}
		entries, err := auditBase.OrderByDesc("occurred_at").Limit(6).Get[models.AuditEvent](r)
		if err == nil {
			for _, entry := range entries {
				activity = append(activity, map[string]any{
					"action": entry.Action, "resource": entry.Resource, "created_at": entry.OccurredAt,
				})
			}
		}
	}
	if has("documents.read") {
		documentBase := db.Table("starter_documents")
		if TenancyEnabled() && TenantID(r) != 0 {
			documentBase = documentBase.Where("organization_id", "=", TenantID(r))
		}
		if count, err := documentBase.Count(r); err == nil {
			metrics = append(metrics, map[string]any{"label": "Documents", "value": count, "href": "/documents"})
		}
	}
	return inertia.Render("Starter/Dashboard", inertia.Props{
		"metrics": metrics, "activity": activity,
		"requires_organization": TenancyEnabled() && TenantID(r) == 0,
	})
}

func ShowComponents(r *web.Request) *web.Response {
	return inertia.Render("Starter/Components", inertia.Props{})
}
