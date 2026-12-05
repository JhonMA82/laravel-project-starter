package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/db"

	laravel "go.laravel.com"

	"app/models"
	"app/starter"
	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}

func TestBearerTokenAuthenticatesTheVersionedAPI(t *testing.T) {
	client := tests.New(t)
	if err := starter.EnsureAdmin(client.Context(), "API Admin", "api@example.com", "a-very-long-temporary-password"); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	var user models.User
	if err := db.Table("users").Where("email", "=", "api@example.com").FirstInto(client.Context(), &user); err != nil {
		t.Fatalf("find admin: %v", err)
	}
	response := client.ActingAs(&user).PostJSON("/settings/api-tokens", map[string]any{
		"label": "Reporting", "purpose": "documents.read",
	}).AssertOK()
	var issued struct {
		ID         string `json:"id"`
		Credential string `json:"credential"`
	}
	if err := json.Unmarshal([]byte(response.Body), &issued); err != nil {
		t.Fatalf("decode token: %v", err)
	}
	if issued.Credential == "" {
		t.Fatalf("no credential: %s", response.Body)
	}
	authorized := client.WithToken(issued.Credential)
	authorized.GetJSON("/api/v1/me").AssertOK().AssertJSONPath("email", user.Email)
	authorized.GetJSON("/api/v1/documents").AssertOK().AssertJSONPath("data", []any{})

	client.WithToken("not-a-token").GetJSON("/api/v1/me").AssertUnauthorized()
	client.GetJSON("/api/v1/me").AssertUnauthorized()

	client.ActingAs(&user).Delete("/settings/api-tokens/" + issued.ID).AssertOK()
	authorized.GetJSON("/api/v1/me").AssertUnauthorized()
}
