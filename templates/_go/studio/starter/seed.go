package starter

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// EnsureAdmin creates the first administrator and the protected super-admin
// role. It never overwrites an existing user's password.
func EnsureAdmin(ctx context.Context, name, email, password string) error {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" || email == "" || len(password) < 16 {
		return fmt.Errorf("STARTER_ADMIN_NAME, STARTER_ADMIN_EMAIL and a password of at least 16 bytes are required")
	}
	superRole, err := ensureRole(ctx, "super-admin", true, []string{"*"})
	if err != nil {
		return err
	}
	adminPermissions := []string{"users.read", "users.manage", "roles.manage", "audit.read", "documents.read", "documents.manage", "notifications.read", "api-tokens.manage"}
	if Capabilities()["approvals"] {
		adminPermissions = append(adminPermissions, "enterprise.read", "enterprise.approve", "enterprise.export")
	}
	adminRole, err := ensureRole(ctx, "admin", false, adminPermissions)
	if err != nil {
		return err
	}
	var user models.User
	err = db.Table("users").Where("email", "=", email).FirstInto(ctx, &user)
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
	for _, role := range []models.Role{superRole, adminRole} {
		exists, err := db.Table("access_assignments").Where("role_id", "=", role.ID).Where("user_id", "=", user.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			if err := db.Table("access_assignments").Insert(ctx, db.Values{"role_id": role.ID, "user_id": user.ID}); err != nil {
				return err
			}
		}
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

func ensureRole(ctx context.Context, name string, protected bool, permissions []string) (models.Role, error) {
	var role models.Role
	err := db.Table("access_roles").Where("name", "=", name).FirstInto(ctx, &role)
	if db.IsNotFound(err) {
		role = models.Role{Name: name, Protected: protected}
		if err := model.Create(ctx, &role); err != nil {
			return models.Role{}, err
		}
	} else if err != nil {
		return models.Role{}, err
	}
	for _, permission := range permissions {
		exists, err := db.Table("access_permissions").Where("role_id", "=", role.ID).Where("permission", "=", permission).Exists(ctx)
		if err != nil {
			return models.Role{}, err
		}
		if !exists {
			if err := db.Table("access_permissions").Insert(ctx, db.Values{"role_id": role.ID, "permission": permission}); err != nil {
				return models.Role{}, err
			}
		}
	}
	return role, nil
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
