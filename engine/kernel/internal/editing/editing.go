// Package editing is the Editing Kernel module: the kept and presented documents, edit delays, and re-checking an edit against the whole document (A.3.22.2, D.5.6, ADR editing).
package editing

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser"
)

var managerCommands = []string{
	"openBase", "activateBase", "deactivateBase", "saveBase", "closeBase", "removeBase",
	"addDocument", "addApplication", "removeApplication", "saveApplication", "removeDocument",
}

var headCommands = func() []string {
	var commands []string
	for _, entity := range []string{
		"Region", "RegionBase", "Rule", "RuleBase", "Connector", "ConnectorBase",
		"Descriptor", "DescriptorSwitch", "DescriptorBase", "Transition", "TransitionBase",
		"ImportBase", "ImportedDocumentBase", "ImportNCL", "Font", "FontBase",
	} {
		commands = append(commands, "add"+entity, "remove"+entity)
	}
	return commands
}()

var appliedCommands = []string{
	boundary.CommandSetPropertyValue,
	boundary.CommandStartDocument, boundary.CommandStopDocument, boundary.CommandPauseDocument, boundary.CommandResumeDocument,
	boundary.CommandAddNode, boundary.CommandRemoveNode, boundary.CommandAddInterface, boundary.CommandRemoveInterface,
	boundary.CommandAddLink, boundary.CommandRemoveLink,
}

// State holds the kept and presented documents as values an edit replaces, the edits waiting for their time, and the one Presentation control is applying.
type State struct {
	// A presentation-scoped edit changes only the presented document, a document-scoped one both (D.5.6).
	kept, presented *parser.Graph
	// everStarted says a presentation has begun, so a document with no presented document is stopped rather than not yet started.
	everStarted bool
	ids         uint64
	arrivals    uint64
	waiting     []waiting
	applying    *attempt
}

type waiting struct {
	edit      boundary.Edit
	result    boundary.EditResult
	at        time.Time
	scheduled uint64
	arrival   uint64
}

// before puts a document-scoped edit first among those due at one instant, as the transport's edits take priority (A.4.1 p.178).
func (w waiting) before(o waiting) bool {
	if !w.at.Equal(o.at) {
		return w.at.Before(o.at)
	}
	if transport, other := w.result.Scope == boundary.ScopeDocument, o.result.Scope == boundary.ScopeDocument; transport != other {
		return transport
	}
	return w.arrival < o.arrival
}

// attempt holds what an edit makes until Presentation control settles it, so an error leaves both documents as they were.
type attempt struct {
	result          boundary.EditResult
	kept, presented *parser.Graph
	property        *propertyWrite
	nested          boundary.NestedAdded
	// commandsStop marks the stop this attempt commands, so a settled stop drops the presented document.
	commandsStop bool
}

type propertyWrite struct {
	path, name, value string
	written           bool
}

func Open(syntax any) (State, error) {
	g, ok := syntax.(*parser.Graph)
	if !ok || g == nil {
		return State{}, errors.New("the bundle has no document to edit")
	}
	return State{kept: g.Copy()}, nil
}

// Empty keeps no document, for a caller that has no written graph to check an edit against.
func Empty() State { return State{} }

// Copy shares no mutable value with s, as an edit replaces a document rather than writing into it.
func (s State) Copy() State {
	s.waiting = slices.Clone(s.waiting)
	if s.applying != nil {
		a := *s.applying
		s.applying = &a
	}
	return s
}

func (s State) Kept() Document      { return Document{s.kept} }
func (s State) Presented() Document { return Document{s.presented} }

// hasPresentation says a presented document exists for a presentation-scoped edit to change.
func (s State) hasPresentation() bool { return s.presented != nil }

func noPresentation(result boundary.EditResult) []boundary.Request {
	return []boundary.Request{ignored(result, "the document has no presentation to edit")}
}

// Next is the waiting edit due first, which the composer places among the other modules' work.
func (s State) Next() (boundary.EditDue, bool) {
	i, ok := s.first()
	if !ok {
		return boundary.EditDue{}, false
	}
	w := s.waiting[i]
	return boundary.EditDue{Due: w.at, Scheduled: w.scheduled}, true
}

func (s State) first() (int, bool) {
	if len(s.waiting) == 0 {
		return 0, false
	}
	first := 0
	for i, w := range s.waiting[1:] {
		if w.before(s.waiting[first]) {
			first = i + 1
		}
	}
	return first, true
}

// Handle checks an edit in context, holds it until its time, and asks Presentation control to apply it.
func Handle(v view.Presentation, s *State, req boundary.Request) []boundary.Request {
	switch q := req.(type) {
	case boundary.InputArrived:
		switch k := q.Body.(type) {
		case boundary.Edit:
			return s.take(v, boundary.EditArrived{Edit: k})
		case boundary.MalformedEdit:
			return s.take(v, boundary.EditArrived{Edit: boundary.Edit{ID: k.ID, Command: k.Command}, Refusal: k.Reason})
		}
	case boundary.Transitioned:
		if q.Event == (document.EventKey{EventType: document.EventTypePresentation}) && q.Action == document.Start {
			s.presentationStarted()
		}
	case boundary.DocumentStarted:
		s.presentationStarted()
	case boundary.EditArrived:
		return s.take(v, q)
	case boundary.EditElapsed:
		i, ok := s.first()
		if !ok {
			return nil
		}
		w := s.waiting[i]
		s.waiting = slices.Delete(s.waiting, i, i+1)
		return s.apply(v, w.edit, w.result)
	case boundary.DocumentStopping:
		dropped := slices.SortedFunc(slices.Values(s.waiting), func(a, b waiting) int { return cmp.Compare(a.arrival, b.arrival) })
		s.waiting = nil
		var raised []boundary.Request
		for _, w := range dropped {
			raised = append(raised, ignored(w.result, "the document stopped before the edit was due"))
		}
		return raised
	case boundary.EditSettled:
		return s.settle(v, q.Err)
	}
	return nil
}

// presentationStarted gives a presentation-scoped edit a document to change.
func (s *State) presentationStarted() {
	s.everStarted = true
	if s.presented == nil && s.kept != nil {
		s.presented = s.kept.Copy()
	}
}

func (s *State) take(v view.Presentation, q boundary.EditArrived) []boundary.Request {
	edit, scope := q.Edit, boundary.ScopePresentation
	if q.Script {
		edit.ID = ""
	} else {
		switch edit.Scope {
		case "":
			scope = boundary.ScopeDocument
		case boundary.ScopeDocument, boundary.ScopePresentation:
			scope = edit.Scope
		default:
			return []boundary.Request{ignored(boundary.EditResult{ID: s.idOf(edit), Scope: boundary.ScopeDocument, Command: edit.Command},
				fmt.Sprintf("scope %q is neither %s nor %s", edit.Scope, boundary.ScopeDocument, boundary.ScopePresentation))}
		}
	}
	edit.ID, edit.Scope = s.idOf(edit), scope
	result := boundary.EditResult{ID: edit.ID, Scope: scope, Command: edit.Command}
	if reason := cmp.Or(q.Refusal, s.refusal(v, edit)); reason != "" {
		return []boundary.Request{ignored(result, reason)}
	}
	if param, _ := edit.Fragment(); param != "" && edit.Checked == nil {
		return []boundary.Request{ignored(result, param+" has no checked fragment")}
	}
	if edit.Checked != nil && edit.Checked.Err != nil {
		return []boundary.Request{ignored(result, edit.Checked.Err.Error())}
	}
	wait, err := edit.Time.Wait(v.Now())
	if err != nil {
		return []boundary.Request{ignored(result, err.Error())}
	}
	if edit.Command == boundary.CommandStartDocument {
		start, err := edit.StartInstant()
		if err != nil {
			return []boundary.Request{ignored(result, err.Error())}
		}
		if !start.IsZero() {
			wait = max(wait, start.Sub(v.Now()))
		}
	}
	if wait <= 0 {
		return s.apply(v, edit, result)
	}
	at := v.Now().Add(wait)
	result.Outcome, result.At = boundary.OutcomeScheduled, at.UnixMilli()
	s.arrivals++
	s.waiting = append(s.waiting, waiting{edit: edit, result: result, at: at, scheduled: v.WorkScheduled(), arrival: s.arrivals})
	return []boundary.Request{boundary.EditAnswered{Result: result}}
}

func (s *State) idOf(edit boundary.Edit) string {
	if edit.ID != "" {
		return edit.ID
	}
	s.ids++
	return fmt.Sprintf("edit-%d", s.ids)
}

func (s *State) refusal(v view.Presentation, edit boundary.Edit) string {
	switch {
	case edit.BaseID != "" && edit.BaseID != v.App().Service:
		return fmt.Sprintf("baseId %q names another private base", edit.BaseID)
	case edit.DocumentID != "" && edit.DocumentID != s.kept.Main().ID():
		return fmt.Sprintf("documentId %q names another document", edit.DocumentID)
	case slices.Contains(managerCommands, edit.Command):
		return edit.Command + " manages a private base, which the document's Engine does not (A.3.22.2 Table A.38)"
	case edit.Command == "saveDocument":
		return "saveDocument is not supported yet"
	case slices.Contains(headCommands, edit.Command):
		return edit.Command + " edits a <head> base, which is not supported yet"
	case !slices.Contains(appliedCommands, edit.Command):
		return fmt.Sprintf("%q is no editing command of Table A.38 (A.3.22.2)", edit.Command)
	case edit.Command == boundary.CommandResumeDocument && edit.Scope == boundary.ScopePresentation:
		return "only the transport system resumes the document, so a presentation-scoped resumeDocument is ignored (A.4.1 p.178)"
	}
	return ""
}

func (s *State) apply(v view.Presentation, edit boundary.Edit, result boundary.EditResult) []boundary.Request {
	switch edit.Command {
	case boundary.CommandStopDocument:
		s.applying = &attempt{result: result, commandsStop: true}
		return []boundary.Request{boundary.DocumentCommanded{Command: edit.Command}}
	case boundary.CommandPauseDocument, boundary.CommandResumeDocument:
		s.applying = &attempt{result: result}
		return []boundary.Request{boundary.DocumentCommanded{Command: edit.Command}}
	case boundary.CommandStartDocument:
		presented := s.kept.Copy()
		bound, warnings := parser.Bind(presented)
		if bound == nil {
			return []boundary.Request{ignored(result, "the document has nothing to bind")}
		}
		start, err := edit.StartInstant()
		if err != nil {
			return []boundary.Request{ignored(result, err.Error())}
		}
		s.applying = &attempt{result: result, presented: presented}
		return []boundary.Request{boundary.DocumentCommanded{Command: edit.Command, InterfaceID: edit.InterfaceID, StartTime: start, Bound: bound, Warnings: warnings}}
	case boundary.CommandSetPropertyValue:
		return s.editProperty(v, edit, result)
	}
	return s.revise(v, edit, result)
}

func (s *State) editProperty(v view.Presentation, edit boundary.Edit, result boundary.EditResult) []boundary.Request {
	if !s.hasPresentation() && result.Scope == boundary.ScopePresentation {
		return noPresentation(result)
	}
	path, name, err := editedProperty(v, edit.NodeID, edit.PropertyID)
	if err != nil {
		return []boundary.Request{ignored(result, err.Error())}
	}
	// A property no one wrote still takes a presentation-scoped edit, which no document keeps.
	_, err = writtenIn(s.kept, path, name)
	if err != nil && result.Scope == boundary.ScopeDocument {
		return []boundary.Request{ignored(result, err.Error())}
	}
	s.applying = &attempt{result: result, property: &propertyWrite{path: path, name: name, value: string(edit.Value), written: err == nil}}
	if !s.hasPresentation() {
		return []boundary.Request{boundary.PropertyChecked{Path: path, Property: name, Value: string(edit.Value)}}
	}
	return []boundary.Request{boundary.PropertyEdited{Path: path, Property: name, Value: string(edit.Value)}}
}

func (s *State) revise(v view.Presentation, edit boundary.Edit, result boundary.EditResult) []boundary.Request {
	if !s.hasPresentation() && result.Scope == boundary.ScopePresentation {
		return noPresentation(result)
	}
	if edit.Command == boundary.CommandAddNode {
		if err := insideBundle(edit.URIList); err != nil {
			return []boundary.Request{ignored(result, err.Error())}
		}
	}
	var presented, kept revision
	var err error
	if s.hasPresentation() {
		if presented, err = revised(s.presented, edit); err != nil {
			return []boundary.Request{ignored(result, err.Error())}
		}
	}
	if result.Scope == boundary.ScopeDocument {
		if kept, err = revised(s.kept, edit); err != nil {
			return []boundary.Request{ignored(result, err.Error())}
		}
	}
	// Without a presented document, the kept one is all the edit changes.
	running, bound := presented, presented.bound
	var before *document.Document
	if !s.hasPresentation() {
		running = kept
		// A document that never started still has its initial tree to graft into; a stopped one does not.
		if !s.everStarted {
			bound = kept.bound
		}
		before, _ = parser.Bind(s.kept)
	} else {
		before, _ = parser.Bind(s.presented)
	}
	result.ParentID, result.ElementID = nodeID(running.parent), running.element
	result.Voided = voided(before, running.bound)
	s.applying = &attempt{result: result, kept: kept.graph, presented: presented.graph, nested: nestedIn(edit, running.bound)}
	return []boundary.Request{boundary.EditRevised{Edit: edit, Bound: bound, Path: running.path, Warnings: running.warnings,
		Replaced: running.replaced, Removed: running.removed}}
}

// settle keeps the new documents only once Presentation control applied the edit, as any error rejects the whole command (ADR editing).
func (s *State) settle(v view.Presentation, err error) []boundary.Request {
	a := s.applying
	s.applying = nil
	if a == nil {
		return nil
	}
	if err != nil {
		return []boundary.Request{ignored(a.result, err.Error())}
	}
	if a.commandsStop {
		s.presented = nil
	}
	if p := a.property; p != nil && p.written {
		if s.presented != nil {
			s.presented = writeProperty(s.presented, p)
		}
		if a.result.Scope == boundary.ScopeDocument {
			s.kept = writeProperty(s.kept, p)
			a.result.Document = s.kept.Main().Root.XML()
		}
	}
	if a.presented != nil {
		s.presented = a.presented
	}
	if a.kept != nil {
		s.kept = a.kept
		a.result.Document = s.kept.Main().Root.XML()
	}
	result := a.result
	result.Outcome, result.At, result.Reason = boundary.OutcomeApplied, v.Now().UnixMilli(), ""
	answered := boundary.EditAnswered{Result: result}
	if len(a.nested.Documents) > 0 {
		return []boundary.Request{a.nested, answered}
	}
	return []boundary.Request{answered}
}

// nestedIn places the documents an added node embeds under their media in the edited document.
func nestedIn(edit boundary.Edit, bound *document.Document) boundary.NestedAdded {
	var added boundary.NestedAdded
	if edit.Checked == nil || len(edit.Checked.Nested) == 0 {
		return added
	}
	added.Scripts = edit.Checked.Scripts
	bound.Body.Walk(func(n *document.Node) {
		d, ok := edit.Checked.Nested[n.ID]
		if n.Media == nil || !ok {
			return
		}
		d = boundAfresh(d)
		d.MediaPath = n.Path
		added.Documents = append(added.Documents, boundary.AddedDocument{Media: n, Document: d})
	})
	return added
}

// boundAfresh gives the State documents of its own, as the edit keeps those it came with.
func boundAfresh(d boundary.NestedDocument) boundary.NestedDocument {
	if g, ok := d.Syntax.(*parser.Graph); ok && g != nil {
		d.Document, _ = parser.Bind(g)
	}
	children := make([]boundary.NestedDocument, 0, len(d.Children))
	for _, child := range d.Children {
		children = append(children, boundAfresh(child))
	}
	d.Children = children
	return d
}

func ignored(result boundary.EditResult, reason string) boundary.EditAnswered {
	result.Outcome, result.Reason, result.At = boundary.OutcomeIgnored, reason, 0
	result.ParentID, result.ElementID, result.Voided = "", "", nil
	return boundary.EditAnswered{Result: result}
}

func writeProperty(g *parser.Graph, p *propertyWrite) *parser.Graph {
	next := g.Copy()
	if e, err := writtenIn(next, p.path, p.name); err == nil {
		e.Set("value", p.value)
	}
	return next
}

func writtenIn(g *parser.Graph, path, name string) (*parser.Element, error) {
	w, err := writtenOf(g.Main().Root)
	if err != nil {
		return nil, err
	}
	return w.writtenProperty(path, name)
}

// Document reads one document value; an edit replaces the Graph, never changes it.
type Document struct{ graph *parser.Graph }

func (v Document) Property(path, name string) string {
	if v.graph == nil {
		return ""
	}
	p, err := writtenIn(v.graph, path, name)
	if err != nil {
		return ""
	}
	return p.Value("value")
}

func (v Document) HasNode(path string) bool {
	if v.graph == nil {
		return false
	}
	w, err := writtenOf(v.graph.Main().Root)
	return err == nil && w.element(path) != nil
}

// editedProperty addresses an edit's property from its node to the <property> it names (A.3.6).
func editedProperty(v view.Presentation, nodeID, propertyID string) (path, name string, err error) {
	nodes := map[string]*document.Node{}
	if root := v.Root(); root != nil {
		root.Walk(func(n *document.Node) {
			nodes[n.Path] = n
		})
	}
	n, err := document.NodeNamed(nodes, nodeID)
	if err != nil {
		return "", "", err
	}
	a, err := v.Addressing().Edited(n, propertyID)
	if err != nil {
		return "", "", err
	}
	return a.Node().Path, string(a.Anchor()), nil
}
