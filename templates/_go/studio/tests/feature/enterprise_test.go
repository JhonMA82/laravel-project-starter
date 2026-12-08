package feature_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/starter"
	"app/tenant"
	"app/tests"
)

func TestApprovalsAreRequestedAndDecided(t *testing.T) {
	base, admin, _, _ := enterpriseClients(t)
	admin.WithoutRedirects().PostJSON("/enterprise/approvals", map[string]any{"title": "Budget"}).AssertFound()
	admin.Get("/enterprise").AssertOK().AssertInertia("Starter/Enterprise").
		AssertProp("approvals.0.title", "Budget").
		AssertProp("approvals.0.status", "waiting")
	var approval models.Approval
	if err := db.Table("starter_approvals").Where("subject", "=", "Budget").FirstInto(base.Context(), &approval); err != nil {
		t.Fatalf("approval: %v", err)
	}
	admin.WithoutRedirects().PostJSON("/enterprise/approvals/"+strconv.FormatInt(approval.ID, 10)+"/decision", map[string]any{"decision": "approved"}).AssertFound()
	admin.Get("/enterprise").AssertOK().AssertProp("approvals.0.status", "approved")
}

func TestOnlyApproversCanDecideAnApproval(t *testing.T) {
	base, admin, _, organization := enterpriseClients(t)
	admin.WithoutRedirects().PostJSON("/enterprise/approvals", map[string]any{"title": "Budget"}).AssertFound()
	var approval models.Approval
	if err := db.Table("starter_approvals").Where("subject", "=", "Budget").FirstInto(base.Context(), &approval); err != nil {
		t.Fatalf("approval: %v", err)
	}
	member := createUser(t, base, "member@example.com")
	if err := db.Table("starter_memberships").Insert(base.Context(), db.Values{
		"organization_id": organization.ID, "user_id": member.ID, "role": "member", "created_at": time.Now().UTC(),
	}); err != nil {
		t.Fatalf("membership: %v", err)
	}
	memberClient := base.ActingAs(&member)
	memberClient.Get("/enterprise").AssertOK().AssertProp("can_approve", false)
	memberClient.WithoutRedirects().PostJSON("/enterprise/approvals/"+strconv.FormatInt(approval.ID, 10)+"/decision", map[string]any{"decision": "approved"}).AssertForbidden()
}

func TestDocumentExportProducesAReadyCSV(t *testing.T) {
	base, admin, user, organization := enterpriseClients(t)
	addDocument(t, base, organization.ID, user.ID, "report.pdf")
	admin.WithoutRedirects().PostJSON("/enterprise/exports", map[string]any{}).AssertFound()
	var export models.Export
	if err := db.Table("starter_exports").Where("organization_id", "=", organization.ID).FirstInto(base.Context(), &export); err != nil {
		t.Fatalf("export: %v", err)
	}
	admin.Get("/enterprise").AssertOK().AssertProp("exports.0.status", "ready")
	admin.Get("/enterprise/exports/"+strconv.FormatInt(export.ID, 10)+"/download").
		AssertOK().AssertHeaderContains("Content-Disposition", "documents-")
}

func TestSignedWebhookIsAcceptedOnce(t *testing.T) {
	base, admin, _, organization := enterpriseClients(t)
	issued := admin.PostJSON("/settings/api-tokens", map[string]any{"label": "Hooks", "purpose": "webhook"}).
		AssertOK().JSON[map[string]any]()
	tokenID, _ := issued["id"].(string)
	credential, _ := issued["credential"].(string)
	if tokenID == "" || credential == "" {
		t.Fatalf("token response = %#v", issued)
	}
	body := `{"event":"order.created"}`
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(credential))
	mac.Write([]byte(timestamp + "." + body))
	signature := hex.EncodeToString(mac.Sum(nil))
	webhook := base.WithHeader("X-Webhook-Timestamp", timestamp).
		WithHeader("X-Webhook-Event-Id", "evt-1").
		WithHeader("X-Webhook-Topic", "orders").
		WithHeader("X-Webhook-Signature", "sha256="+signature)
	webhook.PostBody("/api/v1/webhooks/"+tokenID, "application/json", []byte(body)).AssertAccepted()
	webhook.PostBody("/api/v1/webhooks/"+tokenID, "application/json", []byte(body)).AssertConflict()
	count, err := db.Table("starter_webhook_inbox").Where("organization_id", "=", organization.ID).Count(base.Context())
	if err != nil || count != 1 {
		t.Fatalf("webhook inbox count = %d, err = %v", count, err)
	}
}

func TestAWebhookWithABadSignatureIsRejected(t *testing.T) {
	base, admin, _, _ := enterpriseClients(t)
	issued := admin.PostJSON("/settings/api-tokens", map[string]any{"label": "Hooks", "purpose": "webhook"}).
		AssertOK().JSON[map[string]any]()
	tokenID, _ := issued["id"].(string)
	base.WithHeader("X-Webhook-Timestamp", strconv.FormatInt(time.Now().Unix(), 10)).
		WithHeader("X-Webhook-Event-Id", "evt-bad").
		WithHeader("X-Webhook-Topic", "orders").
		WithHeader("X-Webhook-Signature", "sha256=deadbeef").
		PostBody("/api/v1/webhooks/"+tokenID, "application/json", []byte(`{"ok":true}`)).
		AssertUnauthorized()
}

func TestAnotherTenantCannotSeeEnterpriseRecords(t *testing.T) {
	base, admin, _, _ := enterpriseClients(t)
	admin.WithoutRedirects().PostJSON("/enterprise/approvals", map[string]any{"title": "Secret"}).AssertFound()
	var approval models.Approval
	if err := db.Table("starter_approvals").Where("subject", "=", "Secret").FirstInto(base.Context(), &approval); err != nil {
		t.Fatalf("approval: %v", err)
	}
	other := createUser(t, base, "other@example.com")
	otherOrg := createOrganization(t, base, "Other", other.ID)
	addMembership(t, base, otherOrg.ID, other.ID, "owner")
	otherClient := base.ActingAs(&other)
	otherClient.Get("/enterprise").AssertOK().AssertProp("approvals", []map[string]any{})
	otherClient.WithoutRedirects().PostJSON("/enterprise/approvals/"+strconv.FormatInt(approval.ID, 10)+"/decision", map[string]any{"decision": "approved"}).AssertNotFound()
}

// enterpriseClients returns the base client, an admin client, and the seeded
// administrator and organization. Keeping the base client unauthenticated lets
// each test create a different acting user without nesting contexts.
func enterpriseClients(t *testing.T) (*laraveltest.Client, *laraveltest.Client, models.User, models.Organization) {
	t.Helper()
	if !starter.Capabilities()["approvals"] {
		t.Skip("enterprise capabilities are disabled for this profile")
	}
	base := tests.New(t)
	if err := starter.EnsureAdmin(base.Context(), "Admin", "enterprise@example.com", "a-very-long-temporary-password"); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	var user models.User
	if err := db.Table("users").Where("email", "=", "enterprise@example.com").FirstInto(base.Context(), &user); err != nil {
		t.Fatalf("admin: %v", err)
	}
	var organization models.Organization
	if err := db.Table("starter_organizations").Where("owner_id", "=", user.ID).FirstInto(base.Context(), &organization); err != nil {
		t.Fatalf("organization: %v", err)
	}
	return base, base.ActingAs(&user), user, organization
}

func TestOutgoingWebhookIsSignedAndDelivered(t *testing.T) {
	base, _, user, organization := enterpriseClients(t)
	type received struct {
		body      string
		signature string
		timestamp string
		topic     string
	}
	captured := make(chan received, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		captured <- received{
			body: string(body), signature: r.Header.Get("X-Webhook-Signature"),
			timestamp: r.Header.Get("X-Webhook-Timestamp"), topic: r.Header.Get("X-Webhook-Topic"),
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	secret := "outgoing-test-secret"
	encrypted, err := crypt.EncryptString(base.Context(), secret)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if err := tenant.WithDBTenant(base.Context(), organization.ID, func(txCtx context.Context) error {
		_, err := db.Table("starter_webhook_endpoints").InsertGetID(txCtx, db.Values{
			"organization_id": organization.ID, "url": server.URL, "secret": encrypted,
			"active": true, "created_at": time.Now().UTC(), "updated_at": time.Now().UTC(),
		})
		return err
	}); err != nil {
		t.Fatalf("endpoint: %v", err)
	}
	if err := starter.DispatchWebhook(base.Context(), organization.ID, "order.created", map[string]any{"order_id": user.ID}); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	select {
	case got := <-captured:
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(got.timestamp + "." + got.body))
		expected := hex.EncodeToString(mac.Sum(nil))
		if got.signature != "sha256="+expected {
			t.Fatalf("signature = %q, want %q", got.signature, "sha256="+expected)
		}
		if got.topic != "order.created" {
			t.Fatalf("topic = %q", got.topic)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("webhook was not delivered")
	}
	var delivery models.WebhookDelivery
	if err := tenant.WithDBTenant(base.Context(), organization.ID, func(txCtx context.Context) error {
		return db.Table("starter_webhook_deliveries").Where("organization_id", "=", organization.ID).FirstInto(txCtx, &delivery)
	}); err != nil {
		t.Fatalf("delivery: %v", err)
	}
	if delivery.Status != "delivered" {
		t.Fatalf("delivery status = %q", delivery.Status)
	}
}

func TestOutgoingWebhookIsTenantScoped(t *testing.T) {
	base, _, user, organization := enterpriseClients(t)
	calles := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calles <- struct{}{}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	encrypted, _ := crypt.EncryptString(base.Context(), "secret")
	if err := tenant.WithDBTenant(base.Context(), organization.ID, func(txCtx context.Context) error {
		_, err := db.Table("starter_webhook_endpoints").InsertGetID(txCtx, db.Values{
			"organization_id": organization.ID, "url": server.URL, "secret": encrypted,
			"active": true, "created_at": time.Now().UTC(), "updated_at": time.Now().UTC(),
		})
		return err
	}); err != nil {
		t.Fatalf("endpoint: %v", err)
	}
	other := createUser(t, base, "other-webhook@example.com")
	otherOrg := createOrganization(t, base, "Webhook Other", other.ID)
	addMembership(t, base, otherOrg.ID, other.ID, "owner")
	if err := starter.DispatchWebhook(base.Context(), otherOrg.ID, "order.created", map[string]any{"order_id": user.ID}); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	select {
	case <-calles:
		t.Fatal("webhook from another organization was delivered")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestRegisteringAnOutgoingEndpointStoresAnEncryptedSecret(t *testing.T) {
	base, admin, _, organization := enterpriseClients(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	admin.WithoutRedirects().PostJSON("/enterprise/webhooks", map[string]any{"url": server.URL}).AssertFound()
	var endpoint models.WebhookEndpoint
	if err := db.Table("starter_webhook_endpoints").Where("organization_id", "=", organization.ID).FirstInto(base.Context(), &endpoint); err != nil {
		t.Fatalf("endpoint: %v", err)
	}
	if endpoint.Secret == "" || endpoint.Secret == server.URL {
		t.Fatalf("secret was not encrypted: %q", endpoint.Secret)
	}
	secret, err := crypt.DecryptString(base.Context(), endpoint.Secret)
	if err != nil || secret == "" {
		t.Fatalf("decrypt secret: %v", err)
	}
	admin.Get("/enterprise").AssertOK().AssertProp("can_manage_webhooks", true)
	admin.WithoutRedirects().Delete("/enterprise/webhooks/" + strconv.FormatInt(endpoint.ID, 10)).AssertFound()
}
