package bootstrap

import (
	"app/database/migrations"
	"app/jobs"
	"app/routes"
	"app/services"
	laravelatoms "github.com/AtomsPHP/atoms/go/laravel"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{laravelatoms.Package{Jobs: []laravelatoms.Job{laravelatoms.QueueJob[jobs.UpdateGameListing]("UpdateGameListing")}}},
		Routes:   laravel.Routes{Web: routes.Web, Health: "/up"},
		Drivers:  []db.Driver{sqlite.Driver, mysql.Driver}, Migrations: migrations.All,
		Services: laravel.BuildServices(services.New),
	}
}
