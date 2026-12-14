package view

// Event names an Event by the strings a caller outside the Kernel has.
type Event struct {
	Interface string
	Type      string
	Key       string
}

// Runtime lends scalar reads for one module call; it must not be retained as module state.
type Runtime interface {
	StateOfEvent(path string, event Event) string
	OccurrencesOfEvent(path string, event Event) int
	Property(path, name string) string
}

// Views is everything a module may read of the others: the runtime model and the two documents.
type Views struct {
	Runtime   Runtime
	Kept      Document
	Presented Document
}
