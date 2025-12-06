package handler

import (
	"packop/internal/logger"
	"time"

	"github.com/labstack/echo/v4"
)

// LoggingMiddleware logs all incoming requests
func LoggingMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		start := time.Now()

		// Process request
		err := next(c)

		// Log after request completes
		duration := time.Since(start)
		status := c.Response().Status
		method := c.Request().Method
		path := c.Request().URL.Path

		logger.Info("%s %s -> %d (%v)", method, path, status, duration)

		return err
	}
}
