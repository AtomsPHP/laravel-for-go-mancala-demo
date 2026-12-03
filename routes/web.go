package routes

import (
	"app/handlers/games"
	"app/handlers/lobby"
	"app/handlers/tickets"
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", games.Index)
	route.Get("/games/{id}", games.Show)
	route.Post("/api/games", games.Store)
	route.Get("/api/games/in-progress", lobby.Index)
	route.Post("/api/games/{id}/ticket", tickets.Store)
}
