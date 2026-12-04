package starter

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type Appearance struct {
	Theme    string `json:"theme"`
	Locale   string `json:"locale"`
	Timezone string `json:"timezone"`
}

// PreferencesFor returns the stored preference, creating a default row when the
// user has never saved one.
func PreferencesFor(r *web.Request, user *models.User) (Appearance, error) {
	var preference models.Preference
	err := db.Table("starter_preferences").Where("user_id", "=", user.ID).FirstInto(r, &preference)
	if err == nil {
		return Appearance{Theme: preference.Theme, Locale: preference.Locale, Timezone: preference.Timezone}, nil
	}
	if !db.IsNotFound(err) {
		return Appearance{}, err
	}
	locale := user.Locale
	if locale == "" {
		locale = "en"
	}
	timezone := user.Timezone
	if timezone == "" {
		timezone = "UTC"
	}
	return Appearance{Theme: "system", Locale: locale, Timezone: timezone}, nil
}

func UnreadCount(r *web.Request, userID int64) (int, error) {
	query := db.Table("starter_notifications").
		Where("user_id", "=", userID).
		Where("read_at", "=", nil)
	if TenancyEnabled() && TenantID(r) != 0 {
		query = query.Where("organization_id", "=", TenantID(r))
	}
	return query.Count(r)
}

func ShowAppearance(r *web.Request) *web.Response {
	user := r.User[models.User]()
	appearance, err := PreferencesFor(r, user)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Starter/Preferences", inertia.Props{"appearance": appearance})
}

type appearanceForm struct {
	Theme    string `json:"theme"`
	Locale   string `json:"locale"`
	Timezone string `json:"timezone"`
}

func UpdateAppearance(r *web.Request) *web.Response {
	user := r.User[models.User]()
	form, err := r.Bind[appearanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Theme != "light" && form.Theme != "dark" && form.Theme != "system" {
		return web.Invalid("theme", "The theme must be light, dark or system.")
	}
	if form.Locale != "en" && form.Locale != "es" && form.Locale != "es-MX" {
		return web.Invalid("locale", "The locale is not supported.")
	}
	if len(form.Timezone) > 64 || form.Timezone == "" {
		return web.Invalid("timezone", "The time zone is not valid.")
	}
	now := nowUTC()
	existing, err := db.Table("starter_preferences").Where("user_id", "=", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if existing {
		_, err = db.Table("starter_preferences").Where("user_id", "=", user.ID).Update(r, db.Values{
			"theme": form.Theme, "locale": form.Locale, "timezone": form.Timezone, "updated_at": now,
		})
	} else {
		err = db.Table("starter_preferences").Insert(r, db.Values{
			"user_id": user.ID, "theme": form.Theme, "locale": form.Locale,
			"timezone": form.Timezone, "email_notifications": true, "updated_at": now,
		})
	}
	if err != nil {
		return web.Fail(err)
	}
	Flash(r, "Appearance saved.")
	return web.Back()
}
