package v1

import "github.com/labstack/echo/v4"

// Within the RegisterRoutes method, you can use the provided Echo Group instance (e) to define your routes
// using HTTP methods like GET, POST, PUT, DELETE, etc., along with corresponding route paths and handler functions.
// For example:
func (h Handler) RegisterRoutes(e *echo.Group) {

	// routes for version 1: /v1/...
	v1 := e.Group("/v1")

	// Swagger routes
	v1.GET("/docs", h.getSwaggerIndex)
	v1.GET("/docs/swagger.yml", h.getSwaggerSchema)

	v1.GET("/overload", h.GetOverload)
	v1.POST("/overload", h.PostOverload)
	// v1.POST("/overload-steps", h.PostOverloadSteps)

	v1.POST("/read-and-async-file", h.PostReadAndAsyncFile)
}
