package handler

import "github.com/labstack/echo/v4"

// Handler defines the interface for all HTTP handlers
// Each handler has a single responsibility
type Handler interface {
	Handle(c echo.Context) error
}
