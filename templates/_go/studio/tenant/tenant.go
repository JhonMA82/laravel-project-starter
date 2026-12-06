// Package tenant scopes PostgreSQL work to one organization for row-level
// security.
package tenant

import (
	"context"
	"strconv"

	"go.laravel.com/db"
)

// WithDBTenant runs fn inside a transaction whose PostgreSQL session carries
// organizationID, so row-level security policies apply to every query fn runs.
// The setting is transaction-local and never survives in a pooled connection.
//
// Outside PostgreSQL, or for scope 0, it calls fn directly: SQLite and MySQL
// rely on the application predicates, and scope 0 is the global scope that the
// policies treat as unset.
func WithDBTenant(ctx context.Context, organizationID int64, fn func(context.Context) error) error {
	if organizationID <= 0 || db.From(ctx).Dialect() != db.Postgres {
		return fn(ctx)
	}
	return db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, "select set_config('app.organization_id', ?, true)", strconv.FormatInt(organizationID, 10)); err != nil {
			return err
		}
		return fn(txCtx)
	})
}
