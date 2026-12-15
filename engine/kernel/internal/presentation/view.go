package presentation

import (
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/propertyrule"
)

// reading answers the views other modules get of Presentation control by path. It reads the State as it is, so it never walks the document nor rebuilds the control.
type reading struct {
	state     *State
	kernel    view.Kernel
	root      func() *document.Node
	now       func() time.Time
	scheduled func() uint64

	resolver   *switchResolver
	addressing document.Addressing
	forecast   descriptorForecast
}

var (
	_ view.Presentation = (*reading)(nil)
	_ propertyReader    = (*reading)(nil)
	_ runtimeSource     = State{}
)

func newReading(s *State, kernel view.Kernel) *reading {
	r := &reading{state: s, kernel: kernel}
	r.forecast = r.forecastDescriptor
	return r
}

// readView is built once per control, so its ports read the same live values.
func (c *Control) readView() *reading {
	if c.read == nil {
		r := newReading(c.state, c.kernel)
		r.root = func() *document.Node { return c.root }
		r.now, r.scheduled = c.clock.Instant, func() uint64 { return c.clock.next }
		r.resolver = &c.switches
		c.read = r
	}
	return c.read
}

func (r *reading) nowTime() time.Time {
	if r.now != nil {
		return r.now()
	}
	return r.state.clock.now
}

func (r *reading) scheduledWork() uint64 {
	if r.scheduled != nil {
		return r.scheduled()
	}
	return r.state.clock.next
}

func (s *State) View(kernel view.Kernel) view.Presentation {
	return newReading(s, kernel)
}

type runtimeSource interface {
	nodeData(*document.Node) *nodeRuntime
	groupInstance(*document.ReuseGroup) *presentationInstance
}

func runtimeDataOf(src runtimeSource, n *document.Node) *nodeRuntime {
	if n == nil {
		return &nodeRuntime{instance: &presentationInstance{}}
	}
	if d := src.nodeData(n); d != nil {
		return d
	}
	instance := src.groupInstance(n.Group)
	if instance == nil {
		instance = &presentationInstance{}
	}
	return &nodeRuntime{instance: instance}
}

func nodeState(src runtimeSource, n *document.Node, key document.EventKey) document.EventState {
	if d := src.nodeData(n); d != nil {
		return d.StateOf(key)
	}
	return document.StateSleeping
}

func nodeOccurrences(src runtimeSource, n *document.Node, key document.EventKey) int {
	if d := src.nodeData(n); d != nil {
		return d.Occurrences(key)
	}
	return 0
}

func anyPresentationActiveIn(src runtimeSource, nodes map[string]*document.Node, path string) bool {
	n := nodes[path]
	if n == nil {
		return false
	}
	if g := n.Group; g != nil && g.Object() == n && groupPresented(src.groupInstance(g)) {
		return true
	}
	if d := src.nodeData(n); d != nil {
		return d.AnyPresentationActive()
	}
	return false
}

func propertyValueOf(src runtimeSource, n *document.Node, forecast descriptorForecast, now time.Time, name string) string {
	return propertyStoreOf(runtimeDataOf(src, n), n, forecast, now).Value(name)
}

func (r *reading) Root() *document.Node {
	if r.root != nil {
		return r.root()
	}
	if r.state.bound == nil {
		return nil
	}
	return r.state.bound.Body
}

func (r *reading) Node(path string) *document.Node {
	if root := r.Root(); root != nil && path == root.Path {
		return root
	}
	return r.state.nodes[path]
}

func (r *reading) Addressing() document.Addressing {
	if r.addressing == nil {
		r.addressing = document.NewAddressing(switchMembers{r.resolverOf()}, startingDeclared)
	}
	return r.addressing
}

func (r *reading) Member(sw *document.Node) *document.Node {
	if sw == nil {
		return nil
	}
	return r.resolverOf().Member(sw.Path)
}

func (r *reading) Now() time.Time { return r.nowTime() }

func (r *reading) WorkScheduled() uint64 { return r.scheduledWork() }

func (r *reading) StateOfEvent(path string, key document.EventKey) document.EventState {
	return r.stateOfKey(path, key)
}

func (r *reading) CompositeState(node *document.Node) document.EventState {
	if node.Path == "" {
		return r.derivedState(node)
	}
	return r.stateOf(node.Path)
}

// A.4.4: a composite's presentation Event follows its children, so its state is read from theirs.
func (r *reading) derivedState(node *document.Node) document.EventState {
	if node.Type == document.NodeSwitch {
		return r.selectedMemberState(node)
	}
	anyOccurring, anyPaused := false, false
	for _, child := range node.Children {
		switch r.stateOf(child.Path) {
		case document.StateOccurring:
			anyOccurring = true
		case document.StatePaused:
			anyPaused = true
		}
	}
	switch {
	case anyOccurring:
		return document.StateOccurring
	case anyPaused:
		return document.StatePaused
	default:
		return document.StateSleeping
	}
}

func (r *reading) selectedMemberState(node *document.Node) document.EventState {
	sel := r.Member(node)
	if sel == nil {
		return document.StateSleeping
	}
	switch r.stateOf(sel.Path) {
	case document.StateOccurring:
		return document.StateOccurring
	case document.StatePaused:
		return document.StatePaused
	default:
		return document.StateSleeping
	}
}

func (r *reading) stateOf(path string) document.EventState {
	return r.stateOfKey(path, wholePresentation)
}

func (r *reading) stateOfKey(path string, key document.EventKey) document.EventState {
	return nodeState(r.state, r.Node(path), key)
}

func (r *reading) OccurrencesOfEvent(path string, key document.EventKey) int {
	return nodeOccurrences(r.state, r.Node(path), key)
}

func (r *reading) getProperty(componentPath, name string) string {
	if a, ok := r.readAt(componentPath, name); ok {
		return r.assessedProperty(a)
	}
	return ""
}

func (r *reading) Property(path, name string) string {
	if n := r.Node(path); n != nil {
		return r.property(n, name)
	}
	return ""
}

func (r *reading) Values(path string) map[string]string {
	if n := r.Node(path); n != nil {
		return propertyStoreOf(runtimeDataOf(r.state, n), n, r.forecast, r.nowTime()).Snapshot()
	}
	return map[string]string{}
}

func (r *reading) ValuesBegun(path string) bool {
	if n := r.Node(path); n != nil {
		return valuesBegun(n, r.state.nodeData(n))
	}
	return false
}

func (r *reading) StartedEventKeys(path string) []document.EventKey {
	d := r.state.nodeData(r.Node(path))
	if d == nil {
		return nil
	}
	var keys []document.EventKey
	for k, sm := range d.sms {
		if sm.begun {
			keys = append(keys, k)
		}
	}
	return keys
}

func (r *reading) assessedProperty(a document.AddressedAnchor) string {
	n, name := a.Node(), a.Anchor()
	if name == currentTimeProperty {
		return r.currentTime(n.Path)
	}
	if v, ok := r.assess(a); ok {
		return v
	}
	return r.property(n, string(name))
}

func (r *reading) Notified(path string, key document.EventKey) bool {
	d := r.state.nodeData(r.state.nodes[path])
	return d == nil || key != wholePresentation || !d.lambdaSilent
}

func (r *reading) FiresThrough(path string, key document.EventKey) bool {
	d := r.state.nodeData(r.state.nodes[path])
	return d != nil && d.sms[key] != nil && d.sms[key].fireThrough()
}

func (r *reading) InstancePresented(path string) bool {
	if n := r.Node(path); n != nil {
		if d := r.state.nodeData(n); d != nil {
			return d.instance.presented()
		}
	}
	return false
}

func (r *reading) PresentationActive(path string) bool {
	if n := r.Node(path); n != nil {
		return runtimeDataOf(r.state, n).AnyPresentationActive()
	}
	return false
}

func (r *reading) App() boundary.AppID { return r.state.app }

func (r *reading) DocumentID() string {
	if r.state.bound == nil {
		return ""
	}
	return r.state.bound.ID
}

func (r *reading) presentedObjects() []*document.Node {
	var objects []*document.Node
	for _, n := range mediaNodes(r.Root()) {
		if instanceName(n) == n.Path && renderedIn(r.state.nodes, n.Path) && r.presentsObject(n) {
			objects = append(objects, n)
		}
	}
	return objects
}

func (r *reading) presentsObject(object *document.Node) bool {
	if groupPresented(r.state.groupInstance(object.Group)) {
		return true
	}
	return r.StateOfEvent(object.Path, wholePresentation) != document.StateSleeping
}

func (r *reading) readAt(componentPath, name string) (document.AddressedAnchor, bool) {
	if n := r.Node(componentPath); n != nil {
		return r.Addressing().Reading(n, name)
	}
	return document.AddressedAnchor{}, false
}

func (r *reading) property(n *document.Node, name string) string {
	return propertyValueOf(r.state, n, r.forecast, r.nowTime(), name)
}

func (r *reading) assess(a document.AddressedAnchor) (string, bool) {
	n := a.Node()
	if n == nil || n.Media == nil || !n.Media.Imperative() || !r.Addressing().IsProperty(a) {
		return "", false
	}
	return r.kernel.Assess(instanceName(n), string(a.Anchor()))
}

func (r *reading) currentTime(path string) string {
	return currentTimeOf(r.state.nodes, r.kernel, r.nowTime(), path)
}

func (r *reading) forecastDescriptor(n *document.Node) document.DescriptorChoice {
	if n == nil || n.Media == nil {
		return document.DescriptorChoice{}
	}
	if n.Media.DescriptorSwitch == nil {
		return n.Media.Choice()
	}
	return r.resolverOf().wouldSelectChoice(n)
}

func (r *reading) resolverOf() *switchResolver {
	if r.resolver == nil {
		r.resolver = &switchResolver{switchState: &r.state.switches, reads: r}
	}
	return r.resolver
}

func (r *reading) evalRule(id string) bool {
	return evaluateRule(id, r.state.bound, r.settingsPath(), r)
}

func (r *reading) settingsPath() string {
	if n := r.state.settingsNode(); n != nil {
		return n.Path
	}
	return ""
}

func (r *reading) anyPresentationActive(path string) bool {
	return anyPresentationActiveIn(r.state, r.state.nodes, path)
}

func (r *reading) InstanceValues(path string) map[string]propertyrule.Value {
	member := r.Node(path)
	if member == nil {
		return map[string]propertyrule.Value{}
	}
	store := propertyStoreOf(runtimeDataOf(r.state, member), member, r.forecast, r.nowTime())
	held := store.values.assigned
	if !valuesBegun(member, r.state.nodeData(member)) {
		held = store.startHeld(r.startingMembers(member))
	}
	return store.runningOrReached(held)
}

func (r *reading) startingMembers(node *document.Node) []*document.Node {
	g := node.Group
	starting := []*document.Node{node}
	if g == nil {
		return starting
	}
	for _, m := range g.Members {
		if m == node || !g.StartsWithInstance(m) || r.StateOfEvent(m.Path, wholePresentation) != document.StateSleeping {
			continue
		}
		if _, chosen := r.switchesChoosing(m); chosen {
			starting = append(starting, m)
		}
	}
	return starting
}

func (r *reading) switchesChoosing(member *document.Node) (switches []*document.Node, chosen bool) {
	for child := member; child.Parent != nil; child = child.Parent {
		if child.Parent.Type != document.NodeSwitch {
			continue
		}
		if r.resolverOf().WouldSelect(child.Parent) != child {
			return nil, false
		}
		switches = append(switches, child.Parent)
	}
	return switches, true
}

func propertyStoreOf(data *nodeRuntime, n *document.Node, forecast descriptorForecast, now time.Time) propertyStore {
	return propertyStore{values: &data.instance.values, node: n, reuse: n.Group, forecast: forecast, now: now}
}

func (r *reading) MainEvent(path string) document.Anchor {
	if n := r.Node(path); n != nil {
		return runtimeDataOf(r.state, n).mainEvent
	}
	return document.LambdaAnchor
}
