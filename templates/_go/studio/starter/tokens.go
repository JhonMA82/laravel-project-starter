package starter

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func ShowTokens(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := Require(r, user.ID, "api-tokens.manage"); err != nil {
		return web.Fail(err)
	}
	tokens, err := db.Table("starter_api_tokens").
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		Get[models.APIToken](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Starter/ApiTokens", inertia.Props{
		"tokens": tokens, "webhooks_enabled": Capabilities()["webhooks"],
	})
}

type issueTokenForm struct {
	Label   string `json:"label"`
	Purpose string `json:"purpose"`
}

func IssueToken(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := Require(r, user.ID, "api-tokens.manage"); err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[issueTokenForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Label = strings.TrimSpace(form.Label)
	if form.Label == "" || len(form.Label) > 100 {
		return web.Invalid("label", "The label is required.")
	}
	if form.Purpose != "documents.read" && form.Purpose != "webhook" {
		return web.Invalid("purpose", "The purpose is not supported.")
	}
	if form.Purpose == "webhook" && !Capabilities()["webhooks"] {
		return web.Invalid("purpose", "Webhook credentials are not enabled for this profile.")
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}
	credential := base64.RawURLEncoding.EncodeToString(raw)
	secret := ""
	if form.Purpose == "webhook" {
		encrypted, err := crypt.EncryptString(r, credential)
		if err != nil {
			return web.Fail(err)
		}
		secret = encrypted
	}
	token := models.APIToken{
		ID: newID(), UserID: user.ID, OrganizationID: TenantID(r), Label: form.Label,
		Purpose: form.Purpose, TokenHash: hashToken(credential), SigningSecret: secret,
		ExpiresAt: time.Now().UTC().AddDate(0, 6, 0),
	}
	if err := db.Table("starter_api_tokens").Insert(r, db.Values{
		"id": token.ID, "user_id": token.UserID, "organization_id": token.OrganizationID,
		"label": token.Label, "purpose": token.Purpose, "token_hash": token.TokenHash,
		"signing_secret": token.SigningSecret, "expires_at": token.ExpiresAt,
		"created_at": time.Now().UTC(),
	}); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, user.ID, "api-token.issue", "api_token", 0, "success", `{"label":"`+token.Label+`"}`)
	return web.JSON(map[string]any{"id": token.ID, "credential": credential, "purpose": token.Purpose})
}

func RevokeToken(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := Require(r, user.ID, "api-tokens.manage"); err != nil {
		return web.Fail(err)
	}
	id := r.PathValue("token")
	if _, err := db.Table("starter_api_tokens").
		Where("id", "=", id).
		Where("user_id", "=", user.ID).
		Update(r, db.Values{"revoked_at": time.Now().UTC()}); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, user.ID, "api-token.revoke", "api_token", 0, "success", `{}`)
	Flash(r, "Credential revoked.")
	return web.Back()
}
