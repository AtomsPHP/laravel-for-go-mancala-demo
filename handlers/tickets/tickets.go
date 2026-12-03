package tickets

import (
	"app/services"
	laravelatoms "github.com/AtomsPHP/atoms/go/laravel"
	"go.laravel.com/rate"
	"go.laravel.com/web"
	"net/url"
	"strconv"
	"time"
)

func Store(r *web.Request) *web.Response {
	id := r.PathValue("id")
	if !services.ValidID(id) {
		return web.Abort(404)
	}
	if !services.TokenMatches(r) {
		return web.Abort(419)
	}
	s := services.From(r)
	quota, err := rate.Attempt(r, "mancala:ticket:"+r.Session().ID(), rate.PerMinute(s.TicketMints))
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[struct {
		Observe *bool `form:"observe" json:"observe"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	mode := "player"
	observe := services.ObserveRequested(r)
	if input.Observe != nil {
		observe = *input.Observe
	}
	if observe {
		mode = "observe"
	}
	c := laravelatoms.From(r)
	ticket, err := c.Ticket("MancalaGame", id, map[string]string{"client_id": services.Player(r)}, time.Duration(s.TicketTTLMS)*time.Millisecond)
	if err != nil {
		return web.Fail(err)
	}
	socket, err := c.WSURL("MancalaGame", id, url.Values{"channels": {"game"}, "mode": {mode}, "ticket": {ticket.Value}})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"url": socket}).WithHeader("X-RateLimit-Remaining", strconv.Itoa(quota.Remaining))
}
