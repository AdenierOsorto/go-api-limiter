package repository

import (
	"context"

	"errors"

	"github.com/AdenierOsorto/go-api-limiter/config"
	"github.com/AdenierOsorto/go-api-limiter/internal/limiter"
)

// ErrInvalidDBEngine database engine is not supported
var ErrInvalidDBEngine = errors.New("unsoported or missing database engine")

// New repository instance
func New(ctx context.Context, cfg *config.Settings) (limiter.Repository, error) {

	return nil, nil

}
