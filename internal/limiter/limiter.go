package limiter

import (
	"fmt"
	"time"
)

// Creates a new CalculationLimiter with the max concurrent calculations
func New(maxConcurrent int) *CalculationLimiter {
	return &CalculationLimiter{
		slots: make(chan struct{}, maxConcurrent),
	}
}

// Acquire attempts to get a calculation slot, will block until one is available,
// returns error if timeout occurs
func (cl *CalculationLimiter) Acquire(timeout time.Duration) error {
	select {
	case cl.slots <- struct{}{}:
		// slot aquired
		return nil
	case <-time.After(timeout):
		// timeout, no slots available
		return fmt.Errorf("timeout: no calculation slots available after %v", timeout)
	}
}

// Releases a calculation slot back to the pool
func (cl *CalculationLimiter) Release() {
	<-cl.slots
}
