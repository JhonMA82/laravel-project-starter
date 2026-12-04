package starter

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	permissionGuard = "web"
	userMorphType   = "users"
)

// AllowedPermissions is the permission catalog the admin UI may assign.
var AllowedPermissions = []string{
	"users.read", "users.manage", "roles.manage", "audit.read",
	"documents.read", "documents.manage", "notifications.read",
	"api-tokens.manage", "platform.organizations.manage",
	"enterprise.read", "enterprise.approve", "enterprise.export", "enterprise.manage",
}

func validPermission(value string) bool {
	if value == "*" {
		return false
	}
	for _, allowed := range AllowedPermissions {
		if value == allowed {
			return true
		}
	}
	return false
}

type member struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Active bool   `json:"active"`
}

type roleView struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	Protected   bool     `json:"protected"`
}

type assignmentRow struct {
	ModelID string `db:"model_id"`
	RoleID  int64  `db:"role_id"`
}

func loadRoles(ctx context.Context) ([]roleView, error) {
	roles, err := db.Table("roles").Where("guard_name", "=", permissionGuard).OrderBy("name").Get[permission.Role](ctx)
	if err != nil {
		return nil, err
	}
	registrar := permission.From(ctx)
	out := make([]roleView, 0, len(roles))
	for _, role := range roles {
		granted, err := registrar.RolePermissions(ctx, permission.ID(role.ID), permissionGuard)
		if err != nil {
			return nil, err
		}
		names := make([]string, 0, len(granted))
		for _, grant := range granted {
			names = append(names, grant.Name)
		}
		out = append(out, roleView{
			ID: role.ID, Name: role.Name, Permissions: names,
			Protected: role.Name == "super-admin",
		})
	}
	return out, nil
}

func loadAssignments(ctx context.Context) (map[string][]int64, error) {
	rows, err := db.Table("model_has_roles").
		Where("model_type", "=", userMorphType).
		Where("guard_name", "=", permissionGuard).
		Where("team_id", "=", "").
		Get[assignmentRow](ctx)
	if err != nil {
		return nil, err
	}
	out := map[string][]int64{}
	for _, row := range rows {
		out[row.ModelID] = append(out[row.ModelID], row.RoleID)
	}
	return out, nil
}

func ShowUsers(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	query := r.URL.Query()
	search := strings.TrimSpace(query.Get("search"))
	status := query.Get("status")
	sortBy := query.Get("sort")
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}
	if sortBy == "" {
		sortBy = "name"
	}
	base := db.Table("users")
	if search != "" {
		pattern := "%" + search + "%"
		base = base.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		})
	}
	switch status {
	case "active":
		base = base.Where("active", "=", true)
	case "inactive":
		base = base.Where("active", "=", false)
	}
	total, err := base.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	switch sortBy {
	case "email":
		base = base.OrderBy("email")
	case "id_desc":
		base = base.OrderByDesc("id")
	default:
		base = base.OrderBy("name")
	}
	rows, err := base.ForPage(page, 25).Get[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	users := make([]member, 0, len(rows))
	for _, row := range rows {
		users = append(users, member{ID: row.ID, Name: row.Name, Email: row.Email, Active: row.Active})
	}
	roles, err := loadRoles(r)
	if err != nil {
		return web.Fail(err)
	}
	assigned, err := loadAssignments(r)
	if err != nil {
		return web.Fail(err)
	}
	manageUsers, err := Can(r, actor.ID, "users.manage")
	if err != nil {
		return web.Fail(err)
	}
	manageRoles, err := Can(r, actor.ID, "roles.manage")
	if err != nil {
		return web.Fail(err)
	}
	readUsers, err := Can(r, actor.ID, "users.read")
	if err != nil {
		return web.Fail(err)
	}
	if !manageUsers && !manageRoles && !readUsers {
		return web.Abort(403)
	}
	protected, err := protectedUsers(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Starter/Users", inertia.Props{
		"users": users, "roles": roles, "assigned": assigned, "protected": protected,
		"page": page, "total": total, "search": search, "statusFilter": status,
		"sort": sortBy, "actorId": actor.ID, "manageRoles": manageRoles, "manageUsers": manageUsers,
	})
}

func protectedUsers(ctx context.Context) ([]int64, error) {
	role, err := permission.From(ctx).FindRole(ctx, permission.Name("super-admin"), permissionGuard)
	if err != nil {
		if err == permission.ErrNotFound {
			return []int64{}, nil
		}
		return nil, err
	}
	rows, err := db.Table("model_has_roles").
		Where("role_id", "=", role.ID).
		Where("model_type", "=", userMorphType).
		Where("guard_name", "=", permissionGuard).
		Pluck[string](ctx, "model_id")
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, value := range rows {
		id, err := strconv.ParseInt(value, 10, 64)
		if err == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

type createUserForm struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func StoreUser(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	if err := Require(r, actor.ID, "users.manage"); err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[createUserForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Name == "" || len(form.Name) > 100 {
		return web.Invalid("name", "The name is required.")
	}
	if form.Email == "" || !strings.Contains(form.Email, "@") || len(form.Email) > 255 {
		return web.Invalid("email", "A valid email is required.")
	}
	exists, err := db.Table("users").Where("email", "=", form.Email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("email", "The email is already in use.")
	}
	password := randomPassword()
	hashed, err := hash.Make(r, password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{
		Name: form.Name, Email: form.Email, Password: hashed, Active: true,
		Locale: "en", Timezone: "UTC",
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, actor.ID, "user.create", "user", user.ID, "success", `{"email":"`+form.Email+`"}`)
	_ = Notify(r, user.ID, "Welcome", "Your account was created. Change the temporary password after signing in.", "account")
	Flash(r, "User created. Temporary password: "+password)
	return web.Back()
}

type updateUserForm struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

func UpdateUser(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	if err := Require(r, actor.ID, "users.manage"); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	user, err := db.Table("users").Find[models.User](r, id)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[updateUserForm]()
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == actor.ID && !form.Active {
		return web.Invalid("active", "You cannot suspend your own account.")
	}
	if form.Name == "" || len(form.Name) > 100 {
		return web.Invalid("name", "The name is required.")
	}
	if _, err := db.Table("users").Where("id", "=", id).Update(r, db.Values{"name": form.Name, "active": form.Active, "updated_at": nowUTC()}); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, actor.ID, "user.update", "user", user.ID, "success", `{"active":`+strconv.FormatBool(form.Active)+`}`)
	Flash(r, "User updated.")
	return web.Back()
}

type rolesForm struct {
	RoleIDs []int64 `json:"role_ids"`
}

func UpdateUserRoles(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	if err := Require(r, actor.ID, "roles.manage"); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	var user models.User
	if err := db.Table("users").FindInto(r, &user, id); err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[rolesForm]()
	if err != nil {
		return web.Fail(err)
	}
	refs := make([]permission.Ref, 0, len(form.RoleIDs))
	for _, roleID := range form.RoleIDs {
		refs = append(refs, permission.ID(roleID))
	}
	grants, err := permission.For(r, &user, permissionGuard)
	if err != nil {
		return web.Fail(err)
	}
	if err := grants.SyncRoles(r, refs...); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, actor.ID, "user.roles", "user", id, "success", `{}`)
	Flash(r, "Roles updated.")
	return web.Back()
}

func ShowRoles(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	if err := Require(r, actor.ID, "roles.manage"); err != nil {
		return web.Fail(err)
	}
	roles, err := loadRoles(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Starter/Roles", inertia.Props{
		"roles": roles, "endpoint": "/admin/roles", "members": []member{}, "assigned": map[string][]int64{},
	})
}

type roleForm struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

func CreateRole(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	if err := Require(r, actor.ID, "roles.manage"); err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[roleForm]()
	if err != nil {
		return web.Fail(err)
	}
	permissions, invalid := cleanPermissions(form.Permissions)
	if invalid != nil {
		return invalid
	}
	name := strings.TrimSpace(form.Name)
	if name == "" || len(name) > 80 {
		return web.Invalid("name", "The role name is required.")
	}
	registrar := permission.From(r)
	role, err := registrar.CreateRole(r, name, permissionGuard)
	if err != nil {
		return web.Invalid("name", "A role with that name already exists.")
	}
	for _, grant := range permissions {
		if _, err := registrar.FindOrCreatePermission(r, grant, permissionGuard); err != nil {
			return web.Fail(err)
		}
	}
	if len(permissions) > 0 {
		refs := make([]permission.Ref, 0, len(permissions))
		for _, grant := range permissions {
			refs = append(refs, permission.Name(grant))
		}
		if err := registrar.SyncRolePermissions(r, permission.ID(role.ID), permissionGuard, refs...); err != nil {
			return web.Fail(err)
		}
	}
	_ = Audit(r, actor.ID, "role.create", "role", role.ID, "success", `{}`)
	Flash(r, "Role created.")
	return web.Back()
}

func UpdateRole(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	if err := Require(r, actor.ID, "roles.manage"); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("role")
	if err != nil {
		return web.Fail(err)
	}
	role, err := permission.From(r).FindRole(r, permission.ID(id), permissionGuard)
	if err != nil {
		return web.Fail(err)
	}
	if role.Name == "super-admin" {
		return web.Abort(403)
	}
	form, err := r.Bind[roleForm]()
	if err != nil {
		return web.Fail(err)
	}
	permissions, invalid := cleanPermissions(form.Permissions)
	if invalid != nil {
		return invalid
	}
	if strings.TrimSpace(form.Name) == "" || len(form.Name) > 80 {
		return web.Invalid("name", "The role name is required.")
	}
	registrar := permission.From(r)
	for _, grant := range permissions {
		if _, err := registrar.FindOrCreatePermission(r, grant, permissionGuard); err != nil {
			return web.Fail(err)
		}
	}
	if _, err := db.Table("roles").Where("id", "=", id).Update(r, db.Values{"name": strings.TrimSpace(form.Name)}); err != nil {
		return web.Fail(err)
	}
	refs := make([]permission.Ref, 0, len(permissions))
	for _, grant := range permissions {
		refs = append(refs, permission.Name(grant))
	}
	if err := registrar.SyncRolePermissions(r, permission.ID(id), permissionGuard, refs...); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, actor.ID, "role.update", "role", id, "success", `{}`)
	Flash(r, "Role updated.")
	return web.Back()
}

func DeleteRole(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	if err := Require(r, actor.ID, "roles.manage"); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("role")
	if err != nil {
		return web.Fail(err)
	}
	role, err := permission.From(r).FindRole(r, permission.ID(id), permissionGuard)
	if err != nil {
		return web.Fail(err)
	}
	if role.Name == "super-admin" {
		return web.Abort(403)
	}
	if err := permission.From(r).DeleteRole(r, permission.ID(id), permissionGuard); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, actor.ID, "role.delete", "role", id, "success", `{}`)
	Flash(r, "Role deleted.")
	return web.Back()
}

func cleanPermissions(values []string) ([]string, *web.Response) {
	seen := map[string]bool{}
	out := []string{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		if !validPermission(value) {
			return nil, web.Invalid("permissions", fmt.Sprintf("Unknown permission %q.", value))
		}
		seen[value] = true
		out = append(out, value)
	}
	return out, nil
}

func randomPassword() string {
	bytes := make([]byte, 18)
	if _, err := rand.Read(bytes); err != nil {
		return "change-me-immediately"
	}
	return base64.RawURLEncoding.EncodeToString(bytes)
}
