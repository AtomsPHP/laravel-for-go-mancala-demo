package game

import (
	"encoding/json"
	"errors"
	"strings"

	"app/guests/game/contract"
	"github.com/AtomsPHP/atoms/go/sdk"
)

type MancalaGame struct{ ctx *sdk.Context }

func New(ctx *sdk.Context) *MancalaGame { return &MancalaGame{ctx} }

var _ contract.MancalaGame = (*MancalaGame)(nil)

const expiryTimer = "expire-game"

func (g *MancalaGame) Create(creator, expiresAt string) (contract.State, error) {
	board, err := json.Marshal(opening())
	if err != nil {
		return contract.State{}, err
	}
	err = g.ctx.Transaction(func() error {
		var existing []struct{ ID int }
		if err := g.ctx.Query(&existing, "SELECT id FROM game"); err != nil {
			return err
		}
		if len(existing) != 0 {
			return errors.New("game_already_exists")
		}
		var due []struct{ MS *int64 }
		if err := g.ctx.Query(&due, "SELECT CAST(round(unixepoch(?, 'subsec') * 1000) AS INTEGER) AS ms", expiresAt); err != nil {
			return err
		}
		if len(due) != 1 || due[0].MS == nil {
			return errors.New("Invalid game expiry")
		}
		if _, err := g.ctx.Execute("INSERT INTO game(id,board,expires_at) VALUES (1,?,?)", string(board), expiresAt); err != nil {
			return err
		}
		if _, err := g.ctx.Execute("INSERT INTO players(seat,client_id) VALUES (0,?)", creator); err != nil {
			return err
		}
		return g.ctx.Schedule(expiryTimer, *due[0].MS)
	})
	if err != nil {
		return contract.State{}, err
	}
	return g.state()
}

func (g *MancalaGame) state() (contract.State, error) {
	var rows []struct {
		Status    string
		Board     string
		Turn      *int
		Revision  int64
		Winner    *int
		CreatedAt string `json:"created_at"`
		ExpiresAt string `json:"expires_at"`
		Players   int
	}
	if err := g.ctx.Query(&rows, `SELECT status,board,turn,revision,winner,created_at,expires_at,
 (SELECT count(*) FROM players) AS players FROM game`); err != nil {
		return contract.State{}, err
	}
	if len(rows) == 0 {
		return contract.State{Status: "missing"}, nil
	}
	row := rows[0]
	var b Board
	if err := json.Unmarshal([]byte(row.Board), &b); err != nil {
		return contract.State{}, err
	}
	return contract.State{ID: g.ctx.Identity.ID, Status: row.Status, Turn: row.Turn, Revision: row.Revision, Winner: row.Winner, Players: row.Players, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, Pits: b.Pits, Stores: b.Stores}, nil
}

func (g *MancalaGame) Snapshot() (contract.State, error) {
	if err := g.expire(false); err != nil {
		return contract.State{}, err
	}
	return g.state()
}

func (g *MancalaGame) queueListing(status, expiresAt string) {
	// Discovery is best-effort. Game state has already committed locally.
	_ = g.ctx.Dispatch("UpdateGameListing", map[string]string{"gameId": g.ctx.Identity.ID, "status": status, "expiresAt": expiresAt})
}

func (g *MancalaGame) expire(alarm bool) error {
	var changed int64
	err := g.ctx.Transaction(func() error {
		var err error
		changed, err = g.ctx.Execute(`UPDATE game SET status='expired',turn=NULL,board='{"pits":[],"stores":[0,0]}'
  WHERE status <> 'expired' AND (? OR julianday(expires_at)<=julianday('now'))`, alarm)
		if err != nil || changed == 0 {
			return err
		}
		if _, err = g.ctx.Execute("DELETE FROM connections"); err != nil {
			return err
		}
		_, err = g.ctx.Execute("DELETE FROM players")
		return err
	})
	if err != nil || changed == 0 {
		return err
	}
	if err = g.ctx.Broadcast("game", map[string]string{"kind": "expired"}); err != nil {
		return err
	}
	g.queueListing("expired", "")
	return nil
}

func (g *MancalaGame) OnTimer(name string) error {
	if name == expiryTimer {
		return g.expire(true)
	}
	return nil
}

func (g *MancalaGame) sendError(conn, code string, state *contract.State) error {
	return g.ctx.SendJSON(conn, struct {
		Kind  string          `json:"kind"`
		Code  string          `json:"code"`
		State *contract.State `json:"state,omitempty"`
	}{"error", code, state})
}

func (g *MancalaGame) OnConnect(conn sdk.Connection, raw json.RawMessage) error {
	var params struct {
		Client string `json:"client_id"`
		Mode   string `json:"mode"`
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &params)
	}
	state, err := g.Snapshot()
	if err != nil {
		return err
	}
	client := strings.TrimSpace(params.Client)
	if client == "" || state.Status == "missing" {
		if err = g.sendError(conn.ID, "game_not_found", nil); err != nil {
			return err
		}
		return g.ctx.Close(conn.ID, 4404, "Game not found")
	}
	if state.Status == "expired" {
		if err = g.sendError(conn.ID, "game_expired", nil); err != nil {
			return err
		}
		return g.ctx.Close(conn.ID, 4408, "Game expired")
	}
	var seat *int
	started := false
	if params.Mode != "observe" {
		err = g.ctx.Transaction(func() error {
			var rows []struct{ Seat int }
			if err := g.ctx.Query(&rows, "SELECT seat FROM players WHERE client_id=?", client); err != nil {
				return err
			}
			if len(rows) > 0 {
				seat = &rows[0].Seat
			} else if state.Status == "waiting" {
				if _, err := g.ctx.Execute("INSERT INTO players(seat,client_id) VALUES (1,?)", client); err != nil {
					return err
				}
				if _, err := g.ctx.Execute("UPDATE game SET status='active'"); err != nil {
					return err
				}
				other := 1
				seat = &other
				started = true
			}
			if seat != nil {
				_, err := g.ctx.Execute("INSERT INTO connections(connection_id,seat) VALUES (?,?)", conn.ID, *seat)
				return err
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	if started {
		state, err = g.state()
		if err != nil {
			return err
		}
	}
	role := "observer"
	if seat != nil {
		role = "player"
	}
	if err = g.ctx.SendJSON(conn.ID, map[string]any{"kind": "welcome", "seat": seat, "role": role, "state": state}); err != nil {
		return err
	}
	if started {
		if err = g.ctx.Broadcast("game", map[string]any{"kind": "started", "state": state}); err != nil {
			return err
		}
		g.queueListing("active", state.ExpiresAt)
	}
	return nil
}

func (g *MancalaGame) OnMessage(conn sdk.Connection, msg sdk.Message) error {
	var command struct {
		Kind     string
		Pit      *int64
		Revision *int64
	}
	if msg.Binary || json.Unmarshal(msg.Data, &command) != nil || command.Kind != "move" || command.Pit == nil || command.Revision == nil {
		return g.sendError(conn.ID, "invalid_message", nil)
	}
	state, err := g.Snapshot()
	if err != nil {
		return err
	}
	if state.Status == "missing" {
		return g.sendError(conn.ID, "game_not_found", nil)
	}
	if state.Status == "expired" {
		return g.sendError(conn.ID, "game_expired", &state)
	}
	var rows []struct{ Seat int }
	if err = g.ctx.Query(&rows, "SELECT seat FROM connections WHERE connection_id=?", conn.ID); err != nil {
		return err
	}
	if len(rows) == 0 {
		return g.sendError(conn.ID, "observer_cannot_move", nil)
	}
	seat := rows[0].Seat
	switch {
	case state.Status != "active":
		return g.sendError(conn.ID, "game_not_active", &state)
	case state.Revision != *command.Revision:
		return g.sendError(conn.ID, "stale_revision", &state)
	case state.Turn == nil || *state.Turn != seat:
		return g.sendError(conn.ID, "not_your_turn", &state)
	}
	// The connection may receive the pre-move snapshot on a rejected command.
	board := Board{Pits: append([]int(nil), state.Pits...), Stores: state.Stores}
	move, err := board.play(seat, *command.Pit)
	if err != nil {
		return g.sendError(conn.ID, err.Error(), &state)
	}
	var turn, winner any
	if move.Winner != nil {
		winner = *move.Winner
		state.Status = "finished"
		state.Turn = nil
	} else {
		next := seat
		if !move.ExtraTurn {
			next = 1 - seat
		}
		state.Turn = &next
		turn = next
	}
	encoded, err := json.Marshal(board)
	if err != nil {
		return err
	}
	if _, err = g.ctx.Execute("UPDATE game SET board=?,status=?,turn=?,winner=?,revision=revision+1", string(encoded), state.Status, turn, winner); err != nil {
		return err
	}
	state.Winner = move.Winner
	state.Pits = board.Pits
	state.Stores = board.Stores
	state.Revision++
	frame := struct {
		Move
		Kind  string         `json:"kind"`
		State contract.State `json:"state"`
	}{move, "moved", state}
	if err = g.ctx.Broadcast("game", frame); err != nil {
		return err
	}
	if move.Winner != nil {
		g.queueListing("finished", state.ExpiresAt)
	}
	return nil
}

func (g *MancalaGame) OnDisconnect(conn sdk.Connection, _ uint16, _ string, _ bool) error {
	_, err := g.ctx.Execute("DELETE FROM connections WHERE connection_id=?", conn.ID)
	return err
}
