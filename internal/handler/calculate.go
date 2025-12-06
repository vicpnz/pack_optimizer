package handler

import (
	"net/http"
	"packop/internal/pack_optimizer"
	"time"

	"github.com/labstack/echo/v4"
)

// Calculate handles POST /api/calculate
func (h *Handler) Calculate(c echo.Context) error {
	// try to acquire a calculation slot (wait up to 3 seconds)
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
		"result": result,
	})
}
