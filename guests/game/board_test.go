package game

import (
	"encoding/json"
	"testing"
)

func TestOpening(t *testing.T) {
	b := opening()
	m, err := b.play(0, 2)
	if err != nil || !m.ExtraTurn || b.Stores != [2]int{1, 0} {
		t.Fatalf("move %v: %v", m, err)
	}
	data, err := json.Marshal(m.Path)
	if err != nil || string(data) != `[{"kind":"pit","index":3},{"kind":"pit","index":4},{"kind":"pit","index":5},{"kind":"store","player":0}]` {
		t.Fatalf("path: %s %v", data, err)
	}
	for _, pit := range []int64{-1, 6, 12, 1 << 62} {
		if _, err := b.play(0, pit); err == nil || err.Error() != "pit_not_owned" {
			t.Fatalf("pit %d: %v", pit, err)
		}
	}
	if _, err := b.play(0, 2); err == nil || err.Error() != "pit_empty" {
		t.Fatal(err)
	}
}
func TestWrap(t *testing.T) {
	for seat := 0; seat < 2; seat++ {
		b := opening()
		pit := seat*6 + 5
		b.Pits[pit] = 15
		m, err := b.play(seat, int64(pit))
		if err != nil || len(m.Path) != 15 || m.Path[0].Kind != "store" || m.Path[13].Kind != "store" || b.Stores[1-seat] != 0 {
			t.Fatalf("seat %d: %+v %v", seat, m, err)
		}
	}
}
func TestCaptureAndSweep(t *testing.T) {
	for _, tc := range []struct {
		stores [2]int
		winner int
	}{{[2]int{20, 20}, 0}, {[2]int{18, 22}, 1}, {[2]int{19, 21}, -1}} {
		b := Board{Pits: []int{0, 1, 0, 0, 0, 0, 0, 0, 1, 2, 0, 0}, Stores: tc.stores}
		m, err := b.play(0, 1)
		if err != nil || m.Capture == nil || *m.Capture != (Capture{2, 9, 3}) || m.Winner == nil || *m.Winner != tc.winner || m.ExtraTurn || b.Stores != [2]int{tc.stores[0] + 3, tc.stores[1] + 1} {
			t.Fatalf("board %+v move %+v: %v", b, m, err)
		}
		for _, n := range b.Pits {
			if n != 0 {
				t.Fatal(b.Pits)
			}
		}
	}
}
