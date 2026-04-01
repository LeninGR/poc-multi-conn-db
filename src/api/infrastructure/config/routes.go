package config

import (
	"github.com/labstack/echo/v4"

	"poc-multi-conn-db/src/api/infrastructure/handler"
)

// SetupRoutes configures all application routes
func SetupRoutes(e *echo.Echo, h handler.Handler) {
	api := e.Group("/api/v1")
	api.GET("/customers/:id", h.Handle)
}
