package directory

import (
	"database/sql"
	"github.com/AtomsPHP/atoms/go/sdk"
	"github.com/AtomsPHP/atoms/go/sdk/harness"
	_ "github.com/mattn/go-sqlite3"
	"os"
	"testing"
)

func TestRetriedRegistrationLateUpdatesAndExpiry(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sql, err := os.ReadFile("migrations/001_games.sql")
	if err != nil {
		t.Fatal(err)
	}
	h, err := harness.Open(db, sdk.Identity{Type: "GameDirectory", ID: "lobby"}, []string{string(sql)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	d := New(h.Context)
	const date = "2099-01-01T00:00:00Z"
	for _, registration := range []struct{ id, expiry string }{{"one", date}, {"old", "2000-01-01"}} {
		if err = d.Register(registration.id, registration.expiry); err != nil {
			t.Fatal(err)
		}
		if err = d.UpdateStatus(registration.id, "active", nil); err != nil {
			t.Fatal(err)
		}
		if err = d.Register(registration.id, registration.expiry); err != nil {
			t.Fatal(err)
		}
	}
	games, err := d.RandomActive(10)
	if err != nil || len(games) != 1 || games[0] != "one" {
		t.Fatal(games, err)
	}
	if err = d.UpdateStatus("one", "finished", nil); err != nil {
		t.Fatal(err)
	}
	if err = d.UpdateStatus("one", "active", nil); err != nil {
		t.Fatal(err)
	}
	games, err = d.RandomActive(10)
	if err != nil || games == nil || len(games) != 0 {
		t.Fatal(games, err)
	}
}
