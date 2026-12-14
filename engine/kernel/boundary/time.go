package boundary

import (
	"math"
	"time"
)

// Seconds is a number of seconds, as the norm writes a time or a delay.
type Seconds float64

// Duration clamps so adding it to an instant cannot overflow.
func (s Seconds) Duration() time.Duration {
	nanos := math.Round(float64(s) * float64(time.Second))
	switch {
	case nanos >= float64(math.MaxInt64):
		return time.Duration(math.MaxInt64)
	case nanos <= 0, math.IsNaN(nanos):
		return 0
	default:
		return time.Duration(nanos)
	}
}
