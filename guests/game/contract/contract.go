// Package contract is shared by the game guest and native Laravel handlers.
package contract

type MancalaGame interface {
	Create(creator, expiresAt string) (State, error)
	Snapshot() (State, error)
}

type State struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	Players   int    `json:"players"`
	Revision  int64  `json:"revision"`
	Turn      *int   `json:"turn"`
	Winner    *int   `json:"winner"`
	Pits      []int  `json:"pits"`
	Stores    [2]int `json:"stores"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
}
