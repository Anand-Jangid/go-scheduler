package retry

import (
	"math"
	"math/rand/v2"
	"time"
)


func CalculateBackoff(attempt int, baseDelay, maxDelay time.Duration) time.Duration {
	if attempt <= 0 || baseDelay <= 0 ||maxDelay <= 0 {
		return 0
	}
	backoff := min(float64(baseDelay)*math.Pow(2, float64(attempt-1)), float64(maxDelay))
	return time.Duration(rand.Float64() * backoff) // full jitter
}
