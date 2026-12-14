package wire

// NodeEntry is one node of {doc}/nodes; ID is the Composition path, the body's its own id.
type NodeEntry struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	MIME   string `json:"mime,omitempty"`
	Src    string `json:"src,omitempty"`
	Device string `json:"device,omitempty"`
}

type InterfaceEntry struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

type Head struct {
	Fonts []FontFace `json:"fonts"`
}

type Action struct {
	Action string  `json:"action"`
	From   float64 `json:"from,omitempty"`
	Freeze bool    `json:"freeze,omitempty"`
}
