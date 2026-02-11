package repository_world

import (
	"log/slog"
	"sync/atomic"
)

func (r *Repository) AcquireProjectileID() uint64 {
	projectileID := atomic.AddUint64(&r.projectileIDPool, 1)
	r.logger.Debug("projectile id has been acquired",
		slog.Uint64("id", projectileID),
	)
	return projectileID
}
