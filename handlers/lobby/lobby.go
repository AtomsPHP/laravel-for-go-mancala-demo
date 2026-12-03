package lobby

import (
	"app/services"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	dir := services.Directory(r)
	s := services.From(r)
	ids, err := dir.RandomActive(int64(s.Candidates))
	if err != nil {
		return web.Fail(err)
	}
	games := make([]map[string]any, 0)
	for _, id := range ids {
		if len(games) >= s.DisplayLimit {
			break
		}
		state, err := services.Game(r, id).Snapshot()
		if err != nil {
			continue
		}
		if state.Status != "active" {
			status := state.Status
			if status != "waiting" && status != "finished" {
				status = "expired"
			}
			if err := dir.UpdateStatus(id, status, nil); err != nil {
				return web.Fail(err)
			}
			continue
		}
		games = append(games, map[string]any{"id": id, "url": config.From(r).App.URL + "/games/" + id + "?observe=1", "created_at": state.CreatedAt, "expires_at": state.ExpiresAt, "turn": state.Turn, "stores": state.Stores, "revision": state.Revision})
	}
	return web.JSON(map[string]any{"games": games})
}
