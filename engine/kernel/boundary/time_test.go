package boundary_test

import (
	"math"
	"testing"
	"time"

	"ncl4/engine/kernel/boundary"
)

func TestSecondsDuration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		seconds float64
		want    time.Duration
	}{
		{"rounds to the nanosecond", 2.6e-9, 3 * time.Nanosecond},
		{"rounds down below half a nanosecond", 2.4e-9, 2 * time.Nanosecond},
		{"whole seconds", 1.5, 1500 * time.Millisecond},
		{"zero", 0, 0},
		{"negative", -1, 0},
		{"NaN", math.NaN(), 0},
		{"positive infinity", math.Inf(1), time.Duration(math.MaxInt64)},
		{"negative infinity", math.Inf(-1), 0},
		{"past the largest duration", math.MaxFloat64, time.Duration(math.MaxInt64)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := boundary.Seconds(tc.seconds).Duration(); got != tc.want {
				t.Errorf("Seconds(%v).Duration() = %v, want %v", tc.seconds, got, tc.want)
			}
		})
	}
}
