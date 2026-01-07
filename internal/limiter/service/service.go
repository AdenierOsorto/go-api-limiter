package service

import (
	"github.com/AdenierOsorto/go-api-limiter/config"
	"github.com/AdenierOsorto/go-api-limiter/internal/limiter"
)

type Service struct {
	config *config.Settings
	repo   limiter.Repository
}

// New returns service instance
func New(config *config.Settings, repo limiter.Repository) limiter.Service {
	return &Service{
		config: config,
		repo:   repo,
	}
}
