package starter

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/tenant"
)

type tenantContextKey struct{}

type organizationRow struct {
	ID                int64      `json:"id"`
	OwnerID           int64      `json:"owner_id"`
	Name              string     `json:"name"`
	Slug              string     `json:"slug"`
	Timezone          string     `json:"timezone"`
	Locale            string     `json:"locale"`
	PlanKey           string     `json:"plan_key"`
	SubscriptionState string     `json:"subscription_state"`
	PeriodEndsAt      *time.Time `json:"period_ends_at"`
	Suspended         bool       `json:"suspended"`
	Role              string     `json:"role"`
}

// TenancyEnabled reports whether the generated profile uses organizations.
func TenancyEnabled() bool {
	return Capabilities()["tenancy"] || strings.EqualFold(configValue("STARTER_TENANCY", "false"), "true")
}

// TenantID returns the active organization id stored by TenantMiddleware.
func TenantID(ctx context.Context) int64 {
	if value, ok := ctx.Value(tenantContextKey{}).(int64); ok {
		return value
	}
	return 0
}

// TenantMiddleware resolves the active organization from the session and
// verifies that the user is still a member before any scoped query runs.
func TenantMiddleware(r *web.Request, next web.Next) *web.Response {
	if !TenancyEnabled() {
		return next(r)
	}
	user := r.User[models.User]()
	if user == nil || !user.Active {
		return next(r)
	}
	organizations, err := OrganizationsFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	active := int64(0)
	if r.Session() != nil {
		if value, ok := r.Session().Value[int64]("starter.organization_id"); ok {
			active = value
		}
	}
	found := false
	for _, organization := range organizations {
		if organization.ID == active && !organization.Suspended {
			found = true
			break
		}
	}
	if !found {
		active = 0
		for _, organization := range organizations {
			if !organization.Suspended {
				active = organization.ID
				break
			}
		}
	}
	ctx := context.WithValue(r.Context(), tenantContextKey{}, active)
	var response *web.Response
	if err := tenant.WithDBTenant(ctx, active, func(txCtx context.Context) error {
		response = next(r.WithContext(txCtx))
		return nil
	}); err != nil {
		return web.Fail(err)
	}
	return response
}

// OrganizationsFor lists the organizations the user belongs to.
func OrganizationsFor(ctx context.Context, userID int64) ([]organizationRow, error) {
	return db.Table("starter_memberships").
		Join("starter_organizations", "starter_organizations.id", "=", "starter_memberships.organization_id").
		Where("starter_memberships.user_id", "=", userID).
		Select(
			"starter_organizations.id", "starter_organizations.owner_id",
			"starter_organizations.name", "starter_organizations.slug",
			"starter_organizations.timezone", "starter_organizations.locale",
			"starter_organizations.plan_key", "starter_organizations.subscription_state",
			"starter_organizations.period_ends_at", "starter_organizations.suspended",
			"starter_memberships.role",
		).
		OrderBy("starter_organizations.name").
		Get[organizationRow](ctx)
}

// ActiveOrganization returns the organization selected by TenantMiddleware.
func ActiveOrganization(ctx context.Context, userID int64) (*organizationRow, error) {
	active := TenantID(ctx)
	if active == 0 {
		return nil, nil
	}
	organizations, err := OrganizationsFor(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, organization := range organizations {
		if organization.ID == active && !organization.Suspended {
			copy := organization
			return &copy, nil
		}
	}
	return nil, nil
}

func organizationRole(ctx context.Context, userID, organizationID int64) (string, error) {
	roles, err := db.Table("starter_memberships").
		Where("user_id", "=", userID).
		Where("organization_id", "=", organizationID).
		Pluck[string](ctx, "role")
	if err != nil {
		return "", err
	}
	if len(roles) == 0 {
		return "", nil
	}
	return roles[0], nil
}

// EffectivePermissions merges global RBAC grants with the active organization
// membership role.
func EffectivePermissions(ctx context.Context, userID int64) ([]string, error) {
	permissions, err := Permissions(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !TenancyEnabled() || TenantID(ctx) == 0 {
		return permissions, nil
	}
	role, err := organizationRole(ctx, userID, TenantID(ctx))
	if err != nil {
		return nil, err
	}
	if role == "" {
		return permissions, nil
	}
	extra := []string{"organizations.read", "documents.read", "notifications.read", "organization.member"}
	if Capabilities()["approvals"] {
		extra = append(extra, "enterprise.read")
	}
	switch role {
	case "owner", "admin":
		extra = append(extra, "organization.manage", "documents.manage", "audit.read", "roles.manage", "api-tokens.manage")
		extra = append(extra, GeneratedPermissions...)
		if Capabilities()["approvals"] {
			extra = append(extra, "enterprise.approve", "enterprise.export", "enterprise.manage")
		}
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(permissions)+len(extra))
	for _, permission := range append(permissions, extra...) {
		if permission == "" || seen[permission] {
			continue
		}
		seen[permission] = true
		out = append(out, permission)
	}
	return out, nil
}

func canManageOrganization(ctx context.Context, userID, organizationID int64) (bool, error) {
	if organizationID == 0 {
		return false, nil
	}
	role, err := organizationRole(ctx, userID, organizationID)
	if err != nil {
		return false, err
	}
	return role == "owner" || role == "admin", nil
}

func slugifyOrganization(ctx context.Context, name string) string {
	value := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	last := false
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			last = false
		} else if !last && b.Len() > 0 {
			b.WriteByte('-')
			last = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "organization"
	}
	// Ensure uniqueness without exposing a race through a unique constraint.
	base := slug
	for i := 2; ; i++ {
		count, err := db.Table("starter_organizations").Where("slug", "=", slug).Count(ctx)
		if err != nil || count == 0 {
			return slug
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
}

func randomToken() string {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return newID()
	}
	return hex.EncodeToString(bytes)
}

func ShowOrganizations(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	organizations, err := OrganizationsFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	active := TenantID(r)
	return inertia.Render("Starter/Organizations", inertia.Props{
		"organizations": organizations,
		"active_id":     nullableID(active),
		"user_id":       user.ID,
		"can_create":    true,
	})
}

func nullableID(value int64) any {
	if value == 0 {
		return nil
	}
	return value
}

type organizationForm struct {
	Name string `json:"name"`
}

func StoreOrganization(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	form, err := r.Bind[organizationForm]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	if name == "" || len(name) > 100 {
		return web.Invalid("name", "The organization name is required.")
	}
	var organization models.Organization
	if err := db.Transaction(r, func(ctx context.Context) error {
		organization = models.Organization{
			Name: name, Slug: slugifyOrganization(r, name), OwnerID: user.ID,
			Timezone: "UTC", Locale: "en", PlanKey: "starter", SubscriptionState: "active",
		}
		if err := model.Create(ctx, &organization); err != nil {
			return err
		}
		return db.Table("starter_memberships").Insert(ctx, db.Values{
			"organization_id": organization.ID, "user_id": user.ID, "role": "owner", "created_at": time.Now().UTC(),
		})
	}); err != nil {
		return web.Fail(err)
	}
	r.Session().Put("starter.organization_id", organization.ID)
	_ = AuditOrg(r, organization.ID, user.ID, "organization.create", "organization", organization.ID, "success", `{}`)
	Flash(r, "Organization created.")
	return web.Redirect("/organizations")
}

type switchOrganizationForm struct {
	OrganizationID int64 `json:"organization_id"`
}

func SwitchOrganization(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	form, err := r.Bind[switchOrganizationForm]()
	if err != nil {
		return web.Fail(err)
	}
	organizations, err := OrganizationsFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	for _, organization := range organizations {
		if organization.ID == form.OrganizationID && !organization.Suspended {
			r.Session().Put("starter.organization_id", organization.ID)
			_ = AuditOrg(r, organization.ID, user.ID, "organization.switch", "organization", organization.ID, "success", `{}`)
			return web.Redirect("/dashboard")
		}
	}
	return web.Abort(404)
}

func ShowOrganizationSettings(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	id, err := r.PathInt("organization")
	if err != nil {
		return web.Fail(err)
	}
	allowed, err := canManageOrganization(r, user.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(404)
	}
	organization, err := db.Table("starter_organizations").Find[models.Organization](r, id)
	if err != nil {
		return web.Fail(err)
	}
	members, err := db.Table("starter_memberships").
		Join("users", "users.id", "=", "starter_memberships.user_id").
		Where("starter_memberships.organization_id", "=", id).
		Select("users.id", "users.name", "users.email").
		OrderBy("users.name").
		Get[member](r)
	if err != nil {
		return web.Fail(err)
	}
	invitations, err := db.Table("starter_invitations").
		Where("organization_id", "=", id).
		Where("accepted_at", "=", nil).
		Where("expires_at", ">", time.Now().UTC()).
		OrderBy("created_at").
		Get[models.Invitation](r)
	if err != nil {
		return web.Fail(err)
	}
	invitationRows := make([]map[string]any, 0, len(invitations))
	for _, invitation := range invitations {
		invitationRows = append(invitationRows, map[string]any{
			"id": invitation.ID, "email": invitation.Email, "expires_at": invitation.ExpiresAt,
		})
	}
	documentCount, _ := db.Table("starter_documents").Where("organization_id", "=", id).Count(r)
	documentBytes, _ := db.Table("starter_documents").Where("organization_id", "=", id).Sum[int64](r, "size")
	usage := []map[string]any{
		{"meter": "members", "used": len(members), "capacity": 50},
		{"meter": "documents", "used": documentCount, "capacity": 1000},
		{"meter": "document_bytes", "used": documentBytes, "capacity": int64(1 << 30)},
	}
	link, _ := r.Session().Value[string]("invitation_link")
	notice, _ := r.Session().Value[string]("invitation_notice")
	return inertia.Render("Starter/OrganizationSettings", inertia.Props{
		"organization":      organization,
		"members":           members,
		"invitations":       invitationRows,
		"usage":             usage,
		"invitation_link":   nullableString(link),
		"invitation_notice": nullableString(notice),
	})
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

type organizationSettingsForm struct {
	Name     string `json:"name"`
	Timezone string `json:"timezone"`
	Locale   string `json:"locale"`
}

func UpdateOrganization(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	id, err := r.PathInt("organization")
	if err != nil {
		return web.Fail(err)
	}
	allowed, err := canManageOrganization(r, user.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(404)
	}
	form, err := r.Bind[organizationSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	if name == "" || len(name) > 100 {
		return web.Invalid("name", "The organization name is required.")
	}
	if form.Locale != "en" && form.Locale != "es-MX" {
		return web.Invalid("locale", "The locale is not supported.")
	}
	if form.Timezone == "" || len(form.Timezone) > 64 {
		return web.Invalid("timezone", "The time zone is not valid.")
	}
	if _, err := db.Table("starter_organizations").Where("id", "=", id).Update(r, db.Values{
		"name": name, "timezone": form.Timezone, "locale": form.Locale, "updated_at": time.Now().UTC(),
	}); err != nil {
		return web.Fail(err)
	}
	_ = AuditOrg(r, id, user.ID, "organization.update", "organization", id, "success", `{}`)
	Flash(r, "Organization settings saved.")
	return web.Back()
}

type inviteForm struct {
	Email string `json:"email"`
}

func InviteMember(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	id, err := r.PathInt("organization")
	if err != nil {
		return web.Fail(err)
	}
	allowed, err := canManageOrganization(r, user.ID, id)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(404)
	}
	form, err := r.Bind[inviteForm]()
	if err != nil {
		return web.Fail(err)
	}
	email := strings.ToLower(strings.TrimSpace(form.Email))
	if email == "" || !strings.Contains(email, "@") || len(email) > 254 {
		return web.Invalid("email", "A valid email is required.")
	}
	existing, err := db.Table("users").Where("email", "=", email).First[models.User](r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err == nil {
		isMember, err := db.Table("starter_memberships").
			Where("organization_id", "=", id).Where("user_id", "=", existing.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if isMember {
			return web.Invalid("email", "That user is already a member.")
		}
	}
	raw := randomToken()
	expires := time.Now().UTC().AddDate(0, 0, 7)
	if err := db.Table("starter_invitations").Insert(r, db.Values{
		"organization_id": id, "email": email, "token": hashToken(raw),
		"expires_at": expires, "created_at": time.Now().UTC(),
	}); err != nil {
		return web.Fail(err)
	}
	link := "/invitations/" + raw
	r.Session().Flash("invitation_link", link)
	r.Session().Flash("invitation_notice", "Invitation created. Share the link with "+email+".")
	_ = AuditOrg(r, id, user.ID, "organization.invite", "invitation", 0, "success", `{"email":"`+email+`"}`)
	return web.Back()
}

func RevokeInvitation(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	organizationID, err := r.PathInt("organization")
	if err != nil {
		return web.Fail(err)
	}
	invitationID, err := r.PathInt("invitation")
	if err != nil {
		return web.Fail(err)
	}
	allowed, err := canManageOrganization(r, user.ID, organizationID)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(404)
	}
	if _, err := db.Table("starter_invitations").
		Where("id", "=", invitationID).Where("organization_id", "=", organizationID).Delete(r); err != nil {
		return web.Fail(err)
	}
	_ = AuditOrg(r, organizationID, user.ID, "organization.invitation.revoke", "invitation", invitationID, "success", `{}`)
	Flash(r, "Invitation revoked.")
	return web.Back()
}

func RemoveMember(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	organizationID, err := r.PathInt("organization")
	if err != nil {
		return web.Fail(err)
	}
	memberID, err := r.PathInt("member")
	if err != nil {
		return web.Fail(err)
	}
	organization, err := db.Table("starter_organizations").Find[models.Organization](r, organizationID)
	if err != nil {
		return web.Fail(err)
	}
	if organization.OwnerID != user.ID {
		return web.Abort(404)
	}
	if memberID == organization.OwnerID {
		return web.Invalid("member", "The owner cannot be removed.")
	}
	if _, err := db.Table("starter_memberships").
		Where("organization_id", "=", organizationID).Where("user_id", "=", memberID).Delete(r); err != nil {
		return web.Fail(err)
	}
	_ = AuditOrg(r, organizationID, user.ID, "organization.member.remove", "user", memberID, "success", `{}`)
	Flash(r, "Member removed.")
	return web.Back()
}

type transferForm struct {
	UserID int64 `json:"user_id"`
}

func TransferOwnership(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	organizationID, err := r.PathInt("organization")
	if err != nil {
		return web.Fail(err)
	}
	organization, err := db.Table("starter_organizations").Find[models.Organization](r, organizationID)
	if err != nil {
		return web.Fail(err)
	}
	if organization.OwnerID != user.ID {
		return web.Abort(404)
	}
	form, err := r.Bind[transferForm]()
	if err != nil {
		return web.Fail(err)
	}
	role, err := organizationRole(r, form.UserID, organizationID)
	if err != nil {
		return web.Fail(err)
	}
	if role == "" {
		return web.Invalid("user_id", "The user is not a member of this organization.")
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Table("starter_organizations").Where("id", "=", organizationID).Update(ctx, db.Values{
			"owner_id": form.UserID, "updated_at": time.Now().UTC(),
		}); err != nil {
			return err
		}
		if _, err := db.Table("starter_memberships").Where("organization_id", "=", organizationID).Where("user_id", "=", form.UserID).
			Update(ctx, db.Values{"role": "owner"}); err != nil {
			return err
		}
		_, err := db.Table("starter_memberships").Where("organization_id", "=", organizationID).Where("user_id", "=", user.ID).
			Update(ctx, db.Values{"role": "admin"})
		return err
	}); err != nil {
		return web.Fail(err)
	}
	_ = AuditOrg(r, organizationID, user.ID, "organization.ownership.transfer", "user", form.UserID, "success", `{}`)
	Flash(r, "Ownership transferred.")
	return web.Back()
}

func ShowInvitation(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	token := r.PathValue("token")
	invitation, err := db.Table("starter_invitations").
		Where("token", "=", hashToken(token)).
		Where("accepted_at", "=", nil).
		First[models.Invitation](r)
	if err != nil {
		return web.Abort(404)
	}
	if invitation.ExpiresAt != nil && invitation.ExpiresAt.Before(time.Now().UTC()) {
		return web.Abort(404)
	}
	if !strings.EqualFold(invitation.Email, user.Email) {
		return web.Abort(403)
	}
	organization, err := db.Table("starter_organizations").Find[models.Organization](r, invitation.OrganizationID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Starter/OrganizationInvite", inertia.Props{
		"name": organization.Name, "accept_url": "/invitations/" + token,
	})
}

func AcceptInvitation(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	token := r.PathValue("token")
	invitation, err := db.Table("starter_invitations").
		Where("token", "=", hashToken(token)).
		Where("accepted_at", "=", nil).
		First[models.Invitation](r)
	if err != nil {
		return web.Abort(404)
	}
	if invitation.ExpiresAt != nil && invitation.ExpiresAt.Before(time.Now().UTC()) {
		return web.Abort(404)
	}
	if !strings.EqualFold(invitation.Email, user.Email) {
		return web.Abort(403)
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		exists, err := db.Table("starter_memberships").
			Where("organization_id", "=", invitation.OrganizationID).Where("user_id", "=", user.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			if err := db.Table("starter_memberships").Insert(ctx, db.Values{
				"organization_id": invitation.OrganizationID, "user_id": user.ID, "role": "member", "created_at": time.Now().UTC(),
			}); err != nil {
				return err
			}
		}
		_, err = db.Table("starter_invitations").Where("id", "=", invitation.ID).Update(ctx, db.Values{"accepted_at": time.Now().UTC()})
		return err
	}); err != nil {
		return web.Fail(err)
	}
	r.Session().Put("starter.organization_id", invitation.OrganizationID)
	_ = AuditOrg(r, invitation.OrganizationID, user.ID, "organization.invitation.accept", "invitation", invitation.ID, "success", `{}`)
	Flash(r, "You joined the organization.")
	return web.Redirect("/dashboard")
}

func ShowPlatformOrganizations(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	if err := Require(r, user.ID, "platform.organizations.manage"); err != nil {
		return web.Fail(err)
	}
	query := r.URL.Query()
	search := strings.TrimSpace(query.Get("q"))
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}
	base := db.Table("starter_organizations")
	if search != "" {
		base = base.WhereLike("name", "%"+search+"%", false)
	}
	total, err := base.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	organizations, err := base.OrderBy("name").ForPage(page, 20).Get[models.Organization](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Starter/PlatformOrganizations", inertia.Props{
		"organizations": organizations, "total": total, "page": page, "per_page": 20,
		"q": nullableString(search),
	})
}

type platformOrganizationForm struct {
	PlanKey           string  `json:"plan_key"`
	SubscriptionState string  `json:"subscription_state"`
	Suspended         bool    `json:"suspended"`
	PeriodEndsAt      *string `json:"period_ends_at"`
}

func UpdatePlatformOrganization(r *web.Request) *web.Response {
	if !TenancyEnabled() {
		return web.Abort(404)
	}
	user := r.User[models.User]()
	if err := Require(r, user.ID, "platform.organizations.manage"); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("organization")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[platformOrganizationForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.PlanKey != "starter" && form.PlanKey != "growth" && form.PlanKey != "enterprise" {
		return web.Invalid("plan_key", "The plan is not supported.")
	}
	if form.SubscriptionState != "active" && form.SubscriptionState != "trial" && form.SubscriptionState != "paused" {
		return web.Invalid("subscription_state", "The subscription state is not supported.")
	}
	var period any
	if form.PeriodEndsAt != nil && *form.PeriodEndsAt != "" {
		parsed, err := time.Parse(time.RFC3339, *form.PeriodEndsAt)
		if err != nil {
			return web.Invalid("period_ends_at", "Use an RFC 3339 timestamp.")
		}
		period = parsed
	}
	if _, err := db.Table("starter_organizations").Where("id", "=", id).Update(r, db.Values{
		"plan_key": form.PlanKey, "subscription_state": form.SubscriptionState,
		"suspended": form.Suspended, "period_ends_at": period, "updated_at": time.Now().UTC(),
	}); err != nil {
		return web.Fail(err)
	}
	_ = AuditOrg(r, id, user.ID, "platform.organization.update", "organization", id, "success", `{}`)
	Flash(r, "Organization updated.")
	return web.Back()
}

// AuditOrg records an action against an explicit organization.
func AuditOrg(ctx context.Context, organizationID, actorID int64, action, resource string, resourceID int64, outcome, changes string) error {
	return db.Table("audit_events").Insert(ctx, db.Values{
		"organization_id": organizationID, "actor_id": actorID, "action": action,
		"resource": resource, "resource_id": resourceID, "outcome": outcome,
		"changes": changes, "correlation_id": correlationID(), "ip": "",
		"occurred_at": time.Now().UTC(),
	})
}

// contextWithTenant sets the active organization for a non-session request
// such as a bearer-authenticated API call. Membership must be checked first.
func contextWithTenant(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, tenantContextKey{}, id)
}
