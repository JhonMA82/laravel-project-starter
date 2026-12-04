// Package starter implements the Studio Admin capabilities on Laravel Go.
package starter

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// Capabilities returns the capability ids enabled by the generated profile.
func Capabilities() map[string]bool {
	profile := currentProfile()
	out := map[string]bool{}
	add := func(values ...string) {
		for _, value := range values {
			out[value] = true
		}
	}
	add("identity", "users", "rbac", "audit", "documents", "notifications", "preferences", "api")
	switch profile {
	case "saas", "enterprise":
		add("organizations", "tenancy")
	}
	if profile == "enterprise" {
		add("approvals", "exports", "webhooks", "operations")
	}
	return out
}

var (
	profileOnce sync.Once
	profileName string
)

func configValue(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return config.ReadEnv(config.Root()).String(key, fallback)
}

func currentProfile() string {
	profileOnce.Do(func() {
		profileName = strings.ToLower(configValue("STARTER_PROFILE", "admin"))
	})
	return profileName
}

// Flash stores a short status message for the next Inertia page.
func Flash(r *web.Request, message string) {
	if r.HasSession() {
		r.Session().Flash("status", message)
	}
}

// Share builds the props every page receives.
func Share(r *web.Request) (inertia.Props, error) {
	status := any(nil)
	if r.HasSession() {
		status = r.Session().Get("status")
	}
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": status,
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		props["_starter"] = nil
		return props, nil
	}
	user := r.User[models.User]()
	if user == nil || !user.Active {
		props["_starter"] = nil
		return props, nil
	}
	shell, err := shellProps(r, user)
	if err != nil {
		return nil, err
	}
	props["_starter"] = shell
	return props, nil
}

func shellProps(r *web.Request, user *models.User) (map[string]any, error) {
	permissions, err := EffectivePermissions(r, user.ID)
	if err != nil {
		return nil, err
	}
	preference, err := PreferencesFor(r, user)
	if err != nil {
		return nil, err
	}
	unread, err := UnreadCount(r, user.ID)
	if err != nil {
		return nil, err
	}
	organizations, err := OrganizationsFor(r, user.ID)
	if err != nil {
		return nil, err
	}
	tenant, err := ActiveOrganization(r, user.ID)
	if err != nil {
		return nil, err
	}
	var tenantProp any
	if tenant != nil {
		tenantProp = tenant
	}
	items := navigation(permissions)
	return map[string]any{
		"user":                 map[string]any{"id": user.ID, "name": user.Name, "email": user.Email},
		"permissions":          permissions,
		"tenant":               tenantProp,
		"organizations":        organizations,
		"navigation":           items,
		"appearance":           preference,
		"unread_notifications": unread,
	}, nil
}

func navigation(permissions []string) []map[string]string {
	has := func(permission string) bool {
		for _, value := range permissions {
			if value == "*" || value == permission {
				return true
			}
		}
		return false
	}
	items := []map[string]string{{"label": "Dashboard", "href": "/dashboard", "icon": "dashboard"}}
	if has("organizations.read") {
		items = append(items, map[string]string{"label": "Organizations", "href": "/organizations", "icon": "organizations"})
	}
	if has("platform.organizations.manage") {
		items = append(items, map[string]string{"label": "Platform", "href": "/platform/organizations", "icon": "settings"})
	}
	if has("users.read") || has("users.manage") {
		items = append(items, map[string]string{"label": "Users", "href": "/admin/users", "icon": "users"})
	}
	if has("roles.manage") {
		items = append(items, map[string]string{"label": "Roles", "href": "/admin/roles", "icon": "roles"})
	}
	if has("documents.read") {
		items = append(items, map[string]string{"label": "Documents", "href": "/documents", "icon": "files"})
	}
	if has("audit.read") {
		items = append(items, map[string]string{"label": "Audit log", "href": "/audit", "icon": "settings"})
	}
	if has("api-tokens.manage") {
		items = append(items, map[string]string{"label": "API tokens", "href": "/settings/api-tokens", "icon": "settings"})
	}
	if has("enterprise.read") {
		items = append(items, map[string]string{"label": "Enterprise", "href": "/enterprise", "icon": "settings"})
	}
	// starter:pages
	items = append(items,
		map[string]string{"label": "Notifications", "href": "/notifications", "icon": "notifications"},
		map[string]string{"label": "Account", "href": "/settings/account", "icon": "settings"},
		map[string]string{"label": "Appearance", "href": "/settings/appearance", "icon": "settings"},
		map[string]string{"label": "Components", "href": "/components", "icon": "settings"},
	)
	return items
}

// Permissions returns the Spatie Permission grants for one user.
func Permissions(ctx context.Context, userID int64) ([]string, error) {
	user, err := db.Table("users").Find[models.User](ctx, userID)
	if err != nil {
		return nil, err
	}
	grants, err := permission.For(ctx, &user, permissionGuard)
	if err != nil {
		return nil, err
	}
	granted, err := grants.AllPermissions(ctx)
	if err != nil {
		return nil, err
	}
	permissions := make([]string, 0, len(granted))
	for _, grant := range granted {
		permissions = append(permissions, grant.Name)
	}
	return permissions, nil
}

// Can reports whether the user carries a permission.
func Can(ctx context.Context, userID int64, permission string) (bool, error) {
	permissions, err := EffectivePermissions(ctx, userID)
	if err != nil {
		return false, err
	}
	for _, value := range permissions {
		if value == "*" || value == permission {
			return true, nil
		}
	}
	return false, nil
}

// Require returns a 403 when the user lacks a permission.
func Require(ctx context.Context, userID int64, permission string) error {
	allowed, err := Can(ctx, userID, permission)
	if err != nil {
		return err
	}
	if !allowed {
		return web.Errorf(403, "You do not have permission to perform this action.")
	}
	return nil
}

// Audit records one functional action. Audit failures are reported to the
// caller, which decides whether the main action still succeeds.
func Audit(ctx context.Context, actorID int64, action, resource string, resourceID int64, outcome, changes string) error {
	return db.Table("audit_events").Insert(ctx, db.Values{
		"organization_id": TenantID(ctx),
		"actor_id":        actorID,
		"action":          action,
		"resource":        resource,
		"resource_id":     resourceID,
		"outcome":         outcome,
		"changes":         changes,
		"correlation_id":  correlationID(),
		"ip":              "",
		"occurred_at":     time.Now().UTC(),
	})
}

func correlationID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

func hashToken(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func nowUTC() time.Time { return time.Now().UTC() }

func itoa(value int64) string { return strconv.FormatInt(value, 10) }

func newID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}
