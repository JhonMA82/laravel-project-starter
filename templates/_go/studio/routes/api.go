package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/starter"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(
		web.MiddlewareFunc(starter.APIAuthenticate),
		middleware.ThrottlePerMinute(60).WithBucket("api-v1"),
	).Group(func(route *routing.Router) {
		route.Get("/v1/me", starter.MeAPI)
		route.Get("/v1/documents", starter.DocumentsAPI)
		route.Get("/v1/documents/{document}/download", starter.DownloadDocument)
	})

	route.Post("/v1/webhooks/{token}", starter.ReceiveWebhook)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
