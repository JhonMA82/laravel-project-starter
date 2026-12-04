package starter

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type auditFilters struct {
	Q        any `json:"q"`
	Action   any `json:"action"`
	Resource any `json:"resource"`
	Actor    any `json:"actor"`
	Outcome  any `json:"outcome"`
}

func auditQuery(r *web.Request) *db.Query {
	query := r.URL.Query()
	base := db.Table("audit_events")
	if TenancyEnabled() && TenantID(r) != 0 {
		base = base.Where("organization_id", "=", TenantID(r))
	}
	if value := strings.TrimSpace(query.Get("q")); value != "" {
		pattern := "%" + value + "%"
		base = base.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("action", pattern, false).
				OrWhereLike("resource", pattern, false).
				OrWhereLike("changes", pattern, false).
				OrWhereLike("correlation_id", pattern, false)
		})
	}
	if value := query.Get("action"); value != "" {
		base = base.Where("action", "=", value)
	}
	if value := query.Get("resource"); value != "" {
		base = base.Where("resource", "=", value)
	}
	if value := query.Get("outcome"); value != "" {
		base = base.Where("outcome", "=", value)
	}
	if value := query.Get("actor"); value != "" {
		if actor, err := strconv.ParseInt(value, 10, 64); err == nil {
			base = base.Where("actor_id", "=", actor)
		}
	}
	if value := query.Get("resource_id"); value != "" {
		if resourceID, err := strconv.ParseInt(value, 10, 64); err == nil {
			base = base.Where("resource_id", "=", resourceID)
		}
	}
	return base
}

func ShowAudit(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	allowed, err := Can(r, actor.ID, "audit.read")
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(403)
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	base := auditQuery(r)
	total, err := base.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := base.OrderByDesc("occurred_at").ForPage(page, 25).Get[models.AuditEvent](r)
	if err != nil {
		return web.Fail(err)
	}
	filters := auditFilters{
		Q:        nullable(r.URL.Query().Get("q")),
		Action:   nullable(r.URL.Query().Get("action")),
		Resource: nullable(r.URL.Query().Get("resource")),
		Actor:    nullableNumber(r.URL.Query().Get("actor")),
		Outcome:  nullable(r.URL.Query().Get("outcome")),
	}
	return inertia.Render("Starter/Audit", inertia.Props{
		"entries": entries, "filters": filters, "total": total, "page": page,
		"per_page": 25, "can_export": true,
	})
}

func ExportAudit(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	if err := Require(r, actor.ID, "audit.read"); err != nil {
		return web.Fail(err)
	}
	entries, err := auditQuery(r).OrderByDesc("occurred_at").Limit(5000).Get[models.AuditEvent](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.StreamDownload("audit.csv", func(w io.Writer) error {
		writer := csv.NewWriter(w)
		if err := writer.Write([]string{"id", "occurred_at", "actor_id", "action", "resource", "resource_id", "outcome", "correlation_id", "changes"}); err != nil {
			return err
		}
		for _, entry := range entries {
			if err := writer.Write([]string{
				strconv.FormatInt(entry.ID, 10), entry.OccurredAt.Format("2006-01-02T15:04:05Z07:00"),
				strconv.FormatInt(entry.ActorID, 10), entry.Action, entry.Resource,
				strconv.FormatInt(entry.ResourceID, 10), entry.Outcome, entry.CorrelationID, entry.Changes,
			}); err != nil {
				return err
			}
		}
		writer.Flush()
		return writer.Error()
	})
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableNumber(value string) any {
	if value == "" {
		return nil
	}
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil
	}
	return number
}
