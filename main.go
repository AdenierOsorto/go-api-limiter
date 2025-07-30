package main

import (
	"context"
	"fmt"

	config "github.com/AdenierOsorto/go-api-limiter/config"
	api "github.com/AdenierOsorto/go-api-limiter/internal/api"
	healthcheck "github.com/AdenierOsorto/go-api-limiter/internal/api/healthcheck"
	handler "github.com/AdenierOsorto/go-api-limiter/internal/api/v1"
	"github.com/AdenierOsorto/go-api-limiter/internal/limiter"
	"github.com/AdenierOsorto/go-api-limiter/internal/limiter/repository"
	"github.com/AdenierOsorto/go-api-limiter/internal/limiter/service"
	"go.uber.org/fx"

	"github.com/labstack/echo/v4"
	log "github.com/sanservices/apilogger/v2"
)

func main() {
	app := fx.New(
		fx.Provide(
			// Initialize context
			context.Background,

			// Intialize log
			log.New,

			// Intialize service configuration
			config.New,

			// Intialize repository layer for databases transactions
			repository.New,

			// Intialize service layer for buisness logic
			service.New,

			// Intialize api server
			api.New,

			// Initialize handlers
			func(config *config.Settings, service limiter.Service) []api.Handler {
				return []api.Handler{
					healthcheck.New(),
					handler.New(config, service),
				}
			},
		),

		fx.Invoke(
			// Print log startup
			func(ctx context.Context, l *log.Logger) {
				l.Info(ctx, log.LogCatStartUp, "Initializing limiter service")
			},

			// Enables the REST API endpoints
			api.RegisterRoutes,

			// Adds the OnStart & OnStop callbacks
			func(lc fx.Lifecycle, ctx context.Context, config *config.Settings, e *echo.Echo) {
				lc.Append(fx.Hook{
					OnStart: func(ctx context.Context) error {
						go startRestAPI(ctx, config, e)

						return nil
					},

					OnStop: func(ctx context.Context) error {
						log.Info(ctx, log.LogCatUncategorized, "Server is shutting down...")
						if err := e.Shutdown(ctx); err != nil {
							log.Error(ctx, log.LogCatUncategorized, "Error shutting down server")
							return err
						}

						return nil
					},
				})
			},
		),
	)
	app.Run()
}

func startRestAPI(ctx context.Context, config *config.Settings, e *echo.Echo) {
	address := fmt.Sprintf(":%d", config.Service.Port)

	log.Infof(ctx, log.LogCatUncategorized, "See swagger at http://localhost:%d/v1/docs", config.Service.Port)

	e.Logger.Fatal(e.Start(address))
}
