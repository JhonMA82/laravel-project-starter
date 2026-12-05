package starter

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func ShowLogin(r *web.Request) *web.Response {
	if auth.Check(r) {
		return web.Redirect("/dashboard")
	}
	return inertia.Render("Starter/Auth", inertia.Props{
		"mode": "login", "registration": RegistrationEnabled(), "social_login": false,
	})
}

type loginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func Login(r *web.Request) *web.Response {
	form, err := r.Bind[loginForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Email == "" || form.Password == "" {
		return web.Invalid("email", "The email and password are required.")
	}
	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntended("/dashboard")
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/login")
}

func ShowAccount(r *web.Request) *web.Response {
	user := r.User[models.User]()
	return inertia.Render("Starter/Account", inertia.Props{
		"account": map[string]any{
			"name": user.Name, "email": user.Email,
			"locale": user.Locale, "timezone": user.Timezone,
		},
	})
}

type accountForm struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Locale          string `json:"locale"`
	Timezone        string `json:"timezone"`
	CurrentPassword string `json:"current_password"`
}

func UpdateAccount(r *web.Request) *web.Response {
	user := r.User[models.User]()
	form, err := r.Bind[accountForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Name == "" || len(form.Name) > 100 {
		return web.Invalid("name", "The name is required.")
	}
	if form.Email == "" || len(form.Email) > 255 {
		return web.Invalid("email", "The email is required.")
	}
	if !auth.CheckPassword(r, form.CurrentPassword) {
		return web.Invalid("current_password", "The current password is not correct.")
	}
	exists, err := db.Table("users").Where("email", "=", form.Email).Where("id", "!=", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("email", "The email is already in use.")
	}
	_, err = db.Table("users").Where("id", "=", user.ID).Update(r, db.Values{
		"name": form.Name, "email": form.Email, "locale": form.Locale,
		"timezone": form.Timezone, "updated_at": nowUTC(),
	})
	if err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, user.ID, "account.update", "user", user.ID, "success", `{"fields":["name","email","locale","timezone"]}`)
	Flash(r, "Account updated.")
	return web.Back()
}

type passwordForm struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func UpdatePassword(r *web.Request) *web.Response {
	user := r.User[models.User]()
	form, err := r.Bind[passwordForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !auth.CheckPassword(r, form.CurrentPassword) {
		return web.Invalid("current_password", "The current password is not correct.")
	}
	if len(form.Password) < 8 {
		return web.Invalid("password", "The new password must be at least 8 characters.")
	}
	if form.Password != form.PasswordConfirmation {
		return web.Invalid("password", "The password confirmation does not match.")
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	_ = Audit(r, user.ID, "account.password", "user", user.ID, "success", `{}`)
	Flash(r, "Password updated.")
	return web.Back()
}

type destroySessionsForm struct {
	Password string `json:"password"`
}

func DestroyOtherSessions(r *web.Request) *web.Response {
	user := r.User[models.User]()
	form, err := r.Bind[destroySessionsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !auth.CheckPassword(r, form.Password) {
		return web.Invalid("password", "The current password is not correct.")
	}
	r.Session().DestroyOtherSessions(itoa(user.ID))
	_ = Audit(r, user.ID, "account.sessions.destroy", "user", user.ID, "success", `{}`)
	Flash(r, "Other sessions signed out.")
	return web.Back()
}

// RequireActive logs out a suspended account before any protected page runs.
func RequireActive(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()
	if user != nil && !user.Active {
		_ = auth.Logout(r)
		return web.Redirect("/login")
	}
	return next(r)
}
