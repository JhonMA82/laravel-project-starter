package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/starter"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.Redirect("/dashboard")
	})

	route.Get("/login", starter.ShowLogin).Name("login")
	route.Post("/login", starter.Login)
	route.Get("/register", starter.ShowRegister)
	route.Post("/register", starter.Register)
	route.Get("/forgot-password", starter.ShowForgotPassword)
	route.Post("/forgot-password", starter.SendResetLink)
	route.Get("/reset-password/{token}", starter.ShowResetPassword).Name("password.reset")
	route.Post("/reset-password", starter.ResetPassword)
	route.Post("/logout", starter.Logout).Middleware(auth.Authenticate{})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/email/verify", starter.ShowVerificationNotice).Name("verification.notice")
		route.Post("/email/verification-notification", starter.ResendVerification)
		route.Get("/email/verify/{id}/{hash}", starter.VerifyEmail).Name("verification.verify")
		route.Get("/dashboard", starter.Dashboard)
		route.Get("/components", starter.ShowComponents)

		route.Get("/settings/account", starter.ShowAccount)
		route.Patch("/settings/account", starter.UpdateAccount)
		route.Put("/settings/password", starter.UpdatePassword)
		route.Delete("/settings/sessions", starter.DestroyOtherSessions)
		route.Get("/settings/appearance", starter.ShowAppearance)
		route.Patch("/settings/appearance", starter.UpdateAppearance)

		route.Get("/organizations", starter.ShowOrganizations)
		route.Post("/organizations", starter.StoreOrganization)
		route.Post("/organizations/switch", starter.SwitchOrganization)
		route.Get("/organizations/{organization}/settings", starter.ShowOrganizationSettings)
		route.Patch("/organizations/{organization}/settings", starter.UpdateOrganization)
		route.Post("/organizations/{organization}/invitations", starter.InviteMember)
		route.Delete("/organizations/{organization}/invitations/{invitation}", starter.RevokeInvitation)
		route.Delete("/organizations/{organization}/members/{member}", starter.RemoveMember)
		route.Post("/organizations/{organization}/ownership", starter.TransferOwnership)
		route.Get("/invitations/{token}", starter.ShowInvitation)
		route.Post("/invitations/{token}", starter.AcceptInvitation)
		route.Get("/platform/organizations", starter.ShowPlatformOrganizations)
		route.Patch("/platform/organizations/{organization}", starter.UpdatePlatformOrganization)

		route.Get("/admin/users", starter.ShowUsers)
		route.Post("/admin/users", starter.StoreUser)
		route.Patch("/admin/users/{user}", starter.UpdateUser)
		route.Put("/admin/users/{user}/roles", starter.UpdateUserRoles)
		route.Get("/admin/roles", starter.ShowRoles)
		route.Post("/admin/roles", starter.CreateRole)
		route.Patch("/admin/roles/{role}", starter.UpdateRole)
		route.Delete("/admin/roles/{role}", starter.DeleteRole)

		route.Get("/audit", starter.ShowAudit)
		route.Get("/audit/export", starter.ExportAudit)

		route.Get("/notifications", starter.ShowNotifications)
		route.Post("/notifications/read-all", starter.MarkAllNotificationsRead)
		route.Post("/notifications/{notification}/read", starter.MarkNotificationRead)
		route.Put("/notifications/preferences", starter.UpdateNotificationPreferences)

		route.Get("/documents", starter.ShowDocuments)
		route.Post("/documents", starter.StoreDocument)
		route.Get("/documents/{document}/download", starter.DownloadDocument)
		route.Delete("/documents/{document}", starter.DeleteDocument)

		route.Get("/enterprise", starter.ShowEnterprise)
		route.Post("/enterprise/approvals", starter.RequestApproval)
		route.Post("/enterprise/approvals/{approval}/decision", starter.DecideApproval)
		route.Post("/enterprise/exports", starter.RequestDocumentsExport)
		route.Get("/enterprise/exports/{export}/download", starter.DownloadExport)
		route.Post("/enterprise/webhooks", starter.RegisterWebhook)
		route.Delete("/enterprise/webhooks/{endpoint}", starter.DeleteWebhook)

		route.Get("/settings/api-tokens", starter.ShowTokens)
		route.Post("/settings/api-tokens", starter.IssueToken)
		route.Delete("/settings/api-tokens/{token}", starter.RevokeToken)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
