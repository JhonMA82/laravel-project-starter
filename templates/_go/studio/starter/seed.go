package starter

import (
	"context"
	"fmt"
	"strings"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// EnsureAdmin creates the first administrator and the Spatie Permission roles.
// It never overwrites an existing user's password.
func EnsureAdmin(ctx context.Context, name, email, password string) error {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" || email == "" || len(password) < 16 {
		return fmt.Errorf("STARTER_ADMIN_NAME, STARTER_ADMIN_EMAIL and a password of at least 16 bytes are required")
	}
	registrar := permission.From(ctx)
	if _, err := registrar.FindOrCreateRole(ctx, "super-admin", permissionGuard); err != nil {
		return err
	}
	if _, err := registrar.FindOrCreatePermission(ctx, "*", permissionGuard); err != nil {
		return err
	}
	if err := registrar.GivePermissionToRole(ctx, permission.Name("super-admin"), permissionGuard, permission.Name("*")); err != nil {
		return err
	}
	adminPermissions := []string{"users.read", "users.manage", "roles.manage", "audit.read", "documents.read", "documents.manage", "notifications.read", "api-tokens.manage"}
	if Capabilities()["approvals"] {
		adminPermissions = append(adminPermissions, "enterprise.read", "enterprise.approve", "enterprise.export", "enterprise.manage")
	}
	adminPermissions = append(adminPermissions, GeneratedPermissions...)
	if _, err := registrar.FindOrCreateRole(ctx, "admin", permissionGuard); err != nil {
		return err
	}
	for _, grant := range adminPermissions {
		if _, err := registrar.FindOrCreatePermission(ctx, grant, permissionGuard); err != nil {
			return err
		}
		if err := registrar.GivePermissionToRole(ctx, permission.Name("admin"), permissionGuard, permission.Name(grant)); err != nil {
			return err
		}
	}
	var user models.User
	err := db.Table("users").Where("email", "=", email).FirstInto(ctx, &user)
	if db.IsNotFound(err) {
		hashed, hashErr := hash.Make(ctx, password)
		if hashErr != nil {
			return hashErr
		}
		user = models.User{Name: name, Email: email, Password: hashed, Active: true, Locale: "en", Timezone: "UTC"}
		if createErr := model.Create(ctx, &user); createErr != nil {
			return createErr
		}
	} else if err != nil {
		return err
	}
	if err := permission.AssignRole(ctx, &user, permission.Name("super-admin"), permission.Name("admin")); err != nil {
		return err
	}
	if TenancyEnabled() {
		memberships, err := db.Table("starter_memberships").Where("user_id", "=", user.ID).Count(ctx)
		if err != nil {
			return err
		}
		if memberships == 0 {
			organization := models.Organization{
				Name: name + " Organization", Slug: slugifyOrganization(ctx, name+" Organization"),
				OwnerID: user.ID, Timezone: "UTC", Locale: "en",
				PlanKey: "starter", SubscriptionState: "active",
			}
			if err := model.Create(ctx, &organization); err != nil {
				return err
			}
			if err := db.Table("starter_memberships").Insert(ctx, db.Values{
				"organization_id": organization.ID, "user_id": user.ID, "role": "owner", "created_at": nowUTC(),
			}); err != nil {
				return err
			}
		}
	}
	return Audit(ctx, user.ID, "admin.bootstrap", "user", user.ID, "success", `{}`)
}

// EnsurePreference creates the default appearance row for a user.
func EnsurePreference(ctx context.Context, userID int64) error {
	exists, err := db.Table("starter_preferences").Where("user_id", "=", userID).Exists(ctx)
	if err != nil || exists {
		return err
	}
	return db.Table("starter_preferences").Insert(ctx, db.Values{
		"user_id": userID, "theme": "system", "locale": "en", "timezone": "UTC",
		"email_notifications": true, "updated_at": nowUTC(),
	})
}
