// File: cmd/server/main.go

package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	e.GET("/api/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	e.GET("/api/test", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Server is working",
		})
	})

	// Start server
	port := ":8080"
	fmt.Printf("Server started, port: %s\n", port)
	if err := e.Start(port); err != nil && err != http.ErrServerClosed {
		e.Logger.Fatal("Server failed to start: ", err)
	}
}
