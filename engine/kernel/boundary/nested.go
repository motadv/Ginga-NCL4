package boundary

import (
	"time"

	"ncl4/engine/ncl/document"
)

// NestedDocument is one Nested document of the graph, placed under the media that embeds it.
type NestedDocument struct {
	// MediaPath is the embedding media's Composition path in its parent document.
	MediaPath string
	Document  *document.Document
	// Syntax is the document's written graph, which the Editing module re-checks an edit against.
	Syntax any
	// Children are the Nested documents this one embeds, placed under this document's body.
	Children []NestedDocument
}

// NestedAdded places the documents an edit's added NCL media embed, once the edit is applied (A.3.22.2).
type NestedAdded struct {
	Documents []AddedDocument
	Scripts   map[string][]byte
}

// AddedDocument is one of them, with its embedding media, whose region it is laid out in.
type AddedDocument struct {
	Media    *document.Node
	Document NestedDocument
}

// WireBody is the first topic level of this Nested document under its embedding media.
func (d NestedDocument) WireBody(parentBody string) string {
	body := d.Document.Body.ID
	if body == "" {
		body = d.Document.ID
	}
	return parentBody + "/" + d.MediaPath + "/" + body
}

// NestedStep asks the composer to step a Nested document for one of the media's actions.
type NestedStep struct {
	MediaPath string
	Path      string
	Interface string
	EventType string
	Action    document.Action
	At        time.Time
}

// BoundaryAction translates the document action to this package's order, which differs around Pause, Resume and Abort.
func (s NestedStep) BoundaryAction() Action {
	switch s.Action {
	case document.Start:
		return Start
	case document.Stop:
		return Stop
	case document.Pause:
		return Pause
	case document.Resume:
		return Resume
	default:
		return Abort
	}
}

// NestedKeyed carries a key the parent's Key control handed to a Nested document.
type NestedKeyed struct {
	MediaPath string
	Key       string
	Type      string
	At        time.Time
}

// NestedKeyStep asks the composer to deliver a key to a Nested document.
type NestedKeyStep struct {
	MediaPath string
	Key       string
	Type      string
	At        time.Time
}

// NestedInput is an input routed into a Nested document, delivered in the parent's Reaction.
type NestedInput struct {
	MediaPath string
	Input     Input
}

// SetNestedProperty asks the composer to set a property the embedding media declares on the child interface it names.
type SetNestedProperty struct {
	MediaPath string
	Property  string
	Value     string
	At        time.Time
}

// NestedDue is the composer's request to advance a Nested document to one of its due times.
type NestedDue struct {
	MediaPath string
	To        time.Time
}

// NestedChange is one event an embedding media mirrors from its Nested document.
type NestedChange struct {
	Anchor    document.Anchor
	EventType string
	From, To  string
}

// NestedChanged carries the changes a step made to a Nested document's body and ports.
type NestedChanged struct {
	MediaPath string
	Changes   []NestedChange
}

// NestedDocumentEnded says the presentation of Object, a media playing a Nested document, stopped or aborted.
type NestedDocumentEnded struct{ Object string }

func (NestedDocumentEnded) kernelRequest() {}
func (NestedDocumentEnded) Name() string   { return "nested-document-ended" }

func (NestedStep) kernelRequest()        {}
func (NestedAdded) kernelRequest()       {}
func (NestedKeyed) kernelRequest()       {}
func (NestedKeyStep) kernelRequest()     {}
func (NestedInput) kernelRequest()       {}
func (SetNestedProperty) kernelRequest() {}
func (NestedDue) kernelRequest()         {}
func (NestedChanged) kernelRequest()     {}

func (NestedStep) Name() string        { return "nested-step" }
func (NestedAdded) Name() string       { return "nested-added" }
func (NestedKeyed) Name() string       { return "nested-keyed" }
func (NestedKeyStep) Name() string     { return "nested-key-step" }
func (NestedInput) Name() string       { return "nested-input" }
func (SetNestedProperty) Name() string { return "set-nested-property" }
func (NestedDue) Name() string         { return "nested-due" }
func (NestedChanged) Name() string     { return "nested-changed" }
