package boundary

import "ncl4/engine/ncl/document"

// EventState is owned by the transition owner; readers receive values, never its mutable storage.
type EventState struct {
	State       document.EventState
	Occurrences int
	Lasting     bool
}
