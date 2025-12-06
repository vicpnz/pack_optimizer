package main

import (
	"net/http"
	"packop/internal/config"
	"packop/internal/handler"
	"packop/internal/limiter"
	"packop/internal/logger"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// load configuration from .env and environment
	cfg := config.Load()
	logger.Init(cfg.LogEnabled)

	e := echo.New()
	// disable Echo's default logger
	e.HideBanner = true
	e.HidePort = true

	// create concurrency limiter (max 5 concurrent calculations)
	// TODO make this configurable via env variable
	calcLimiter := limiter.New(cfg.MaxConcurrent)

	// create handler with dependencies
	h := handler.New(calcLimiter, cfg.DefaultPackSizes)

	// add logging middleware
	e.Use(handler.LoggingMiddleware)

	// Add CORS middleware (add this after creating Echo instance)
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))

	// register routes
	e.GET("/api/health", h.Health)
	e.POST("/api/calculate", h.Calculate)

	// start server
	port := ":" + cfg.Port
	logger.Info("=== Server Starting ===")
	logger.Info("Listening on port %s", port)

	if err := e.Start(port); err != nil && err != http.ErrServerClosed {
		logger.Error("Server failed to start: %v", err)
		e.Logger.Fatal(err)
	}
}
