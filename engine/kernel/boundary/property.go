package boundary

// PropertyChanged says a node's property took a new value, whether or not an A.22 attribution transition followed.
type PropertyChanged struct {
	Path     string
	Property string
	Value    string
}

func (PropertyChanged) kernelRequest() {}
func (PropertyChanged) Name() string   { return "property-changed" }
