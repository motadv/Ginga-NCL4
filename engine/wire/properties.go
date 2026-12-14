package wire

type Properties map[string]any

type Length struct {
	Fraction float64 `json:"fraction"`
	Px       float64 `json:"px"`
}
