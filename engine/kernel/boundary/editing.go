package boundary

import (
	"time"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// EditArrived hands Editing an editing command; Refusal is a reason it is ignored that only the sender's side knows.
type EditArrived struct {
	Edit    Edit
	Script  bool
	Refusal string
}

// EditDue runs a delayed edit as a timer Reaction of its own, before work due with it that was scheduled after it, by Scheduled.
type EditDue struct {
	Due       time.Time
	Scheduled uint64
}

// EditElapsed reaches Editing while Presentation control handles EditDue.
type EditElapsed struct{}

// EditSettled tells Editing whether Presentation control applied what it asked, so it keeps or drops the new documents (ADR editing).
type EditSettled struct{ Err error }

// EditAnswered asks for the edit's result to go to its sender.
type EditAnswered struct{ Result EditResult }

// DocumentCommanded asks Presentation control to start, stop, pause or resume the document; Bound is the kept document a start presents afresh.
type DocumentCommanded struct {
	Command     string
	InterfaceID string
	// StartTime is the past instant a startDocument starts the document at, zero for one that starts now.
	StartTime time.Time
	Bound     *document.Document
	Warnings  []diagnostic.Diagnostic
}

// PropertyEdited asks Presentation control to set the property.
type PropertyEdited struct {
	Path, Property, Value string
}

// PropertyChecked asks Presentation control to check the value against its rule, without a presentation to set it in.
type PropertyChecked struct {
	Path, Property, Value string
}

// EditRevised asks Presentation control to graft the revised node, interface or link into the running tree.
type EditRevised struct {
	Edit     Edit
	Bound    *document.Document
	Warnings []diagnostic.Diagnostic
	Path     string
	Replaced *LinkAt
	Removed  LinkAt
}

type LinkAt struct {
	Composite string
	Index     int
	ID        string
}

func (EditArrived) kernelRequest()       {}
func (EditDue) kernelRequest()           {}
func (EditElapsed) kernelRequest()       {}
func (EditSettled) kernelRequest()       {}
func (EditAnswered) kernelRequest()      {}
func (DocumentCommanded) kernelRequest() {}
func (PropertyEdited) kernelRequest()    {}
func (PropertyChecked) kernelRequest()   {}
func (EditRevised) kernelRequest()       {}

func (EditArrived) Name() string       { return "edit-arrived" }
func (EditDue) Name() string           { return "edit-due" }
func (EditElapsed) Name() string       { return "edit-elapsed" }
func (EditSettled) Name() string       { return "edit-settled" }
func (EditAnswered) Name() string      { return "edit-answered" }
func (DocumentCommanded) Name() string { return "document-commanded" }
func (PropertyEdited) Name() string    { return "property-edited" }
func (PropertyChecked) Name() string   { return "property-checked" }
func (EditRevised) Name() string       { return "edit-revised" }
