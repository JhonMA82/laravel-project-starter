package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/starter"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Post("/v1/webhooks/{token}", starter.ReceiveWebhook)
	route.Get("/version", version)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
