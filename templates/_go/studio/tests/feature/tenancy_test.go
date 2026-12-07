package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/starter"
	"app/tests"
)

func TestDocumentsAreScopedToTheActiveOrganization(t *testing.T) {
	requireTenancy(t)
	client := tests.New(t)
	userA := createUser(t, client, "alpha@example.com")
	userB := createUser(t, client, "bravo@example.com")
	alpha := createOrganization(t, client, "Alpha", userA.ID)
	bravo := createOrganization(t, client, "Bravo", userB.ID)
	addMembership(t, client, alpha.ID, userA.ID, "owner")
	addMembership(t, client, bravo.ID, userB.ID, "owner")
	addDocument(t, client, alpha.ID, userA.ID, "alpha-1.pdf")
	addDocument(t, client, alpha.ID, userA.ID, "alpha-2.pdf")
	addDocument(t, client, bravo.ID, userB.ID, "bravo.pdf")

	client.ActingAs(&userA).Get("/documents").AssertOK().
		AssertInertia("Starter/Documents").AssertProp("documents.total", 2)
	client.ActingAs(&userB).Get("/documents").AssertOK().
		AssertInertia("Starter/Documents").AssertProp("documents.total", 1)
}

func TestAnotherTenantsDocumentCannotBeDownloaded(t *testing.T) {
	requireTenancy(t)
	client := tests.New(t)
	userA := createUser(t, client, "alpha@example.com")
	userB := createUser(t, client, "bravo@example.com")
	alpha := createOrganization(t, client, "Alpha", userA.ID)
	bravo := createOrganization(t, client, "Bravo", userB.ID)
	addMembership(t, client, alpha.ID, userA.ID, "owner")
	addMembership(t, client, bravo.ID, userB.ID, "owner")
	documentID := addDocument(t, client, alpha.ID, userA.ID, "secret.pdf")

	client.ActingAs(&userB).Get("/documents/" + itoa64(documentID) + "/download").AssertNotFound()
}

func TestSwitchingOrganizationChangesTheSharedTenant(t *testing.T) {
	requireTenancy(t)
	client := tests.New(t)
	user := createUser(t, client, "switch@example.com")
	alpha := createOrganization(t, client, "Alpha", user.ID)
	bravo := createOrganization(t, client, "Bravo", user.ID)
	addMembership(t, client, alpha.ID, user.ID, "owner")
	addMembership(t, client, bravo.ID, user.ID, "owner")

	client.ActingAs(&user).PostJSON("/organizations/switch", map[string]any{"organization_id": bravo.ID}).
		AssertRedirect("/dashboard")
	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("_starter.tenant.id", bravo.ID)
}

func TestOrganizationSettingsRequireMembership(t *testing.T) {
	requireTenancy(t)
	client := tests.New(t)
	userA := createUser(t, client, "alpha@example.com")
	userB := createUser(t, client, "bravo@example.com")
	alpha := createOrganization(t, client, "Alpha", userA.ID)
	bravo := createOrganization(t, client, "Bravo", userB.ID)
	addMembership(t, client, alpha.ID, userA.ID, "owner")
	addMembership(t, client, bravo.ID, userB.ID, "owner")

	client.ActingAs(&userB).Get("/organizations/" + itoa64(alpha.ID) + "/settings").AssertNotFound()
}

func TestAnInvitationIsScopedToItsEmail(t *testing.T) {
	requireTenancy(t)
	client := tests.New(t)
	owner := createUser(t, client, "owner@example.com")
	other := createUser(t, client, "other@example.com")
	invitee := createUser(t, client, "invitee@example.com")
	organization := createOrganization(t, client, "Alpha", owner.ID)
	addMembership(t, client, organization.ID, owner.ID, "owner")
	token := "invitation-token"
	expires := time.Now().UTC().AddDate(0, 0, 7)
	sum := sha256.Sum256([]byte(token))
	if err := db.Table("starter_invitations").Insert(client.Context(), db.Values{
		"organization_id": organization.ID, "email": "invitee@example.com",
		"token": hex.EncodeToString(sum[:]), "expires_at": expires, "created_at": time.Now().UTC(),
	}); err != nil {
		t.Fatalf("create invitation: %v", err)
	}

	client.ActingAs(&other).Get("/invitations/" + token).AssertForbidden()
	client.ActingAs(&invitee).Get("/invitations/" + token).AssertOK().AssertInertia("Starter/OrganizationInvite")
	client.ActingAs(&invitee).Post("/invitations/"+token, nil).AssertRedirect("/dashboard")
	exists, err := db.Table("starter_memberships").
		Where("organization_id", "=", organization.ID).Where("user_id", "=", invitee.ID).Exists(client.Context())
	if err != nil || !exists {
		t.Fatalf("membership not created: %v", err)
	}
}

func TestAuditIsScopedToTheActiveOrganization(t *testing.T) {
	requireTenancy(t)
	client := tests.New(t)
	userA := createUser(t, client, "alpha@example.com")
	userB := createUser(t, client, "bravo@example.com")
	alpha := createOrganization(t, client, "Alpha", userA.ID)
	bravo := createOrganization(t, client, "Bravo", userB.ID)
	addMembership(t, client, alpha.ID, userA.ID, "owner")
	addMembership(t, client, bravo.ID, userB.ID, "owner")
	if err := db.Table("audit_events").Insert(client.Context(), db.Values{
		"organization_id": alpha.ID, "actor_id": userA.ID, "action": "test.action",
		"resource": "test", "resource_id": 1, "outcome": "success", "changes": "{}",
		"correlation_id": "test", "ip": "", "occurred_at": time.Now().UTC(),
	}); err != nil {
		t.Fatalf("create audit: %v", err)
	}

	client.ActingAs(&userB).Get("/audit").AssertOK().
		AssertInertia("Starter/Audit").AssertProp("total", 0)
}

func createOrganization(t *testing.T, client *laraveltest.Client, name string, ownerID int64) models.Organization {
	t.Helper()
	organization := models.Organization{
		Name: name, Slug: "org-" + name + "-" + itoa64(ownerID), OwnerID: ownerID,
		Timezone: "UTC", Locale: "en", PlanKey: "starter", SubscriptionState: "active",
	}
	organization.Slug = string([]rune(organization.Slug))
	if err := model.Create(client.Context(), &organization); err != nil {
		t.Fatalf("create organization: %v", err)
	}
	return organization
}

// setTestTenant scopes fixture writes to a tenant when the test connection is
// itself subject to RLS. It is local to the test transaction.
func setTestTenant(t *testing.T, client *laraveltest.Client, organizationID int64) {
	t.Helper()
	if db.From(client.Context()).Dialect() != db.Postgres {
		return
	}
	if _, err := db.Exec(client.Context(), "select set_config('app.organization_id', ?, true)", itoa64(organizationID)); err != nil {
		t.Fatalf("set test tenant %d: %v", organizationID, err)
	}
}

func addMembership(t *testing.T, client *laraveltest.Client, organizationID, userID int64, role string) {
	t.Helper()
	setTestTenant(t, client, organizationID)
	if err := db.Table("starter_memberships").Insert(client.Context(), db.Values{
		"organization_id": organizationID, "user_id": userID, "role": role, "created_at": time.Now().UTC(),
	}); err != nil {
		t.Fatalf("membership: %v", err)
	}
}

func addDocument(t *testing.T, client *laraveltest.Client, organizationID, userID int64, name string) int64 {
	t.Helper()
	setTestTenant(t, client, organizationID)
	id, err := db.Table("starter_documents").InsertGetID(client.Context(), db.Values{
		"organization_id": organizationID, "user_id": userID, "name": name,
		"path": name, "mime": "application/pdf", "size": 1, "created_at": time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("document: %v", err)
	}
	return id
}

func itoa64(value int64) string {
	return strconv.FormatInt(value, 10)
}

func requireTenancy(t *testing.T) {
	t.Helper()
	if !starter.TenancyEnabled() {
		t.Skip("tenancy is disabled for this profile")
	}
}
