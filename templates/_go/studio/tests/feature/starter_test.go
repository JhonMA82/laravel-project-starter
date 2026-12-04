package feature_test

import (
	"testing"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/starter"
	"app/tests"
)

func TestGuestsAreRedirectedFromTheDashboard(t *testing.T) {
	tests.New(t).Get("/dashboard").AssertRedirect("/login")
}

func TestTheLoginPageRenders(t *testing.T) {
	tests.New(t).Get("/login").AssertOK().AssertInertia("Starter/Auth")
}

func TestAUserWithoutPermissionsCannotOpenAdmin(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, "viewer@example.com")
	client.ActingAs(&user).Get("/admin/users").AssertForbidden()
}

func TestAnAdminCanOpenUsers(t *testing.T) {
	client := tests.New(t)
	if err := starter.EnsureAdmin(client.Context(), "Admin", "admin@example.com", "a-very-long-temporary-password"); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	var user models.User
	if err := db.Table("users").Where("email", "=", "admin@example.com").FirstInto(client.Context(), &user); err != nil {
		t.Fatalf("find admin: %v", err)
	}
	client.ActingAs(&user).Get("/admin/users").AssertOK().AssertInertia("Starter/Users")
}

func TestANonAdminCannotCreateUsers(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, "member@example.com")
	client.ActingAs(&user).Post("/admin/users", nil).AssertForbidden()
}

func createUser(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()
	hashed, err := hash.Make(client.Context(), "a-very-long-temporary-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	user := models.User{
		Name: "Test User", Email: email, Password: hashed, Active: true,
		Locale: "en", Timezone: "UTC",
	}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

func TestOrganizationRoutesAreDisabledForAdmin(t *testing.T) {
	if starter.TenancyEnabled() {
		t.Skip("tenancy is enabled for this profile")
	}
	client := tests.New(t)
	user := createUser(t, client, "admin-routes@example.com")
	client.ActingAs(&user).Get("/organizations").AssertNotFound()
	client.ActingAs(&user).Post("/organizations", nil).AssertNotFound()
}

func TestAdminUsesSpatiePermissionTables(t *testing.T) {
	client := tests.New(t)
	if err := starter.EnsureAdmin(client.Context(), "Admin", "spatie@example.com", "a-very-long-temporary-password"); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	roles, err := db.Table("roles").Count(client.Context())
	if err != nil || roles < 2 {
		t.Fatalf("roles = %d, err = %v", roles, err)
	}
	assignments, err := db.Table("model_has_roles").Count(client.Context())
	if err != nil || assignments < 1 {
		t.Fatalf("model_has_roles = %d, err = %v", assignments, err)
	}
}

func TestRoleCrudAndAssignmentUseSpatie(t *testing.T) {
	client := tests.New(t)
	if err := starter.EnsureAdmin(client.Context(), "Admin", "roles@example.com", "a-very-long-temporary-password"); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	var admin models.User
	if err := db.Table("users").Where("email", "=", "roles@example.com").FirstInto(client.Context(), &admin); err != nil {
		t.Fatalf("admin: %v", err)
	}
	adminClient := client.ActingAs(&admin)
	adminClient.WithoutRedirects().PostJSON("/admin/roles", map[string]any{
		"name": "reader", "permissions": []string{"documents.read"},
	}).AssertFound()
	var role permission.Role
	if err := db.Table("roles").Where("name", "=", "reader").FirstInto(client.Context(), &role); err != nil {
		t.Fatalf("role: %v", err)
	}
	member := createUser(t, client, "reader@example.com")
	adminClient.WithoutRedirects().PutJSON("/admin/users/"+itoa64(member.ID)+"/roles", map[string]any{
		"role_ids": []int64{role.ID},
	}).AssertFound()
	readerClient := client.ActingAs(&member)
	readerClient.Get("/documents").AssertOK()
	readerClient.Get("/admin/users").AssertForbidden()
	adminClient.WithoutRedirects().Delete("/admin/roles/" + itoa64(role.ID)).AssertFound()
}
