package jobs

import (
	"app/services"
	"context"
)

type UpdateGameListing struct {
	GameID    string `json:"gameId"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expiresAt"`
}

func (j UpdateGameListing) Handle(ctx context.Context) error {
	var expiry *string
	if j.ExpiresAt != "" {
		expiry = &j.ExpiresAt
	}
	return services.Directory(ctx).UpdateStatus(j.GameID, j.Status, expiry)
}
