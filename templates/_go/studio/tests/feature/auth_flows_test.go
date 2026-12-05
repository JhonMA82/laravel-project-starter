package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestRegistrationIsClosedByDefault(t *testing.T) {
	tests.New(t).Get("/register").AssertNotFound()
}

func TestRegistrationCreatesAnActiveUserAndSignsIn(t *testing.T) {
	t.Setenv("STARTER_REGISTRATION", "true")
	client := tests.New(t)
	client.PostJSON("/register", map[string]any{
		"name": "New Member", "email": "new-member@example.com", "password": "a-very-long-temporary-password",
	}).AssertRedirect("/dashboard")
	var user models.User
	if err := db.Table("users").Where("email", "=", "new-member@example.com").FirstInto(client.Context(), &user); err != nil {
		t.Fatalf("user: %v", err)
	}
	if !user.Active {
		t.Fatal("registered user is not active")
	}
	client.Get("/email/verify").AssertOK().AssertInertia("Starter/Auth")
}

func TestRegistrationRejectsADuplicateEmail(t *testing.T) {
	t.Setenv("STARTER_REGISTRATION", "true")
	client := tests.New(t)
	client.PostJSON("/register", map[string]any{
		"name": "First", "email": "duplicate@example.com", "password": "a-very-long-temporary-password",
	}).AssertRedirect("/dashboard")
	client.NewBrowser().PostJSON("/register", map[string]any{
		"name": "Second", "email": "duplicate@example.com", "password": "a-very-long-temporary-password",
	}).AssertInvalid("email")
}

func TestForgotPasswordNeverRevealsWhetherAnAccountExists(t *testing.T) {
	client := tests.New(t)
	client.From("/forgot-password").WithoutRedirects().PostJSON("/forgot-password", map[string]any{"email": "missing@example.com"}).AssertRedirectBack()
	client.From("/forgot-password").PostJSON("/forgot-password", map[string]any{"email": "not-an-email"}).AssertInvalid("email")
}

func TestResetPageRendersForAValidLookingToken(t *testing.T) {
	tests.New(t).Get("/reset-password/a-token?email=member@example.com").AssertOK().AssertInertia("Starter/Auth")
}

func TestVerificationRoutesRequireAuthentication(t *testing.T) {
	client := tests.New(t)
	client.Get("/email/verify").AssertRedirect("/login")
	client.Get("/email/verify/1/hash").AssertRedirect("/login")
}
