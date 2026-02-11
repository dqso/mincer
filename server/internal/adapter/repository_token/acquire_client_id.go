package repository_token

import (
	"context"
	"log/slog"
	"sync/atomic"
)

func (r *Repository) AcquireClientID(ctx context.Context) (uint64, error) {
	clientID := atomic.AddUint64(&r.userIDPool, 1)

	r.logger.Debug("client id has been acquired",
		slog.Uint64("id", clientID),
	)

	return clientID, nil
}
