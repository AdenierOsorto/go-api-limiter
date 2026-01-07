package limiter

import (
	"context"

	"github.com/AdenierOsorto/go-api-limiter/internal/limiter/entity"
)

type Service interface {
	PostOverload(ctx context.Context, PostOverload entity.PostOverload) error
	PostReadAndAsyncFile(ctx context.Context, fileAsync entity.PostReadAndAsyncFile) error
	// PostOverloadSteps(ctx context.Context, PostOverload entity.PostOverload) error
}

type Repository interface {
}
