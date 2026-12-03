package games

import (
	"app/resources"
	"app/services"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"time"
)

func Index(r *web.Request) *web.Response { return page(r, nil) }
func Show(r *web.Request) *web.Response {
	id := r.PathValue("id")
	if !services.ValidID(id) {
		return web.Abort(404)
	}
	return page(r, &id)
}
func page(r *web.Request, id *string) *web.Response {
	services.Player(r)
	s := services.From(r)
	mode := "player"
	if services.ObserveRequested(r) {
		mode = "observe"
	}
	html, err := resources.Page(r.Session().Token(), map[string]any{
		"gameId": id, "mode": mode, "gameLifetimeHours": s.LifetimeHours, "lobbyRefreshMs": s.RefreshMS, "stoneDropMs": s.DropMS, "reconnectMs": s.ReconnectMS, "reconnectMaxMs": s.ReconnectMaxMS,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(html)
}
func Store(r *web.Request) *web.Response {
	if !services.TokenMatches(r) {
		return web.Abort(419)
	}
	id := services.NewID()
	deadline := time.Now().UTC().Add(time.Duration(services.From(r).LifetimeHours) * time.Hour).Format(time.RFC3339)
	state, err := services.Game(r, id).Create(services.Player(r), deadline)
	if err != nil {
		return web.Fail(err)
	}
	if err := services.Directory(r).Register(id, deadline); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"id": id, "url": config.From(r).App.URL + "/games/" + id, "expires_at": deadline, "state": state}).WithStatus(201)
}
