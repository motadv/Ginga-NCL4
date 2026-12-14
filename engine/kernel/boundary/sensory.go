package boundary

// SensoryEffect creates and drives one renderer instance per effect element (A.4.8.1 p.190).
type SensoryEffect struct {
	Path string
	// Type is the effect's type, such as WindType (A.3.19 p.150).
	Type       string
	Action     string
	Anchor     string
	Properties Properties
}
