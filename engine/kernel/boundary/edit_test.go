package boundary_test

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"ncl4/engine/kernel/boundary"
)

func TestEditTimeWait(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, time string
		want       time.Duration
	}{
		{"seconds", `2.5`, 2500 * time.Millisecond},
		{"no postponement", `0`, 0},
		{"seconds rounded to the nanosecond", `2.6e-9`, 3 * time.Nanosecond},
		{"seconds past the largest duration", `1e300`, time.Duration(math.MaxInt64)},
		{"negative seconds", `-1`, 0},
		{"future instant", `"2026-01-01T12:00:03Z"`, 3 * time.Second},
		{"instant with offset", `"2026-01-01T09:00:01-03:00"`, time.Second},
		{"instant with a time zone suffix", `"2026-01-01T13:00:02+01:00[Europe/Paris]"`, 2 * time.Second},
		{"past instant", `"2026-01-01T11:59:00Z"`, -time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var edit boundary.Edit
			if err := json.Unmarshal([]byte(`{"command":"setPropertyValue","time":`+tc.time+`}`), &edit); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			got, err := edit.Time.Wait(now)
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			if got != tc.want {
				t.Errorf("Wait = %v, want %v", got, tc.want)
			}
		})
	}
	var edit boundary.Edit
	if err := json.Unmarshal([]byte(`{"command":"setPropertyValue","time":"soon"}`), &edit); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if _, err := edit.Time.Wait(now); err == nil {
		t.Error(`Wait of "soon" gave no error, want one: it is no RFC 9557 instant`)
	}
}
