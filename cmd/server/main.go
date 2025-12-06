package main

import (
	"fmt"
	"net/http"
	"packop/internal/handler"
	"packop/internal/limiter"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	// create optimizer default pack sizes
	defaultPackSizes := []int{250, 500, 1000, 2000, 5000}

	// create concurrency limiter (max 5 concurrent calculations)
	// TODO make this configurable via env variable
	calcLimiter := limiter.New(5)

	// create handler with dependencies
	h := handler.New(calcLimiter, defaultPackSizes)

	// register routes
	e.GET("/api/health", h.Health)
	e.POST("/api/calculate", h.Calculate)

	// start server
	port := ":8080"
	fmt.Printf("Server started, port: %s\n", port)
	if err := e.Start(port); err != nil && err != http.ErrServerClosed {
		e.Logger.Fatal("Server failed to start: ", err)
	}
}
