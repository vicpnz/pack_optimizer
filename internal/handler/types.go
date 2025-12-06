package handler

import "packop/internal/limiter"

// Handler has dependencies for all HTTP handlers
type Handler struct {
	calcLimiter      *limiter.CalculationLimiter
	defaultPackSizes []int
}
