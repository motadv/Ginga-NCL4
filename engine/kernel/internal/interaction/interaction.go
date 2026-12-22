// Package interaction is the Interaction Kernel module, the norm's Interaction Manager: Focus, keys held, Recognitions and Key control (A.3.13, A.3.18, per-node-topics).
package interaction

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

const (
	activationKey = "ENTER"
	backKey       = boundary.BackKey
)

var moveAttribute = map[string]string{
	"CURSOR_UP":    "moveUp",
	"CURSOR_DOWN":  "moveDown",
	"CURSOR_LEFT":  "moveLeft",
	"CURSOR_RIGHT": "moveRight",
}

type focus struct {
	path     string
	selected bool
}

// hold keeps Focus off while the body starts, until every display its start awaits has begun (main-player-timing).
type hold struct {
	starting bool
	awaited  map[string]bool
}

func (h hold) holding() bool { return h.starting || len(h.awaited) > 0 }

// consumer is whoever got a key's press, so its release goes to the same one (per-node-topics).
type consumer struct {
	script   boundary.ScriptInstance
	scripted bool
	nested   string
	dropped  bool
}

// State holds Focus, the body's hold on it and who got each key held.
type State struct {
	focus focus
	hold  hold
	// stopping keeps Focus still while the document's media stop one by one, so application.currentFocus outlives the stop (A.3.5 p.112).
	stopping bool
	// startedBefore and restarted tell a restart from the first run, as only a restart starts Focus where currentFocus kept it.
	startedBefore, restarted bool
	keysHeld                 map[string]consumer
}

func Open() State { return State{keysHeld: map[string]consumer{}} }

// Copy shares no mutable value with s.
func (s State) Copy() State {
	s.keysHeld, s.hold.awaited = maps.Clone(s.keysHeld), maps.Clone(s.hold.awaited)
	return s
}

// Focus is the media in Focus, if any, and whether the activation key selected it.
func (s State) Focus() (path string, selected bool) { return s.focus.path, s.focus.selected }

// Peers are the read-only views Interaction needs of the modules that own Key control's state.
type Peers struct {
	Settings SettingsReader
	NCLua    NCLuaReader
	Nested   NestedReader
}

// SettingsReader reads the application group, which names the Key master.
type SettingsReader interface {
	Setting(name string) string
}

// NCLuaReader reads the bridge's launches, which decide whether a script still runs.
type NCLuaReader interface {
	Launch(object string) *boundary.ScriptLaunch
}

// NestedReader says a Nested document under media keeps a Key master of its own.
type NestedReader interface {
	NestedHoldsKeys(media string) bool
}

// Handle keeps Focus and Key control, and asks Presentation control for what they change.
func Handle(v view.Presentation, peers Peers, s *State, req boundary.Request) []boundary.Request {
	r := reaction{v: v, peers: peers, s: s}
	switch q := req.(type) {
	case boundary.InputArrived:
		switch k := q.Body.(type) {
		case boundary.KeyReport:
			if k.Type == boundary.KeyRelease {
				r.release(k.Key)
			} else {
				r.press(k.Key, k.Type == boundary.KeyPress)
			}
		case boundary.Recognition:
			r.recognize(k)
		}
	case boundary.VetScriptEdit:
		arrived := q.Edit
		if arrived.Refusal == "" && r.givesKeyControlAway(q.Object, arrived.Edit) {
			arrived.Refusal = "the script holding key control cannot set application.currentKeyMaster (ADR per-node-topics)"
		}
		r.raise(boundary.ReserveWork{})
		r.raise(arrived)
	case boundary.PendingStartDropped:
		return Handle(v, peers, s, boundary.InitialFocusSettled{Path: q.Path})
	case boundary.PlayerLeft:
		clear(s.keysHeld)
	case boundary.DocumentStarted:
		clear(s.keysHeld)
		s.stopping = false
		s.restarted, s.startedBefore = s.startedBefore, true
	case boundary.DocumentStopping:
		s.stopping = true
	case boundary.DocumentStopped:
		s.stopping = false
		r.settle()
	case boundary.ActionInstructed:
		if r.startsBody(q.Node, q.Action) {
			s.hold = hold{starting: true, awaited: map[string]bool{}}
		}
	case boundary.CascadeEnded:
		if r.startsBody(q.Node, q.Action) {
			r.bodyStarted()
		}
	case boundary.InitialFocusAwaited:
		if s.hold.starting {
			s.hold.awaited[q.Path] = true
		}
	case boundary.InitialFocusSettled:
		if s.hold.awaited[q.Path] {
			delete(s.hold.awaited, q.Path)
			if !s.hold.holding() {
				r.openFocus()
			}
		}
	case boundary.Settled:
		r.settle()
	case boundary.ScriptEnded:
		r.keyMasterEnded(q.Object)
	case boundary.NestedDocumentEnded:
		r.keyMasterEnded(q.Object)
	case boundary.PropertyChanged:
		if q.Property == boundary.CurrentFocus && v.Node(q.Path).IsSettings() {
			r.followCurrentFocus(q.Value)
		}
	case boundary.KeyControlOffered:
		if id, ok := r.takesKeyControl(q.Path); ok {
			r.raise(boundary.SettingSet{Variable: boundary.CurrentKeyMaster, Value: id})
		}
	}
	return r.raised
}

type reaction struct {
	v      view.Presentation
	peers  Peers
	s      *State
	raised []boundary.Request
}

func (r *reaction) raise(req boundary.Request) { r.raised = append(r.raised, req) }

func (r *reaction) recognize(rec boundary.Recognition) {
	if rec.Transition != boundary.TransitionStarts {
		r.raise(boundary.Diagnosed{Diagnostic: diagnostic.TransitionIgnored.New(rec.Class+"["+rec.Key+"]", fmt.Sprintf("%s ignored: a Recognition's start alone is its occurrence", rec.Transition))})
		return
	}
	if eventType, ok := boundary.EventTypeOfClass[rec.Class]; ok {
		r.raise(boundary.Recognized{EventType: eventType, Key: rec.Key})
	}
}

func (r *reaction) ended(c consumer) bool {
	return c.scripted && !r.launchRuns(c.script.Path, c.script.Seq)
}

func (r *reaction) press(key string, tracked bool) {
	object, launch, occurring, master := r.runningKeyMaster()
	nested, nestedMaster := r.nestedKeyMaster()
	var c consumer
	if master && key != backKey {
		c = consumer{script: boundary.ScriptInstance{Path: object, Seq: launch}, scripted: true, dropped: !occurring}
	} else if nestedMaster && (key != backKey || r.peers.Nested.NestedHoldsKeys(nested)) {
		c = consumer{nested: nested}
	}
	if tracked {
		if held, ok := r.s.keysHeld[key]; ok && held != c && !r.ended(held) {
			return
		}
		r.s.keysHeld[key] = c
	}
	switch {
	case c.dropped:
	case c.scripted:
		r.raise(boundary.ScriptKeyed{Script: c.script, Type: boundary.KeyPress, Key: key})
	case c.nested != "":
		r.raise(boundary.NestedKeyed{MediaPath: c.nested, Type: boundary.KeyPress, Key: key, At: r.v.Now()})
	case master || nestedMaster:
		r.endHold()
		r.returnKeyControl()
	default:
		r.navigate(key)
	}
}

func (r *reaction) release(key string) {
	c, ok := r.s.keysHeld[key]
	delete(r.s.keysHeld, key)
	if !ok || c.dropped {
		return
	}
	switch {
	case c.scripted && !r.ended(c):
		r.raise(boundary.ScriptKeyed{Script: c.script, Type: boundary.KeyRelease, Key: key})
	case c.nested != "":
		r.raise(boundary.NestedKeyed{MediaPath: c.nested, Type: boundary.KeyRelease, Key: key, At: r.v.Now()})
	}
}

// navigate offers key control only once the Selection has run, as the selected media must be occurring to take it.
func (r *reaction) navigate(key string) {
	r.endHold()
	r.settle()
	selected := r.applyKeyToFocus(key)
	r.raise(boundary.KeySelected{Key: key, Focused: selected})
	if selected != "" {
		r.raise(boundary.KeyControlOffered{Path: selected})
	}
}

func (r *reaction) applyKeyToFocus(key string) string {
	if attribute, ok := moveAttribute[key]; ok {
		r.move(attribute)
		return ""
	}
	if key != activationKey || r.s.focus.path == "" {
		return ""
	}
	r.setFocus(focus{path: r.s.focus.path, selected: true})
	return r.s.focus.path
}

func (r *reaction) move(attribute string) {
	if r.s.focus.path == "" {
		return
	}
	if target, err := strconv.Atoi(r.v.Property(r.s.focus.path, attribute)); err == nil {
		r.moveFocusTo(target)
	}
}

// moveFocusTo moves Focus to the media holding index, and reports whether one does.
func (r *reaction) moveFocusTo(index int) bool {
	path, ok := focusables(r.v)[index]
	if ok {
		r.setFocus(focus{path: path})
	}
	return ok
}

// followCurrentFocus leaves a key master its Focus, as currentFocus only says where BACK returns it (A.3.13 p.141).
func (r *reaction) followCurrentFocus(value string) {
	index, err := strconv.Atoi(value)
	if _, _, _, master := r.runningKeyMaster(); err != nil || master || r.s.hold.holding() {
		return
	}
	if path, ok := focusables(r.v)[index]; ok && path != r.s.focus.path {
		r.setFocus(focus{path: path})
	}
}

// Only the body's start opens Focus, once its first media are displayed (main-player-timing).
func (r *reaction) startsBody(node *document.Node, action document.Action) bool {
	return action == document.Start && node == r.v.Root()
}

func (r *reaction) bodyStarted() {
	r.s.hold.starting = false
	if r.s.hold.holding() {
		r.setFocus(focus{})
		return
	}
	r.openFocus()
}

// openFocus gives Focus its first media once the body's hold ends; a restart kept application.currentFocus, and Focus is on the media it names (A.3.5 p.112, A.3.13 p.140).
func (r *reaction) openFocus() {
	restarted := r.s.restarted
	r.s.restarted = false
	if index, err := strconv.Atoi(r.peers.Settings.Setting(boundary.CurrentFocus)); restarted && err == nil && r.moveFocusTo(index) {
		return
	}
	r.settle()
}

func (r *reaction) endHold() {
	if r.s.hold.holding() {
		r.s.hold = hold{}
		r.openFocus()
	}
}

// settle keeps Focus where it is while that media may hold it, and otherwise gives it to the lowest focusIndex (A.3.13 p.140).
func (r *reaction) settle() {
	if r.s.hold.holding() || r.s.stopping {
		return
	}
	candidates := focusables(r.v)
	if _, ok := indexOf(candidates, r.s.focus.path); ok {
		r.setFocus(r.s.focus)
		return
	}
	if len(candidates) == 0 {
		r.setFocus(focus{})
		return
	}
	r.setFocus(focus{path: candidates[slices.Min(slices.Collect(maps.Keys(candidates)))]})
}

// keyMasterEnded returns key control when object held it, as key control pertains to the Engine once its master is no longer presented (A.3.5 p.114).
func (r *reaction) keyMasterEnded(object string) {
	if master, ok := r.namedKeyMaster(); ok && master == object {
		r.returnKeyControl()
	}
}

func (r *reaction) returnKeyControl() {
	r.raise(boundary.SettingSet{Variable: boundary.CurrentKeyMaster, Value: ""})
	if r.s.hold.holding() {
		return
	}
	if index, err := strconv.Atoi(r.peers.Settings.Setting(boundary.CurrentFocus)); err == nil && r.moveFocusTo(index) {
		return
	}
	r.setFocus(focus{path: r.s.focus.path})
	r.settle()
}

// setFocus writes application.currentFocus only on a move, so a set of it stands until Focus next moves (A.3.5 p.114).
func (r *reaction) setFocus(f focus) {
	moved := f.path != r.s.focus.path
	changed := moved || f.selected != r.s.focus.selected
	from := r.s.focus.path
	r.s.focus = f
	if changed {
		r.raise(boundary.FocusMoved{From: from, To: f.path})
	}
	if !moved {
		return
	}
	if index, ok := indexOf(focusables(r.v), f.path); ok && r.peers.Settings.Setting(boundary.CurrentFocus) != strconv.Itoa(index) {
		r.raise(boundary.SettingSet{Variable: boundary.CurrentFocus, Value: strconv.Itoa(index)})
	}
}

func indexOf(focusables map[int]string, path string) (int, bool) {
	for index, p := range focusables {
		if path != "" && p == path {
			return index, true
		}
	}
	return 0, false
}

// HoldsKeys says a document's Focus is a script's or a Nested document's, so BACK returns a level instead of navigating.
func HoldsKeys(v view.Presentation, peers Peers) bool {
	r := reaction{v: v, peers: peers}
	if _, _, _, scripted := r.runningKeyMaster(); scripted {
		return true
	}
	_, nested := r.nestedKeyMaster()
	return nested
}

// namedKeyMasterNode is the node application.currentKeyMaster names, running or not.
func (r *reaction) namedKeyMasterNode() *document.Node {
	id := r.peers.Settings.Setting(boundary.CurrentKeyMaster)
	if id == "" {
		return nil
	}
	return nodeNamed(r.v, id)
}

// namedKeyMaster names that node's Reuse object.
func (r *reaction) namedKeyMaster() (string, bool) {
	n := r.namedKeyMasterNode()
	if n == nil {
		return "", false
	}
	return objectPath(n), true
}

// runningKeyMaster is that object while its script runs, as launch.
func (r *reaction) runningKeyMaster() (object string, launch uint64, occurring bool, ok bool) {
	n := r.namedKeyMasterNode()
	if n == nil || !imperative(n) || r.v.StateOfEvent(n.Path, presentation) == document.StateSleeping {
		return "", 0, false, false
	}
	object = objectPath(n)
	l := r.peers.NCLua.Launch(object)
	if l == nil {
		return "", 0, false, false
	}
	return l.Instance.Path, l.Instance.Seq, r.v.StateOfEvent(n.Path, presentation) == document.StateOccurring, true
}

// nestedKeyMaster is the NCL media holding Key control, whose Nested document hears the keys.
func (r *reaction) nestedKeyMaster() (string, bool) {
	object, ok := r.namedKeyMaster()
	if !ok || r.v.StateOfEvent(object, presentation) == document.StateSleeping {
		return "", false
	}
	if !nested(r.v.Node(object)) {
		return "", false
	}
	return object, true
}

func (r *reaction) launchRuns(object string, launch uint64) bool {
	l := r.peers.NCLua.Launch(object)
	return l != nil && l.Instance == boundary.ScriptInstance{Path: object, Seq: launch}
}

// takesKeyControl says the media path has its own navigation and is occurring, so selecting it gives it key control (A.3.13 p.141).
func (r *reaction) takesKeyControl(path string) (string, bool) {
	n := r.v.Node(path)
	if n == nil || r.v.StateOfEvent(path, presentation) != document.StateOccurring || (!imperative(n) && !nested(n)) {
		return "", false
	}
	return n.ID, true
}

var presentation = document.EventKey{EventType: document.EventTypePresentation}

// objectPath names the Reuse group's object, which a member's presentation instance belongs to.
func objectPath(n *document.Node) string {
	if n != nil && n.Group != nil {
		return n.Group.Object().Path
	}
	if n == nil {
		return ""
	}
	return n.Path
}

func imperative(n *document.Node) bool {
	return n != nil && n.Media != nil && n.Media.Imperative()
}

// nested says a media is a whole NCL document played by the Nested documents module (A.3.5 p.112).
func nested(n *document.Node) bool {
	if n == nil || n.Media == nil {
		return false
	}
	return document.IsNCLMediaType(n.Media.MIME())
}

// focusables gives a repeated focusIndex to the first visible media in document order (A.3.13 p.140).
func focusables(v view.Presentation) map[int]string {
	candidates := map[int]string{}
	for _, n := range presentedObjects(v) {
		index, err := strconv.Atoi(focusIndex(v, n))
		if _, held := candidates[index]; err != nil || held || v.Property(n.Path, "visible") == "false" {
			continue
		}
		candidates[index] = n.Path
	}
	return candidates
}

// presentedObjects are the drawn, presented media in document order, each Reuse group named by its object.
func presentedObjects(v view.Presentation) []*document.Node {
	var objects []*document.Node
	if root := v.Root(); root != nil {
		root.Walk(func(n *document.Node) {
			if n.Media == nil || objectPath(n) != n.Path || !n.Drawn() || !presentsObject(v, n) {
				return
			}
			objects = append(objects, n)
		})
	}
	return objects
}

func presentsObject(v view.Presentation, n *document.Node) bool {
	return v.PresentationActive(n.Path) || v.StateOfEvent(n.Path, presentation) != document.StateSleeping
}

func focusIndex(v view.Presentation, n *document.Node) string {
	if n.Media.Referent != nil && n.Group != nil {
		return ""
	}
	return v.Property(n.Path, "focusIndex")
}

// nodeNamed is the node with id, either its composition path or its NCL id.
func nodeNamed(v view.Presentation, id string) *document.Node {
	if id == "" {
		return nil
	}
	nodes := map[string]*document.Node{}
	if root := v.Root(); root != nil {
		root.Walk(func(n *document.Node) {
			nodes[n.Path] = n
		})
	}
	n, err := document.NodeNamed(nodes, id)
	if err != nil {
		return nil
	}
	return n
}

func (r *reaction) givesKeyControlAway(object string, edit boundary.Edit) bool {
	script := r.v.Node(object)
	if edit.Command != boundary.CommandSetPropertyValue || script == nil || r.v.StateOfEvent(object, presentation) == document.StateSleeping {
		return false
	}
	n := nodeNamed(r.v, edit.NodeID)
	if n == nil {
		return false
	}
	a, err := r.v.Addressing().Edited(n, edit.PropertyID)
	if err != nil || a.Anchor() != document.Anchor(boundary.CurrentKeyMaster) || !a.Node().IsSettings() {
		return false
	}
	return r.v.Property(a.Node().Path, boundary.CurrentKeyMaster) == script.ID
}
