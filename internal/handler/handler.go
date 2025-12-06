package handler

import "packop/internal/limiter"

// New creates a new Handler with the provided dependencies
func New(calcLimiter *limiter.CalculationLimiter, defaultPackSizes []int) *Handler {
	return &Handler{
		calcLimiter:      calcLimiter,
		defaultPackSizes: defaultPackSizes,
	}
}
