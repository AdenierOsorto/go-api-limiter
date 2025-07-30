package v1

import (
	"github.com/AdenierOsorto/go-api-limiter/config"
	"github.com/AdenierOsorto/go-api-limiter/internal/limiter"

	"github.com/sanservices/apicore/validator"
)

type Handler struct {
	config   *config.Settings
	service  limiter.Service
	validate *validator.Validator
}

func New(config *config.Settings, service limiter.Service) *Handler {
	return &Handler{
		config:   config,
		service:  service,
		validate: validator.NewValidator(),
	}
}
