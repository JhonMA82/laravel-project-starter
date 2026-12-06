package bootstrap

import (
	"context"

	"github.com/spatie/laravel-health-go"
	"github.com/spatie/laravel-permission-go"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/starter"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Get("/health", health.Simple)
			},
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(web.MiddlewareFunc(starter.RequireActive))
			m.Web.Append(web.MiddlewareFunc(starter.TenantMiddleware))

			m.Web.Append(inertia.Middleware{
				Share:     starter.Share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Packages: []laravel.Package{
			permission.New(func(c *permission.Config) {
				c.Migrate = func(ctx context.Context) error {
					return migrations.CreatePermissionTables(ctx, c.Tables, c.Columns)
				}
			}),
			health.New(func(c *health.Config) {
				c.Checks = []health.Registration{
					health.Register("Database", health.DatabaseCheck{}),
					health.Register("Cache", health.CacheCheck{}),
					health.Register("Disk", health.UsedDiskSpaceCheck{WarnAbove: 80, FailAbove: 95}),
				}
			}),
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
