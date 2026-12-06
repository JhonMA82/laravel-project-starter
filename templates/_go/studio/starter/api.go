package starter

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
	"app/tenant"
)

// APIAuthenticate accepts a bearer credential issued from /settings/api-tokens
// with the documents.read purpose. It never falls back to a browser session.
func APIAuthenticate(r *web.Request, next web.Next) *web.Response {
	header := r.Header.Get("Authorization")
	scheme, credential, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(credential) == "" {
		return web.JSON(map[string]string{"message": "Unauthenticated."}).WithStatus(http.StatusUnauthorized)
	}
	token, err := db.Table("starter_api_tokens").
		Where("token_hash", "=", hashToken(strings.TrimSpace(credential))).
		Where("purpose", "=", "documents.read").
		WhereNull("revoked_at").
		Where("expires_at", ">", time.Now().UTC()).
		First[models.APIToken](r)
	if err != nil {
		return web.JSON(map[string]string{"message": "Unauthenticated."}).WithStatus(http.StatusUnauthorized)
	}
	user, err := db.Table("users").Where("id", "=", token.UserID).First[models.User](r)
	if err != nil || !user.Active {
		return web.JSON(map[string]string{"message": "Unauthenticated."}).WithStatus(http.StatusUnauthorized)
	}
	if token.OrganizationID > 0 {
		if _, err := organizationRole(r, token.UserID, token.OrganizationID); err != nil {
			return web.JSON(map[string]string{"message": "Unauthenticated."}).WithStatus(http.StatusUnauthorized)
		}
	}
	ctx := auth.WithUser(r.Context(), &user)
	ctx = contextWithTenant(ctx, token.OrganizationID)
	var response *web.Response
	if err := tenant.WithDBTenant(ctx, token.OrganizationID, func(txCtx context.Context) error {
		_ = Audit(txCtx, user.ID, "api.request", "api_token", 0, "success", `{"purpose":"documents.read"}`)
		response = next(r.WithContext(txCtx))
		return nil
	}); err != nil {
		return web.Fail(err)
	}
	return response
}

// MeAPI returns the authenticated API identity.
func MeAPI(r *web.Request) *web.Response {
	user := r.User[models.User]()
	return web.JSON(map[string]any{
		"id": user.ID, "name": user.Name, "email": user.Email, "organization_id": TenantID(r),
	})
}

// DocumentsAPI lists the documents the token owner may read.
func DocumentsAPI(r *web.Request) *web.Response {
	user := r.User[models.User]()
	query := db.Table("starter_documents").Where("user_id", "=", user.ID)
	if TenancyEnabled() {
		query = query.Where("organization_id", "=", TenantID(r))
	}
	documents, err := query.OrderByDesc("created_at").Limit(100).Get[models.Document](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": documents})
}
