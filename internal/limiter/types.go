package limiter

// CalculationLimiter controls the number of concurrent calculations
// using a semaphore pattern with a buffered channel
type CalculationLimiter struct {
	slots chan struct{}
}
