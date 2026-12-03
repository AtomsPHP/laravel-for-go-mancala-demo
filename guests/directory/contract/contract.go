// Package contract is shared by the lobby guest and native Laravel handlers.
package contract

type GameDirectory interface {
	Register(id, expiresAt string) error
	UpdateStatus(id, status string, expiresAt *string) error
	RandomActive(limit int64) ([]string, error)
}
