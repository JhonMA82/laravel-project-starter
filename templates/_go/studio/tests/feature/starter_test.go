package feature_test

import (
	"testing"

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
