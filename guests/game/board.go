// Package game implements the Mancala game Atom.
package game

import "errors"

type Board struct {
	Pits   []int  `json:"pits"`
	Stores [2]int `json:"stores"`
}

type Drop struct {
	Kind   string `json:"kind"`
	Index  *int   `json:"index,omitempty"`
	Player *int   `json:"player,omitempty"`
}

type Capture struct {
	Pit      int `json:"pit"`
	Opposite int `json:"opposite"`
	Stones   int `json:"stones"`
}

type Move struct {
	Actor     int      `json:"actor"`
	SourcePit int      `json:"source_pit"`
	Path      []Drop   `json:"path"`
	Capture   *Capture `json:"capture"`
	ExtraTurn bool     `json:"extra_turn"`
	Winner    *int     `json:"-"`
}

func opening() Board {
	return Board{Pits: []int{4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4}}
}

func (b *Board) play(seat int, pit int64) (Move, error) {
	if pit < 0 || pit >= 12 || int(pit)/6 != seat {
		return Move{}, errors.New("pit_not_owned")
	}
	source := int(pit)
	stones := b.Pits[source]
	if stones == 0 {
		return Move{}, errors.New("pit_empty")
	}
	b.Pits[source] = 0
	pos := source + seat
	store := 6 + seat*7
	m := Move{Actor: seat, SourcePit: source, Path: make([]Drop, 0, stones)}
	for range stones {
		pos = (pos + 1) % 14
		if pos == 6+(1-seat)*7 {
			pos = (pos + 1) % 14
		}
		if pos == store {
			b.Stores[seat]++
			m.Path = append(m.Path, Drop{Kind: "store", Player: &seat})
			continue
		}
		index := pos
		if pos > 6 {
			index--
		}
		b.Pits[index]++
		m.Path = append(m.Path, Drop{Kind: "pit", Index: &index})
	}
	last := m.Path[len(m.Path)-1].Index
	if last != nil && *last/6 == seat && b.Pits[*last] == 1 && b.Pits[11-*last] > 0 {
		opp := 11 - *last
		m.Capture = &Capture{Pit: *last, Opposite: opp, Stones: b.Pits[opp] + 1}
		b.Stores[seat] += m.Capture.Stones
		b.Pits[*last], b.Pits[opp] = 0, 0
	}
	var remaining [2]int
	for i, n := range b.Pits {
		remaining[i/6] += n
	}
	if remaining[0] == 0 || remaining[1] == 0 {
		for i := range b.Pits {
			b.Pits[i] = 0
		}
		b.Stores[0] += remaining[0]
		b.Stores[1] += remaining[1]
		winner := -1
		if b.Stores[0] > b.Stores[1] {
			winner = 0
		} else if b.Stores[1] > b.Stores[0] {
			winner = 1
		}
		m.Winner = &winner
	} else {
		m.ExtraTurn = pos == store
	}
	return m, nil
}
