package wire

type Properties map[string]any

type Length struct {
	Fraction float64 `json:"fraction"`
	Px       float64 `json:"px"`
}

// Change is a property's value while a Gradual attribution runs, which the Player draws on its own frames from StartedAt (ADR gradual-attribution).
type Change struct {
	From any `json:"from"`
	To   any `json:"to"`
	// StartedAt is in epoch milliseconds, as a Display record's shownAt.
	StartedAt int64   `json:"startedAt"`
	Duration  float64 `json:"duration"`
	// Steps is the share of the whole change each step covers, one per colour channel; absent, the change is linear.
	Steps []float64 `json:"steps,omitempty"`
}
