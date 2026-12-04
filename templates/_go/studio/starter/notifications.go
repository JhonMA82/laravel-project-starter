package starter

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func ShowNotifications(r *web.Request) *web.Response {
	user := r.User[models.User]()
	query := db.Table("starter_notifications").Where("user_id", "=", user.ID)
	if TenancyEnabled() && TenantID(r) != 0 {
		query = query.Where("organization_id", "=", TenantID(r))
	}
	notifications, err := query.OrderByDesc("created_at").Limit(50).Get[models.Notification](r)
	if err != nil {
		return web.Fail(err)
	}
	emailEnabled := true
	var preference models.Preference
	if err := db.Table("starter_preferences").Where("user_id", "=", user.ID).FirstInto(r, &preference); err == nil {
		emailEnabled = preference.EmailNotifications
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}
	return inertia.Render("Starter/Notifications", inertia.Props{
		"notifications":        notifications,
		"email_enabled":        emailEnabled,
		"notification_channel": "private-user." + itoa(user.ID),
	})
}

func MarkNotificationRead(r *web.Request) *web.Response {
	user := r.User[models.User]()
	id := r.PathValue("notification")
	if _, err := db.Table("starter_notifications").
		Where("id", "=", id).
		Where("user_id", "=", user.ID).
		Update(r, db.Values{"read_at": time.Now().UTC()}); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func MarkAllNotificationsRead(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if _, err := db.Table("starter_notifications").
		Where("user_id", "=", user.ID).
		Where("read_at", "=", nil).
		Update(r, db.Values{"read_at": time.Now().UTC()}); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

type notificationPreferenceForm struct {
	EmailEnabled bool `json:"email_enabled"`
}

func UpdateNotificationPreferences(r *web.Request) *web.Response {
	user := r.User[models.User]()
	form, err := r.Bind[notificationPreferenceForm]()
	if err != nil {
		return web.Fail(err)
	}
	existing, err := db.Table("starter_preferences").Where("user_id", "=", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if existing {
		_, err = db.Table("starter_preferences").Where("user_id", "=", user.ID).
			Update(r, db.Values{"email_notifications": form.EmailEnabled, "updated_at": time.Now().UTC()})
	} else {
		err = db.Table("starter_preferences").Insert(r, db.Values{
			"user_id": user.ID, "theme": "system", "locale": user.Locale,
			"timezone": user.Timezone, "email_notifications": form.EmailEnabled,
			"updated_at": time.Now().UTC(),
		})
	}
	if err != nil {
		return web.Fail(err)
	}
	Flash(r, "Notification preferences saved.")
	return web.Back()
}

// Notify persists one notification for a user.
func Notify(r *web.Request, userID int64, title, body, category string) error {
	return db.Table("starter_notifications").Insert(r, db.Values{
		"id": newID(), "user_id": userID, "organization_id": TenantID(r),
		"title": title, "body": body, "category": category, "created_at": time.Now().UTC(),
	})
}
