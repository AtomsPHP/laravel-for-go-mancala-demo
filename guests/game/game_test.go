package game

import (
	"database/sql"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"app/guests/game/contract"
	"github.com/AtomsPHP/atoms/go/sdk"
	"github.com/AtomsPHP/atoms/go/sdk/harness"
	_ "github.com/mattn/go-sqlite3"
)

type table struct {
	*MancalaGame
	h   *harness.Harness
	t   *testing.T
	out []operation
}
type operation struct {
	Op      string
	Frame   string
	Payload string
	Code    int
}
type frame struct {
	Kind    string
	Code    string
	State   contract.State
	Seat    *int
	Role    string
	Payload *frame
	Path    []Drop
}

const future = "2099-01-01T00:00:00Z"

func newTable(t *testing.T, expiry string) *table {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	migration, err := os.ReadFile("migrations/001_game.sql")
	if err != nil {
		t.Fatal(err)
	}
	b := &table{t: t}
	h, err := harness.Open(db, sdk.Identity{Type: "MancalaGame", ID: "one"}, []string{string(migration)}, func(op string, msg json.RawMessage) (any, error) {
		var v operation
		if err := json.Unmarshal(msg, &v); err != nil {
			return nil, err
		}
		b.out = append(b.out, v)
		return map[string]bool{"ok": true}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	b.h = h
	t.Cleanup(func() { h.Close() })
	b.MancalaGame = New(h.Context)
	state, err := b.Create("creator", expiry)
	if err != nil || state.Status != "waiting" {
		t.Fatalf("create: %+v, %v", state, err)
	}
	return b
}
func (b *table) connect(conn, client, mode string) frame {
	b.t.Helper()
	start := len(b.out)
	params, err := json.Marshal(map[string]string{"client_id": client, "mode": mode})
	if err != nil {
		b.t.Fatal(err)
	}
	if err = b.OnConnect(sdk.Connection{ID: conn}, params); err != nil {
		b.t.Fatal(err)
	}
	for _, op := range b.out[start:] {
		if op.Op == "ws.send" {
			return b.decode(op.Payload)
		}
	}
	b.t.Fatal("missing welcome/error")
	return frame{}
}
func (b *table) decode(s string) frame {
	b.t.Helper()
	var f frame
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		b.t.Fatal(err)
	}
	return f
}
func (b *table) message(conn string, data any) frame {
	b.t.Helper()
	msg, err := json.Marshal(data)
	if err != nil {
		b.t.Fatal(err)
	}
	start := len(b.out)
	if err = b.OnMessage(sdk.Connection{ID: conn}, sdk.Message{Data: msg}); err != nil {
		b.t.Fatal(err)
	}
	if len(b.out) != start+1 {
		b.t.Fatalf("unexpected operations: %+v", b.out[start:])
	}
	op := b.out[start]
	if op.Op == "ws.send" {
		return b.decode(op.Payload)
	}
	f := b.decode(op.Frame)
	if f.Payload == nil {
		b.t.Fatal("missing broadcast payload")
	}
	return *f.Payload
}
func (b *table) move(conn string, pit int, rev int64) frame {
	return b.message(conn, map[string]any{"kind": "move", "pit": pit, "revision": rev})
}
func TestSeatsMovesAndReconnect(t *testing.T) {
	b := newTable(t, future)
	if seat := b.connect("watch", "creator", "observe"); seat.Role != "observer" || seat.Seat != nil {
		t.Fatal(seat)
	}
	if seat := b.connect("a", "creator", "play"); seat.Role != "player" || seat.Seat == nil || *seat.Seat != 0 {
		t.Fatal(seat)
	}
	if r := b.move("a", 2, 0); r.Code != "game_not_active" {
		t.Fatal(r)
	}
	if seat := b.connect("b", "other", "play"); seat.State.Status != "active" || seat.Seat == nil || *seat.Seat != 1 {
		t.Fatal(seat)
	}
	if seat := b.connect("c", "third", "play"); seat.Role != "observer" {
		t.Fatal(seat)
	}
	if r := b.message("a", map[string]any{"kind": "move", "revision": 0}); r.Code != "invalid_message" {
		t.Fatal(r)
	}
	if r := b.move("c", 2, 0); r.Code != "observer_cannot_move" {
		t.Fatal(r)
	}
	if r := b.move("b", 6, 0); r.Code != "not_your_turn" {
		t.Fatal(r)
	}
	if r := b.move("a", 6, 0); r.Code != "pit_not_owned" {
		t.Fatal(r)
	}
	r := b.move("a", 2, 0)
	if r.Kind != "moved" || len(r.Path) != 4 || r.Path[3].Kind != "store" || r.State.Revision != 1 {
		t.Fatal(r)
	}
	stale := b.move("a", 2, 0)
	if stale.Code != "stale_revision" || !reflect.DeepEqual(r.State, stale.State) {
		t.Fatal(stale)
	}
	if r := b.move("a", 2, 1); r.Code != "pit_empty" {
		t.Fatal(r)
	}
	if err := b.OnDisconnect(sdk.Connection{ID: "a"}, 1000, "", true); err != nil {
		t.Fatal(err)
	}
	welcome := b.connect("new", "creator", "play")
	if welcome.Seat == nil || *welcome.Seat != 0 || !reflect.DeepEqual(welcome.State, r.State) {
		t.Fatal(welcome)
	}
}
func TestAlarmAndDueReadReleaseSeatsOnce(t *testing.T) {
	for _, alarm := range []bool{false, true} {
		b := newTable(t, future)
		b.connect("a", "creator", "play")
		b.connect("b", "other", "play")
		if alarm {
			if err := b.OnTimer(expiryTimer); err != nil {
				t.Fatal(err)
			}
		} else {
			if _, err := b.ctx.Execute("UPDATE game SET expires_at='2000-01-01'"); err != nil {
				t.Fatal(err)
			}
		}
		s, err := b.Snapshot()
		if err != nil || s.Status != "expired" || s.Players != 0 || s.Turn != nil || len(s.Pits) != 0 {
			t.Fatalf("expiry: %+v %v", s, err)
		}
		if r := b.message("a", map[string]any{"kind": "move", "pit": 2, "revision": 0}); r.Code != "game_expired" {
			t.Fatal(r)
		}
		if r := b.connect("again", "creator", "play"); r.Code != "game_expired" || b.out[len(b.out)-1].Code != 4408 {
			t.Fatal(r)
		}
		if err = b.OnTimer(expiryTimer); err != nil {
			t.Fatal(err)
		}
		if len(b.h.Jobs) != 2 {
			t.Fatalf("jobs: %s", b.h.Jobs)
		}
	}
}
func TestFullGameRecordsWinnerAndQueuesFinalStatus(t *testing.T) {
	b := newTable(t, future)
	b.connect("a", "creator", "play")
	b.connect("b", "other", "play")
	s, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	for moves := 0; moves < 300; moves++ {
		seat := *s.Turn
		pit := seat * 6
		for s.Pits[pit] == 0 {
			pit++
		}
		r := b.move([]string{"a", "b"}[seat], pit, s.Revision)
		if r.Kind != "moved" || r.State.Revision != s.Revision+1 {
			t.Fatal(r)
		}
		s = r.State
		if s.Status == "finished" {
			if s.Turn != nil || s.Winner == nil || s.Stores[0]+s.Stores[1] != 48 {
				t.Fatalf("finished state %+v", s)
			}
			for _, stones := range s.Pits {
				if stones != 0 {
					t.Fatal(s.Pits)
				}
			}
			if len(b.h.Jobs) != 2 {
				t.Fatalf("jobs %s", b.h.Jobs)
			}
			var job struct {
				Job  string
				Args struct{ Status string }
			}
			if json.Unmarshal(b.h.Jobs[1], &job) != nil || job.Job != "UpdateGameListing" || job.Args.Status != "finished" {
				t.Fatalf("final job %s", b.h.Jobs[1])
			}
			return
		}
	}
	t.Fatal("game did not finish")
}
