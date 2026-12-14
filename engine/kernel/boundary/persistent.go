package boundary

// PersistentMedia drives the Common Core's Persistent Media Player (NBR §7.6).
type PersistentMedia struct {
	Path       string
	Action     string
	MIME       string
	Src        string
	Anchor     string
	From       float64
	Time       float64
	Properties Properties
}
