package handler

import (
	"net/http"
	"packop/internal/logger"
	"packop/internal/pack_optimizer"
	"time"

	"github.com/labstack/echo/v4"
)

// Calculate handles POST /api/calculate
func (h *Handler) Calculate(c echo.Context) error {
	logger.Debug("Calculate request received")

	// try to acquire a calculation slot (wait up to 3 seconds)
	logger.Debug("Attempting to acquire calculation slot")
	if err := h.calcLimiter.Acquire(3 * time.Second); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"error": "Server busy processing calculations, please retry in a moment",
		})
	}

	// release the slot when done
	defer h.calcLimiter.Release()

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

	// use request packs data, or default if not provided
	packSizes := req.PackSizes
	if len(packSizes) == 0 {
		packSizes = h.defaultPackSizes
		logger.Debug("Using default pack sizes: %v", packSizes)
	}

	optimizer := pack_optimizer.NewOptimizer(packSizes)
	if optimizer == nil {
		logger.Error("Invalid pack sizes provided: %v", packSizes)
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid pack sizes",
		})
	}

	// calculate optimal packs
	logger.Info("Calculating optimal packs: items=%d, pack_sizes=%v", req.Items, packSizes)
	calcStart := time.Now()
	result := optimizer.Calculate(req.Items)
	calcDuration := time.Since(calcStart)
	logger.Info("Calculation completed in %v: result=%v", calcDuration, result)

	// return response
	return c.JSON(http.StatusOK, map[string]interface{}{
		"result": result,
	})
}
