package repository_world

import (
	"github.com/dqso/mincer/server/internal/log"
)

type Repository struct {
	logger log.Logger

	projectileIDPool uint64
}

func NewRepository(logger log.Logger) *Repository {
	r := &Repository{
		logger:           logger.With(log.Module("repo_token")),
		projectileIDPool: 0,
	}

	return r
}
