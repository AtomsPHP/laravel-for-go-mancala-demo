// Package directory implements the lobby's SQLite-backed list of games.
package directory

import (
	"app/guests/directory/contract"

	"github.com/AtomsPHP/atoms/go/sdk"
)

type GameDirectory struct{ ctx *sdk.Context }

func New(ctx *sdk.Context) *GameDirectory { return &GameDirectory{ctx} }

var _ contract.GameDirectory = (*GameDirectory)(nil)

func (d *GameDirectory) Register(id, expiresAt string) error {
	_, err := d.ctx.Execute("INSERT INTO games(game_id,status,expires_at) VALUES (?,'waiting',?) ON CONFLICT(game_id) DO NOTHING", id, expiresAt)
	return err
}
func (d *GameDirectory) UpdateStatus(id, status string, expiresAt *string) error {
	var expiry any
	if expiresAt != nil {
		expiry = *expiresAt
	}
	_, err := d.ctx.Execute(`UPDATE games SET status=?, expires_at=coalesce(?,expires_at)
 WHERE game_id=? AND (status NOT IN ('finished','expired') OR ?='expired')`, status, expiry, id, status)
	return err
}
func (d *GameDirectory) RandomActive(limit int64) ([]string, error) {
	ids := []string{}
	err := d.ctx.Transaction(func() error {
		if _, err := d.ctx.Execute("DELETE FROM games WHERE julianday(expires_at)<=julianday('now') OR status IN ('finished','expired')"); err != nil {
			return err
		}
		var rows []struct {
			ID string `json:"game_id"`
		}
		if err := d.ctx.Query(&rows, "SELECT game_id FROM games WHERE status='active' ORDER BY random() LIMIT max(0,?)", limit); err != nil {
			return err
		}
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		return nil
	})
	return ids, err
}
