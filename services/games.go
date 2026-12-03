package services

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"regexp"
	"strings"

	dir "app/guests/directory/contract"
	dirhandle "app/guests/directory/handle"
	game "app/guests/game/contract"
	gamehandle "app/guests/game/handle"
	laravelatoms "github.com/AtomsPHP/atoms/go/laravel"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

type Settings struct {
	LifetimeHours, Candidates, DisplayLimit, RefreshMS, DropMS, ReconnectMS, ReconnectMaxMS, TicketMints, TicketTTLMS int
}

func New(env *config.Env, _ *laravel.App) Settings {
	return Settings{
		LifetimeHours: env.Int("MANCALA_GAME_LIFETIME_HOURS", 24),
		Candidates:    env.Int("MANCALA_DISCOVERY_CANDIDATES", 20), DisplayLimit: env.Int("MANCALA_DISCOVERY_LIMIT", 5),
		RefreshMS: env.Int("MANCALA_LOBBY_REFRESH_MS", 15000), DropMS: env.Int("MANCALA_STONE_DROP_MS", 220),
		ReconnectMS: env.Int("MANCALA_RECONNECT_MS", 1200), ReconnectMaxMS: env.Int("MANCALA_RECONNECT_MAX_MS", 15000),
		TicketMints: env.Int("MANCALA_TICKET_MINTS_PER_MINUTE", 30), TicketTTLMS: env.Int("MANCALA_TICKET_TTL_MS", 60000),
	}
}
func From(ctx context.Context) *Settings { return laravel.ServicesOf[*Settings](ctx) }
func Game(ctx context.Context, id string) game.MancalaGame {
	return gamehandle.NewMancalaGame(ctx, laravelatoms.From(ctx), id)
}
func Directory(ctx context.Context) dir.GameDirectory {
	return dirhandle.NewGameDirectory(ctx, laravelatoms.From(ctx), "public-mancala-lobby")
}

var gameID = regexp.MustCompile("^[a-f0-9]{32}$")

func ValidID(id string) bool { return gameID.MatchString(id) }
func NewID() string {
	var id [16]byte
	rand.Read(id[:])
	return hex.EncodeToString(id[:])
}
func Player(r *web.Request) string {
	s := r.Session()
	if id, ok := s.Get("mancala_player_id").(string); ok && id != "" {
		return id
	}
	id := NewID()
	s.Put("mancala_player_id", id)
	return id
}
func TokenMatches(r *web.Request) bool {
	return subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-TOKEN")), []byte(r.Session().Token())) == 1
}

func ObserveRequested(r *web.Request) bool {
	switch strings.ToLower(r.URL.Query().Get("observe")) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
