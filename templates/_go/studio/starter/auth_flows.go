package starter

import (
	"os"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// RegistrationEnabled reads the deployment switch; the default is closed.
func RegistrationEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("STARTER_REGISTRATION")), "true")
}

func ShowRegister(r *web.Request) *web.Response {
	if !RegistrationEnabled() {
		return web.Abort(404)
	}
	return inertia.Render("Starter/Auth", inertia.Props{
		"mode": "register", "registration": true, "social_login": false,
	})
}

type registerForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Register(r *web.Request) *web.Response {
	if !RegistrationEnabled() {
		return web.Abort(404)
	}
	form, err := r.Bind[registerForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	if len(form.Name) < 1 || len(form.Name) > 120 {
		return web.Invalid("name", "Enter your name.")
	}
	if len(form.Email) > 254 || !strings.Contains(form.Email, "@") {
		return web.Invalid("email", "Enter a valid email address.")
	}
	if len(form.Password) < 16 || len(form.Password) > 72 {
		return web.Invalid("password", "Use a password of 16–72 characters.")
	}
	exists, err := db.Table("users").Where("email", "=", form.Email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("email", "That email address is already registered.")
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: form.Name, Email: form.Email, Password: hashed, Active: true, Locale: "en", Timezone: "UTC"}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	if err := auth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/dashboard")
}

func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("Starter/Auth", inertia.Props{"mode": "forgot"})
}

type forgotForm struct {
	Email string `json:"email"`
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Bind[forgotForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !strings.Contains(strings.TrimSpace(form.Email), "@") {
		return web.Invalid("email", "Enter a valid email address.")
	}
	if err := auth.SendResetLink[models.User](r, strings.TrimSpace(form.Email)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "If that email has an account, we sent it a reset link.")
	return web.Back()
}

func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("Starter/Auth", inertia.Props{
		"mode": "reset", "token": r.PathValue("token"), "email": r.URL.Query().Get("email"),
	})
}

type resetForm struct {
	Token    string `json:"token"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Bind[resetForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Password) < 16 || len(form.Password) > 72 {
		return web.Invalid("password", "Use a password of 16–72 characters.")
	}
	user, err := auth.ResetPassword[models.User](r, strings.TrimSpace(form.Email), form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Your password has been reset.")
	return web.Redirect("/dashboard")
}

func ShowVerificationNotice(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntended("/dashboard")
	}
	return inertia.Render("Starter/Auth", inertia.Props{"mode": "verify", "email": user.Email})
}

func ResendVerification(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntended("/dashboard")
	}
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "We sent a new verification link.")
	return web.Back()
}

func VerifyEmail(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Email verified.")
	return auth.RedirectIntended("/dashboard")
}
