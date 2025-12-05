// File: cmd/server/main.go

package main

import (
	"fmt"
	"net/http"
	"packop/internal/limiter"
	"packop/internal/pack_optimizer"
	"time"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	// create optimizer default pack sizes
	defaultPackSizes := []int{250, 500, 1000, 2000, 5000}

	// create concurrency limiter (max 5 concurrent calculations)
	// TODO make this configurable via env variable
	calcLimiter := limiter.New(5)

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

	// calculate endpoint
	e.POST("/api/calculate", func(c echo.Context) error {
		// try to acquire a calculation slot (wait up to 3 seconds)
		if err := calcLimiter.Acquire(3 * time.Second); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"error": "Server busy processing calculations, please retry in a moment",
			})
		}
		// Always release the slot when done (even if error occurs)
		defer calcLimiter.Release()

		var req struct {
			Items     int   `json:"items"`
			PackSizes []int `json:"pack_sizes"`
		}

		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Invalid request format",
			})
		}

		// basic validation
		if req.Items <= 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Items must be greater than 0",
			})
		}

		if len(req.PackSizes) == 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Pack sizes cannot be empty",
			})
		}

		// use request packs data, or default if not provided
		packSizes := req.PackSizes
		if len(packSizes) == 0 {
			packSizes = defaultPackSizes
		}

		optimizer := pack_optimizer.NewOptimizer(packSizes)
		if optimizer == nil {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Invalid pack sizes",
			})
		}

		// calculate optimal packs
		result := optimizer.Calculate(req.Items)

		// return response
		return c.JSON(http.StatusOK, map[string]interface{}{
			"packs": result,
		})
	})

	// start server
	port := ":8080"
	fmt.Printf("Server started, port: %s\n", port)
	if err := e.Start(port); err != nil && err != http.ErrServerClosed {
		e.Logger.Fatal("Server failed to start: ", err)
	}
}
