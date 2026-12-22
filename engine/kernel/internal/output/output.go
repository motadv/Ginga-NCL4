package output

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// State is what the Kernel last published, grouped by the node path (or the node list, head and Focus) it belongs to.
type State struct {
	entries    []boundary.Transition
	stale      stale
	focusMoved bool
	messages   []boundary.Message
	scripts    []boundary.ScriptInstruction
	App        boundary.AppID
	topics     boundary.Projection
	// frozen names the objects whose last frame the Player keeps, each with the composition that bounds it (A.3.11).
	frozen map[string]string
	// pending holds the frame changes this Reaction's transitions asked for, in the order they happened.
	pending []frameChange
	// liveEffects names the sensory effects whose renderer instance is running (A.4.8.1 p.190).
	liveEffects map[string]bool
	// catchUp says whether a document runs through its past, whose seals wait for the present.
	catchUp catchUp
	// diagnostics are those of the seals a catch-up held.
	diagnostics []diagnostic.Diagnostic
}

const (
	nodesGroup = "\x00nodes"
	headGroup  = "\x00head"
	focusGroup = "\x00focus"
)

func Open(app boundary.AppID) State {
	return State{App: app, stale: stale{all: true}, topics: boundary.Projection{}, frozen: map[string]string{}, liveEffects: map[string]bool{}}
}

func (s State) Copy() State {
	s.entries = slices.Clone(s.entries)
	s.stale = s.stale.copy()
	s.messages = slices.Clone(s.messages)
	s.scripts = slices.Clone(s.scripts)
	published := s.topics
	s.topics = make(map[string]map[boundary.Projected]any, len(published))
	for group, topics := range published {
		s.topics[group] = maps.Clone(topics)
	}
	s.frozen = maps.Clone(s.frozen)
	s.pending = slices.Clone(s.pending)
	s.liveEffects = maps.Clone(s.liveEffects)
	s.diagnostics = slices.Clone(s.diagnostics)
	return s
}

// Peers are the read-only views of the modules that own what Output publishes but does not.
type Peers struct {
	Kernel   view.Kernel
	Prepared PreparedReader
	Focus    FocusReader
	Nested   func() ([]view.OutputNode, []view.Font)
}

// PreparedReader says which anchor a media has prepared.
type PreparedReader interface {
	PreparedAnchor(path string) (string, bool)
}

// FocusReader says where Interaction puts Focus.
type FocusReader interface {
	Focus() (path string, selected bool)
}

// Handle turns each finished batch into the Wire contract's projection: the net change of the document's state against what was published last.
// It also owns the frames the Player keeps, which no topic carries (A.3.11).
func Handle(v view.Presentation, peers Peers, own *State, req boundary.Request) []boundary.Request {
	switch r := req.(type) {
	case boundary.RuntimeChanged:
		if r.All {
			own.stale.noteAll()
		}
		own.stale.note(r.Path)
	case boundary.TransitionRecorded:
		own.entries = append(own.entries, transitionEntry(v, peers.Kernel, r.Transition))
		own.stale.note(r.Transition.Path)
		own.stale.note(r.Transition.Object)
	case boundary.FocusMoved:
		own.focusMoved = true
		own.stale.note(r.From)
		own.stale.note(r.To)
	case boundary.RendererChanged:
		own.scripts = append(own.scripts, boundary.ScriptRenderer(r.ID))
	case boundary.ScriptInstructed:
		own.scripts = append(own.scripts, r.Instruction)
	case boundary.ScriptPublished:
		own.messages = append(own.messages, r.Message)
	case boundary.SettingsSnapshot:
		own.scripts = append(own.scripts, boundary.ScriptSettings(r.Values))
	case boundary.EditAnswered:
		own.messages = append(own.messages, r.Result)
	case boundary.PreparationChoiceReleased:
		own.stale.note(r.Path)
	case boundary.PreparationCommand:
		own.preparationCommand(v, r)
	case boundary.PreparationDiscarded:
		own.preparationCommand(v, boundary.PreparationCommand{Path: r.Path, Action: boundary.ActionDiscardPreparation})
	case boundary.PendingStartInstructed:
		own.entries = append(own.entries, boundary.Transition{Path: r.Path, Object: r.Object, Event: document.EventKey{EventType: document.EventTypePresentation}, Action: document.Start, Transition: document.TransitionStarts, Origin: boundary.TransitionCommanded, At: v.Now(), Changed: true, StartAnchor: r.Anchor, From: r.From, Ask: boundary.ActionStart})
	case boundary.PendingStartDropped:
		own.entries = append(own.entries, boundary.Transition{Path: r.Path, Object: r.Object, Event: document.EventKey{EventType: document.EventTypePresentation}, Action: r.Action, Origin: boundary.TransitionCommanded, At: v.Now(), Changed: true, Ask: actionName(r.Action)})
	case boundary.Transitioned:
		own.noteFrame(v, r)
	case boundary.NodesPublished:
		own.stale.noteAll()
		return Handle(v, peers, own, boundary.Sealed{Batch: boundary.Batch{App: own.App}})
	case boundary.DocumentStopped, boundary.DocumentStarted:
		own.pending = append(own.pending, frameChange{body: true})
		own.liveEffects = map[string]bool{}
	case boundary.CatchUpBegan:
		own.catchUp = running
	case boundary.CatchUpEnded:
		own.catchUp = reached
	case boundary.Sealed:
		if own.catchUp == running {
			own.holdSeal(r.Batch)
			return nil
		}
		r.Batch.Transitions = own.entries
		own.entries = nil
		if own.catchUp == reached {
			own.settle(v, peers.Kernel, &r.Batch)
		}
		r.Batch.Messages = append(r.Batch.Messages, own.messages...)
		own.messages = nil
		r.Batch.Scripts = append(r.Batch.Scripts, own.scripts...)
		own.scripts = nil
		publishes := own.publishes(v, r)
		var built boundary.ProjectionBuilt
		if publishes {
			own.focusMoved = false
			built = Read(v, peers, own.stale.take(r.Cause))
		}
		var raised []boundary.Request
		*own, raised = project(*own, r.Batch, publishes, built, v)
		own.catchUp = none
		if built.Full != nil {
			CheckOracle(own, built)
		}
		return raised
	case boundary.Withdraw:
		var raised []boundary.Request
		*own, raised = withdraw(*own)
		return raised
	}
	return nil
}

func (s *State) publishes(v view.Presentation, r boundary.Sealed) bool {
	b := r.Batch
	diagnosed := b.Reaction != nil && len(b.Reaction.Diagnostics) > 0
	return !r.Quiet || s.focusMoved || diagnosed || len(b.Messages) > 0 || len(b.Scripts) > 0 || asksOutput(v, b.Transitions)
}

func project(own State, b boundary.Batch, publishes bool, built boundary.ProjectionBuilt, v view.Presentation) (State, []boundary.Request) {
	w := wireRootOf(v)
	var out []boundary.Message
	changed := map[boundary.Projected]bool{}
	if publishes {
		next := built.Values
		groups := affectedGroups(own.topics, next, built.Changed, built.All)
		list := make([]boundary.Retained, 0, len(built.Values))
		for group := range groups {
			list = append(list, changes(own.topics[group], next[group])...)
			if len(next[group]) == 0 {
				delete(own.topics, group)
			} else {
				own.topics[group] = next[group]
			}
		}
		sortRetained(list)
		for _, c := range list {
			changed[c.At] = true
			out = append(out, c)
		}
	}

	var commands []boundary.Message
	counts := map[boundary.Projected]int{}
	for _, m := range b.Messages {
		for _, t := range translate(m, w) {
			commands = append(commands, t)
			if retained, ok := t.(boundary.Retained); ok {
				counts[retained.At]++
			}
		}
	}
	for _, t := range b.Transitions {
		messages, effects, media := own.wire(v, w, t)
		commands = append(commands, messages...)
		b.Effects = append(b.Effects, effects...)
		b.PersistentMedia = append(b.PersistentMedia, media...)
		for _, m := range messages {
			if retained, ok := m.(boundary.Retained); ok {
				counts[retained.At]++
			}
		}
	}
	b.Transitions = nil
	for _, t := range commands {
		if retained, ok := t.(boundary.Retained); ok && publishes {
			final, projected := built.Values[groupOf(retained.At)][retained.At]
			// One list assignment still sends every member; successive assignments expose only their final value (A.3.6 p.119).
			if changed[retained.At] || (projected && counts[retained.At] > 1) {
				continue
			}
			if projected {
				retained.Value = final
				t = retained
			}
		}
		out = append(out, t)
	}

	frames, frozen := own.frames()
	if own.catchUp == reached {
		frames, out = lastFramesAfter(frames, out, frozen)
	}
	kept, after := netActions(append(frames, out...), frozenSet(own.frozen))
	own.frozen = keepParents(frozen, after)
	own.pending = nil
	b.Messages = kept
	return own, []boundary.Request{boundary.Emit{Batch: b}}
}

// wireRoot is where the wire puts the document's body and root.
type wireRoot struct{ body, root string }

func wireRootOf(v view.Presentation) wireRoot {
	w := wireRoot{body: wireBody(v)}
	if n := v.Root(); n != nil {
		w.root = n.Path
	}
	return w
}

// affectedGroups names the groups a seal's merge must visit.
func affectedGroups(published, next boundary.Projection, changed []string, all bool) map[string]bool {
	groups := map[string]bool{nodesGroup: true, headGroup: true, focusGroup: true}
	if all {
		for group := range published {
			groups[group] = true
		}
		for group := range next {
			groups[group] = true
		}
		return groups
	}
	for _, path := range changed {
		groups[path] = true
	}
	return groups
}

func changes(published, now map[boundary.Projected]any) []boundary.Retained {
	var changed []boundary.Retained
	for at, v := range now {
		if old, ok := published[at]; !ok || !reflect.DeepEqual(old, v) {
			changed = append(changed, boundary.Retained{At: at, Value: v})
		}
	}
	for at := range published {
		if _, ok := now[at]; !ok {
			changed = append(changed, boundary.Retained{At: at, Value: released(at)})
		}
	}
	return changed
}

// released is what a topic says once its state is gone: a preparation released its buffer (A.3.9 p.126), anything else is cleared.
func released(at boundary.Projected) any {
	if at.Leaf == boundary.LeafPrepared {
		return false
	}
	return nil
}

func withdraw(own State) (State, []boundary.Request) {
	published := flatten(own.topics)
	cleared := make([]boundary.Retained, 0, len(published))
	for at := range published {
		cleared = append(cleared, boundary.Retained{At: at})
	}
	own.topics = map[string]map[boundary.Projected]any{}
	own.frozen = map[string]string{}
	own.pending = nil
	own.liveEffects = map[string]bool{}
	return own, []boundary.Request{boundary.Emit{Batch: boundary.Batch{App: own.App, Messages: inOrder(cleared)}}}
}

func frozenSet(frozen map[string]string) map[string]bool {
	set := make(map[string]bool, len(frozen))
	for object := range frozen {
		set[object] = true
	}
	return set
}

func sortRetained(changed []boundary.Retained) {
	slices.SortFunc(changed, func(a, b boundary.Retained) int {
		return cmp.Or(cmp.Compare(a.At.Leaf, b.At.Leaf), cmp.Compare(a.At.Path, b.At.Path),
			cmp.Compare(a.At.Interface, b.At.Interface), cmp.Compare(a.At.Event, b.At.Event), cmp.Compare(a.At.Key, b.At.Key))
	})
}

func inOrder(changed []boundary.Retained) []boundary.Message {
	sortRetained(changed)
	out := make([]boundary.Message, len(changed))
	for i, r := range changed {
		out[i] = r
	}
	return out
}

func groupOf(at boundary.Projected) string {
	switch at.Leaf {
	case boundary.LeafNodes:
		return nodesGroup
	case boundary.LeafHead:
		return headGroup
	case boundary.LeafFocus:
		return focusGroup
	}
	return at.Path
}

func flatten(topics map[string]map[boundary.Projected]any) map[boundary.Projected]any {
	flat := map[boundary.Projected]any{}
	for _, group := range topics {
		maps.Copy(flat, group)
	}
	return flat
}

// CheckOracle applies a seal to published and compares it with a full rebuild, so later seals of one take see the earlier ones.
func CheckOracle(published *State, r boundary.ProjectionBuilt) {
	next := r.Values
	if r.All {
		published.topics = next
	} else {
		for group := range affectedGroups(published.topics, next, r.Changed, false) {
			if len(next[group]) == 0 {
				delete(published.topics, group)
			} else {
				published.topics[group] = next[group]
			}
		}
	}
	if r.Full == nil {
		return
	}
	if drift := differences(flatten(published.topics), flatten(r.Full)); len(drift) != 0 {
		panic(fmt.Sprintf("projection drift after %s: %s", causeName(r.Cause), strings.Join(drift, "; ")))
	}
}

// oracleOff lets a timing run turn off the test-only projection drift check.
var oracleOff bool

// DisableOracle turns off the test-only check that the incremental projection equals a full rebuild.
func DisableOracle() { oracleOff = true }

func oracleOn() bool { return testing.Testing() && !oracleOff }

// differences names every topic where the incremental projection and a full rebuild disagree.
func differences(incremental, full map[boundary.Projected]any) []string {
	var lines []string
	for at, want := range full {
		got, ok := incremental[at]
		if ok && reflect.DeepEqual(got, want) {
			continue
		}
		shown := "<absent>"
		if ok {
			shown = fmt.Sprint(got)
		}
		lines = append(lines, fmt.Sprintf("%s incremental=%s full=%v", topicName(at), shown, want))
	}
	for at, got := range incremental {
		if _, ok := full[at]; !ok {
			lines = append(lines, fmt.Sprintf("%s incremental=%v full=<absent>", topicName(at), got))
		}
	}
	slices.Sort(lines)
	return lines
}

func topicName(at boundary.Projected) string {
	switch at.Leaf {
	case boundary.LeafNodes:
		return "nodes"
	case boundary.LeafHead:
		return "head"
	case boundary.LeafFocus:
		return at.Path + "/focus"
	case boundary.LeafInterfaces:
		return at.Path + "/interfaces"
	case boundary.LeafValue:
		return at.Path + "/" + at.Interface
	case boundary.LeafPrepared:
		return at.Path + "/" + at.Interface + "/prepared"
	case boundary.LeafState:
		return at.Path + "/" + at.Interface + "/" + at.Event + "/state"
	case boundary.LeafOccurrences:
		return at.Path + "/" + at.Interface + "/" + at.Event + "/occurrences"
	case boundary.LeafUser:
		return at.Path + "/" + at.Interface + "/" + at.Event + "/value"
	}
	return fmt.Sprintf("%+v", at)
}

func causeName(cause string) string {
	if cause == "" {
		return "unknown input"
	}
	return cause
}

func translate(m boundary.Message, w wireRoot) []boundary.Message {
	switch m := m.(type) {
	case boundary.ObjectCommand:
		return command(m, w)
	case boundary.Nodes, boundary.Fonts, boundary.Posted:
		return nil
	}
	return []boundary.Message{m}
}

func wirePath(path string, w wireRoot) string {
	if path == "" || path == w.root {
		return w.body
	}
	return w.body + "/" + path
}

func command(m boundary.ObjectCommand, w wireRoot) []boundary.Message {
	at := func(event, anchor string) boundary.Projected {
		return boundary.Projected{Path: wirePath(m.Path, w), Interface: anchor, Event: event}
	}
	act := func(event, action string) []boundary.Message {
		return []boundary.Message{boundary.PlayerAction{At: at(event, ""), Action: action}}
	}
	switch m.Command.Action {
	case boundary.ActionStart:
		start, _ := m.Command.Payload.(boundary.MediaPayload)
		return []boundary.Message{boundary.PlayerAction{At: at(boundary.PresentationEvent, start.Anchor), Action: boundary.ActStart, From: start.From}}
	case boundary.ActionPrepare:
		prepare, _ := m.Command.Payload.(boundary.MediaPayload)
		return []boundary.Message{boundary.PlayerAction{At: at(boundary.PreparationEvent, prepare.Anchor), Action: boundary.ActStart}}
	case boundary.ActionStop:
		return act(boundary.PresentationEvent, boundary.ActStop)
	case boundary.ActionFreeze:
		return []boundary.Message{boundary.PlayerAction{At: at(boundary.PresentationEvent, ""), Action: boundary.ActStop, Freeze: true}}
	case boundary.ActionAbort:
		return act(boundary.PresentationEvent, boundary.ActAbort)
	case boundary.ActionPause:
		return act(boundary.PresentationEvent, boundary.ActPause)
	case boundary.ActionResume:
		return act(boundary.PresentationEvent, boundary.ActResume)
	case boundary.ActionPausePreparation:
		return act(boundary.PreparationEvent, boundary.ActPause)
	case boundary.ActionResumePreparation:
		return act(boundary.PreparationEvent, boundary.ActResume)
	case boundary.ActionDiscardPreparation:
		prepared := at(boundary.PreparationEvent, "")
		prepared.Leaf = boundary.LeafPrepared
		return []boundary.Message{boundary.Retained{At: prepared, Value: false}}
	case boundary.ActionSet:
		set, _ := m.Command.Payload.(boundary.SetPayload)
		var values []boundary.Retained
		for name, v := range set.Properties {
			value := at("", name)
			value.Leaf = boundary.LeafValue
			values = append(values, boundary.Retained{At: value, Value: v})
		}
		return inOrder(values)
	case boundary.ActionSeek:
		seek, _ := m.Command.Payload.(boundary.SeekPayload)
		currentTime := at("", "currentTime")
		currentTime.Leaf = boundary.LeafValue
		return []boundary.Message{boundary.Retained{At: currentTime, Value: seek.Time}}
	}
	return nil
}
