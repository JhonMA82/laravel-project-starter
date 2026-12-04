package starter

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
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

func loadRoles(ctx context.Context) ([]roleView, error) {
	roles, err := db.Table("access_roles").OrderBy("name").Get[models.Role](ctx)
	if err != nil {
		return nil, err
	}
	out := make([]roleView, 0, len(roles))
	for _, role := range roles {
		permissions, err := db.Table("access_permissions").Where("role_id", "=", role.ID).OrderBy("permission").Pluck[string](ctx, "permission")
		if err != nil {
			return nil, err
		}
		out = append(out, roleView{ID: role.ID, Name: role.Name, Permissions: permissions, Protected: role.Protected})
	}
	return out, nil
}

func loadAssignments(ctx context.Context) (map[string][]int64, error) {
	assignments, err := db.Table("access_assignments").Get[models.RoleAssignment](ctx)
	if err != nil {
		return nil, err
	}
	out := map[string][]int64{}
	for _, assignment := range assignments {
		key := strconv.FormatInt(assignment.UserID, 10)
		out[key] = append(out[key], assignment.RoleID)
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
	if !manageUsers && !manageRoles {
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

func protectedUsers(r *web.Request) ([]int64, error) {
	var role models.Role
	if err := db.Table("access_roles").Where("protected", "=", true).FirstInto(r, &role); err != nil {
		if db.IsNotFound(err) {
			return []int64{}, nil
		}
		return nil, err
	}
	ids, err := db.Table("access_assignments").Where("role_id", "=", role.ID).Pluck[int64](r, "user_id")
	if err != nil {
		return nil, err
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
	form, err := r.Bind[rolesForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Table("access_assignments").Where("user_id", "=", id).Delete(ctx); err != nil {
			return err
		}
		for _, roleID := range form.RoleIDs {
			exists, err := db.Table("access_roles").Where("id", "=", roleID).Exists(ctx)
			if err != nil {
				return err
			}
			if !exists {
				continue
			}
			if err := db.Table("access_assignments").Insert(ctx, db.Values{"role_id": roleID, "user_id": id}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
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
	role := models.Role{Name: strings.TrimSpace(form.Name), Protected: false}
	if role.Name == "" || len(role.Name) > 80 {
		return web.Invalid("name", "The role name is required.")
	}
	exists, err := db.Table("access_roles").Where("name", "=", role.Name).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("name", "A role with that name already exists.")
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &role); err != nil {
			return err
		}
		for _, permission := range permissions {
			if err := db.Table("access_permissions").Insert(ctx, db.Values{"role_id": role.ID, "permission": permission}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return web.Fail(err)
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
	role, err := db.Table("access_roles").Find[models.Role](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if role.Protected {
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
	if err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Table("access_roles").Where("id", "=", id).Update(ctx, db.Values{"name": form.Name, "updated_at": nowUTC()}); err != nil {
			return err
		}
		if _, err := db.Table("access_permissions").Where("role_id", "=", id).Delete(ctx); err != nil {
			return err
		}
		for _, permission := range permissions {
			if err := db.Table("access_permissions").Insert(ctx, db.Values{"role_id": id, "permission": permission}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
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
	role, err := db.Table("access_roles").Find[models.Role](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if role.Protected {
		return web.Abort(403)
	}
	if _, err := db.Table("access_roles").Where("id", "=", id).Delete(r); err != nil {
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
