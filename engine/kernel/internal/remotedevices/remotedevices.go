// Package remotedevices is the Remote devices Kernel module: one copy per device of each node placed on a device class, with the Links that read it, and every action on the authored node routed to its copies (A.3.10 p.135, A.3.20.4 pp.160–161).
package remotedevices

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// State holds devices per class, copies per authored node, class and device, in-flight copy removals, each switch media's last Placement, and the Links held while a Placement is a class.
type State struct {
	devices map[string][]boundary.RemoteDevice
	copies  map[copyKey]placedCopy
	// dropping tracks copies whose removal is in flight until the copy node itself leaves, so the earlier Links-removed event is recognized as its own.
	dropping   map[string]placedCopy
	placements map[string]string
	nextSuffix map[string]int
	held       map[string][]boundary.ReadingLink
}

type copyKey struct {
	Authored, Class, Device string
}

var presentationKey = document.EventKey{EventType: document.EventTypePresentation}

// placedCopy is one ordinary node made for a device.
type placedCopy struct {
	Path    string
	ID      string
	AreaIDs map[string]string
	Links   []boundary.RemoteLinkRef
}

// Open opens the module with no devices, as the RDM placeholder reports none.
func Open() State {
	return State{devices: map[string][]boundary.RemoteDevice{}, copies: map[copyKey]placedCopy{}, dropping: map[string]placedCopy{},
		placements: map[string]string{}, nextSuffix: map[string]int{}, held: map[string][]boundary.ReadingLink{}}
}

// Known lists the devices each class last had, in class order.
func (s State) Known() []boundary.DevicesChanged {
	known := make([]boundary.DevicesChanged, 0, len(s.devices))
	for _, class := range slices.Sorted(maps.Keys(s.devices)) {
		known = append(known, boundary.DevicesChanged{Class: class, Devices: slices.Clone(s.devices[class])})
	}
	return known
}

func (pc placedCopy) copy() placedCopy {
	pc.AreaIDs = maps.Clone(pc.AreaIDs)
	pc.Links = slices.Clone(pc.Links)
	return pc
}

func (s State) Copy() State {
	c := State{devices: make(map[string][]boundary.RemoteDevice, len(s.devices)), copies: make(map[copyKey]placedCopy, len(s.copies)),
		dropping:   make(map[string]placedCopy, len(s.dropping)),
		placements: maps.Clone(s.placements), nextSuffix: maps.Clone(s.nextSuffix),
		held: make(map[string][]boundary.ReadingLink, len(s.held))}
	for class, devices := range s.devices {
		c.devices[class] = slices.Clone(devices)
	}
	for key, pc := range s.copies {
		c.copies[key] = pc.copy()
	}
	for path, pc := range s.dropping {
		c.dropping[path] = pc.copy()
	}
	for path, links := range s.held {
		c.held[path] = slices.Clone(links)
	}
	return c
}

// Handle keeps the device list, copies and held Links, and answers an action with where it goes.
func Handle(v view.Presentation, s *State, req boundary.Request) []boundary.Request {
	switch r := req.(type) {
	case boundary.DevicesChanged:
		return Handle(v, s, boundary.RemoteDevicesChanged{Class: r.Class, Devices: r.Devices})
	case boundary.RemoteDevicesChanged:
		s.devices[r.Class] = slices.Clone(r.Devices)
		return s.reconcile(v)
	case boundary.StructureRevised:
		return s.structureRevised(v, r)
	case boundary.DocumentStarted:
		return s.presented(v)
	case boundary.RouteRemoteAction:
		return s.route(v, r.Request)
	case boundary.Transitioned:
		if r.Event == (document.EventKey{EventType: document.EventTypePresentation}) {
			return s.copyTransitioned(v, r.Path)
		}
	}
	return nil
}

// presented forgets what a re-presented document no longer has, as its Links start afresh, then makes copies match it.
func (s *State) presented(v view.Presentation) []boundary.Request {
	s.held = map[string][]boundary.ReadingLink{}
	s.dropping = map[string]placedCopy{}
	for key, pc := range s.copies {
		if v.Node(pc.Path) == nil {
			delete(s.copies, key)
		}
	}
	for path := range s.nextSuffix {
		if len(s.copiesOf(path)) == 0 {
			delete(s.nextSuffix, path)
		}
	}
	for path := range s.placements {
		if len(s.copiesOf(path)) == 0 {
			delete(s.placements, path)
		}
	}
	return s.reconcile(v)
}

// route decides where an action on a placed node goes; a Base device leaves it to its owner.
func (s *State) route(v view.Presentation, req boundary.ActionRequest) []boundary.Request {
	node := v.Node(req.Address.Path)
	if node == nil || node.Media == nil || s.isCopy(req.Address.Path) {
		return []boundary.Request{routed(req)}
	}
	var raised []boundary.Request
	if req.EventType == document.EventTypePresentation && req.Action == document.Start {
		raw := node.Media.Placement()
		s.placements[req.Address.Path] = raw
		p := parsePlacement(raw)
		raised = append(raised, s.applyPlacement(v, node, p)...)
		if p.base {
			// The authored node is where a Base-device start goes, so Presentation control applies it there itself.
			return append(raised, routed(req))
		}
		return append(raised, boundary.RemoteRouted{Request: req, Targets: s.targets(node, req.Address.Interface, p)})
	}
	copies := s.copiesOf(node.Path)
	raw, known := s.placementOf(node)
	p := parsePlacement(raw)
	if len(copies) == 0 && (!known || p.base) {
		return []boundary.Request{routed(req)}
	}
	raised = append(raised, s.applyPlacement(v, node, p)...)
	var targets []boundary.RemoteTarget
	for _, pc := range s.copiesOf(node.Path) {
		targets = append(targets, boundary.RemoteTarget{Path: pc.Path, Interface: pc.interfaceFor(req.Address.Interface)})
	}
	if state := v.StateOfEvent(node.Path, presentationKey); state == document.StateOccurring || state == document.StatePaused {
		targets = append(targets, boundary.RemoteTarget{Path: node.Path, Interface: req.Address.Interface})
	}
	return append(raised, boundary.RemoteRouted{Request: req, Targets: targets})
}

// targets lists the copies a class start reaches; none, as A.3.20.4 p.161 ignores a start with no device.
func (s *State) targets(authored *document.Node, iface string, p placement) []boundary.RemoteTarget {
	var targets []boundary.RemoteTarget
	for _, d := range s.targetDevices(p, authored.Media.MIME()) {
		if pc, ok := s.copies[copyKey{Authored: authored.Path, Class: p.class, Device: d.device}]; ok {
			targets = append(targets, boundary.RemoteTarget{Path: pc.Path, Interface: pc.interfaceFor(iface)})
		}
	}
	return targets
}

// applyPlacement adds and drops copies so they match a Placement, and holds or unholds the Links that read the authored node.
func (s *State) applyPlacement(v view.Presentation, authored *document.Node, p placement) []boundary.Request {
	var raised []boundary.Request
	wanted := map[string]bool{}
	devices := s.targetDevices(p, authored.Media.MIME())
	for _, d := range devices {
		wanted[d.device] = true
	}
	for key, pc := range s.copies {
		if key.Authored != authored.Path || v.Node(pc.Path) == nil {
			continue
		}
		switch {
		case p.base || key.Class != p.class:
			// A copy of an earlier Placement keeps presenting and takes no new start, so it goes once sleeping.
			if v.StateOfEvent(pc.Path, presentationKey) == document.StateSleeping {
				raised = append(raised, s.drop(key, false)...)
			}
		case !wanted[key.Device]:
			// A device that leaves aborts its copy, which is then dropped (Table A.34).
			raised = append(raised, s.drop(key, true)...)
		}
	}
	if p.base {
		return append(raised, s.unholdReadingLinks(authored.Path)...)
	}
	raised = append(raised, s.holdReadingLinks(v, authored)...)
	for _, d := range devices {
		key := copyKey{Authored: authored.Path, Class: p.class, Device: d.device}
		if pc, ok := s.copies[key]; ok && v.Node(pc.Path) != nil {
			continue
		}
		raised = append(raised, s.makeCopy(v, authored, key, d.index)...)
	}
	return raised
}

// reconcile makes copies match the presented tree after a device list or an edit changed it.
func (s *State) reconcile(v view.Presentation) []boundary.Request {
	root := v.Root()
	if root == nil {
		return nil
	}
	nodes := map[string]*document.Node{}
	root.Walk(func(n *document.Node) { nodes[n.Path] = n })
	var raised []boundary.Request
	for key, pc := range s.copies {
		if v.Node(pc.Path) == nil {
			delete(s.copies, key)
			continue
		}
		if nodes[key.Authored] == nil {
			raised = append(raised, s.drop(key, true)...)
		}
	}
	var paths []string
	for path, n := range nodes {
		if n.Media != nil && !s.isCopy(path) {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	for _, path := range paths {
		node := nodes[path]
		raw, known := s.placementOf(node)
		if !known {
			continue
		}
		raised = append(raised, s.applyPlacement(v, node, parsePlacement(raw))...)
	}
	return raised
}

// copyTransitioned drops an obsolete copy once it is sleeping, whether it ended, was stopped or was aborted.
func (s *State) copyTransitioned(v view.Presentation, path string) []boundary.Request {
	key, ok := s.copyAt(path)
	if !ok || v.StateOfEvent(path, presentationKey) != document.StateSleeping {
		return nil
	}
	raw, known := s.placementOf(v.Node(key.Authored))
	p := parsePlacement(raw)
	if !known || p.base || p.class != key.Class {
		return s.drop(key, false)
	}
	return nil
}

// placementOf gives a media's current Placement; a switch media is known only after a start resolved it.
func (s *State) placementOf(n *document.Node) (string, bool) {
	if n == nil || n.Media == nil {
		return "", false
	}
	if n.Media.DescriptorSwitch != nil {
		raw, ok := s.placements[n.Path]
		return raw, ok
	}
	return n.Media.Placement(), true
}

func (s State) isCopy(path string) bool {
	if _, ok := s.dropping[path]; ok {
		return true
	}
	_, ok := s.copyAt(path)
	return ok
}

func (s *State) structureRevised(v view.Presentation, r boundary.StructureRevised) []boundary.Request {
	if s.ownRevision(r) {
		for _, n := range r.RemovedNodes {
			delete(s.dropping, n.Path)
		}
		return nil
	}
	return s.reconcile(v)
}

// Remote devices ignores its own copy mutations so adding or dropping a copy never triggers another reconcile.
func (s State) ownRevision(r boundary.StructureRevised) bool {
	if r.Rebound {
		return false
	}
	for _, n := range r.AddedNodes {
		if _, ok := s.copyAt(n.Path); !ok {
			return false
		}
	}
	for _, l := range r.AddedLinks {
		if !hasCopyLink(s.copies, l) {
			return false
		}
	}
	for _, n := range r.RemovedNodes {
		if _, ok := s.dropping[n.Path]; !ok {
			return false
		}
	}
	for _, l := range r.RemovedLinks {
		if !hasCopyLink(s.dropping, l) {
			return false
		}
	}
	return true
}

func hasCopyLink[K comparable](copies map[K]placedCopy, target boundary.OwnedLink) bool {
	if target.Owner == nil || target.Link == nil || target.Link.ID == "" {
		return false
	}
	want := boundary.RemoteLinkRef{OwnerPath: target.Owner.Path, ID: target.Link.ID}
	for _, pc := range copies {
		if slices.Contains(pc.Links, want) {
			return true
		}
	}
	return false
}

func (s State) copyAt(path string) (copyKey, bool) {
	for key, pc := range s.copies {
		if pc.Path == path {
			return key, true
		}
	}
	return copyKey{}, false
}

func (s State) copiesOf(authored string) []placedCopy {
	var copies []placedCopy
	for key, pc := range s.copies {
		if key.Authored == authored {
			copies = append(copies, pc)
		}
	}
	slices.SortFunc(copies, func(a, b placedCopy) int { return strings.Compare(a.Path, b.Path) })
	return copies
}

type device struct {
	device string
	index  int
}

// targetDevices lists the devices a Placement names in availability order, among the class's devices that present the
// node's type (A.3.20.4 pp.160–161).
func (s State) targetDevices(p placement, mime string) []device {
	if p.base || p.class == "" {
		return nil
	}
	var devices []string
	for _, d := range s.devices[p.class] {
		if d.Supports(mime) {
			devices = append(devices, d.ID)
		}
	}
	if p.all {
		out := make([]device, 0, len(devices))
		for i, d := range devices {
			out = append(out, device{d, i + 1})
		}
		return out
	}
	if p.index < 1 || p.index > len(devices) {
		return nil
	}
	return []device{{devices[p.index-1], p.index}}
}

type placement struct {
	base  bool
	class string
	all   bool
	index int
}

// parsePlacement reads "class" as every device of the class and "class(i)" as its i-th connected device.
func parsePlacement(raw string) placement {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return placement{base: true}
	}
	if open := strings.LastIndex(raw, "("); open > 0 && strings.HasSuffix(raw, ")") {
		if index, err := strconv.Atoi(raw[open+1 : len(raw)-1]); err == nil {
			return placement{class: raw[:open], index: index}
		}
	}
	return placement{class: raw, all: true}
}

func deviceLabel(class string, index int) string {
	return class + "(" + strconv.Itoa(index) + ")"
}

// makeCopy builds one ordinary copy, its areas, and the Links that read the authored node.
func (s *State) makeCopy(v view.Presentation, authored *document.Node, key copyKey, index int) []boundary.Request {
	readings := readingLinks(v.Root(), authored)
	suffix := s.freeSuffix(v.Root(), authored, readings)
	node, areas := copyMedia(authored, suffix, deviceLabel(key.Class, index), key.Device)
	pc := placedCopy{Path: node.Path, ID: node.ID, AreaIDs: areas}
	var links []boundary.RemoteCopyLink
	for _, r := range readings {
		link := copyLink(r.link, authored, node, areas, suffix)
		links = append(links, boundary.RemoteCopyLink{Owner: r.owner, Link: link})
		pc.Links = append(pc.Links, boundary.RemoteLinkRef{OwnerPath: r.owner.Path, ID: link.ID})
	}
	s.copies[key] = pc
	return []boundary.Request{boundary.RemoteCopyAdd{AuthoredPath: authored.Path, Node: node, Links: links}}
}

// freeSuffix picks the next RDnn suffix no id in the document already has, as A.3.20.4 p.161 keeps ids unique.
func (s *State) freeSuffix(root, authored *document.Node, readings []reading) string {
	taken := map[string]bool{}
	root.Walk(func(n *document.Node) {
		taken[n.ID] = true
		for _, l := range n.Links {
			taken[l.ID] = true
		}
		for _, port := range n.Ports {
			taken[port.ID] = true
		}
		if n.Media != nil {
			for _, area := range n.Media.Areas {
				taken[area.ID] = true
			}
		}
	})
	for n := s.nextSuffix[authored.Path]; ; n++ {
		suffix := copySuffix(n)
		ids := []string{authored.ID + suffix}
		for _, area := range authored.Media.Areas {
			ids = append(ids, area.ID+suffix)
		}
		for _, r := range readings {
			ids = append(ids, copyLinkID(r.link, authored, suffix))
		}
		if !slices.ContainsFunc(ids, func(id string) bool { return taken[id] }) {
			s.nextSuffix[authored.Path] = n + 1
			return suffix
		}
	}
}

func copySuffix(n int) string {
	digits := strconv.Itoa(n)
	if len(digits) < 2 {
		digits = "0" + digits
	}
	return "RD" + digits
}

// drop removes a copy from the module and asks Presentation control to drop it, aborting it first when asked.
func (s *State) drop(key copyKey, abort bool) []boundary.Request {
	pc, ok := s.copies[key]
	if !ok {
		return nil
	}
	delete(s.copies, key)
	s.dropping[pc.Path] = pc
	return []boundary.Request{boundary.RemoteCopyRemove{AuthoredPath: key.Authored, Path: pc.Path, Links: pc.Links, Abort: abort}}
}

// copyMedia makes the copy's media and areas with fresh ids, and a plain descriptor so its Placement never changes.
func copyMedia(authored *document.Node, suffix string, device string, remoteDevice string) (*document.Node, map[string]string) {
	id := authored.ID + suffix
	media := *authored.Media
	media.ID = id
	media.Device = device
	media.RemoteDevice = remoteDevice
	media.DescriptorSwitch = nil
	areas := make([]document.Area, len(authored.Media.Areas))
	ids := make(map[string]string, len(areas))
	for i, area := range authored.Media.Areas {
		ids[area.ID] = area.ID + suffix
		area.ID += suffix
		areas[i] = area
	}
	media.Areas = areas
	media.Properties = slices.Clone(authored.Media.Properties)
	setDeviceProperty(&media, device)
	node := *authored
	node.ID, node.Path = id, authored.Parent.ChildPath(id)
	node.Parent, node.Children, node.Links, node.Ports = nil, nil, nil, nil
	node.Group, node.BindRules, node.DefaultComponent, node.SwitchPorts = nil, nil, nil, nil
	node.Media = &media
	return &node, ids
}

func setDeviceProperty(media *document.Media, value string) {
	for i := range media.Properties {
		if media.Properties[i].Name == "device" {
			media.Properties[i].Value = value
			return
		}
	}
	media.Properties = append(media.Properties, document.Property{Name: "device", Value: value})
}

// interfaceFor names the copy's area for an authored area, or keeps a property's name.
func (pc placedCopy) interfaceFor(iface string) string {
	if id, ok := pc.AreaIDs[iface]; ok {
		return id
	}
	return iface
}

type reading struct {
	owner *document.Node
	link  *document.Link
}

// readingLinks lists the Links where authored is a condition, or whose assessment or $ value reads it.
func readingLinks(root *document.Node, authored *document.Node) []reading {
	var links []reading
	root.Walk(func(n *document.Node) {
		for _, l := range n.Links {
			if linkReads(l, authored) {
				links = append(links, reading{n, l})
			}
		}
	})
	return links
}

func linkReads(link *document.Link, authored *document.Node) bool {
	if link.Connector == nil {
		return false
	}
	roles := readRoles(link.Connector)
	for _, b := range link.Binds {
		if (b.Component == authored.ID || b.Component == authored.Path) && roles[b.Role] {
			return true
		}
	}
	return false
}

// readRoles collects the roles a Link reads a node through: conditions, assessments and $ values.
func readRoles(cc *document.CausalConnector) map[string]bool {
	roles := map[string]bool{}
	if cc.SimpleCondition.Role != "" {
		roles[cc.SimpleCondition.Role] = true
	}
	compoundReadRoles(&cc.CompoundCondition, roles)
	if cc.SimpleAction.Role != "" {
		actionReadRoles(&cc.SimpleAction, roles)
	}
	compoundActionReadRoles(&cc.CompoundAction, roles)
	return roles
}

func compoundReadRoles(cc *document.CompoundCondition, roles map[string]bool) {
	for i := range cc.SimpleConditions {
		if role := cc.SimpleConditions[i].Role; role != "" {
			roles[role] = true
		}
	}
	for i := range cc.AssessmentStatements {
		assessmentReadRoles(&cc.AssessmentStatements[i], roles)
	}
	for i := range cc.CompoundConditions {
		compoundReadRoles(&cc.CompoundConditions[i], roles)
	}
}

func assessmentReadRoles(as *document.AssessmentStatement, roles map[string]bool) {
	for i := range as.AttributeAssessments {
		if role := as.AttributeAssessments[i].Role; role != "" {
			roles[role] = true
		}
	}
}

func actionReadRoles(sa *document.SimpleAction, roles map[string]bool) {
	if role, ok := document.AnyNameRole(sa.Value); ok {
		roles[role] = true
	}
	if role, ok := document.AnyNameRole(sa.By); ok {
		roles[role] = true
	}
}

func compoundActionReadRoles(ca *document.CompoundAction, roles map[string]bool) {
	for i := range ca.SimpleActions {
		actionReadRoles(&ca.SimpleActions[i], roles)
	}
	for i := range ca.CompoundActions {
		compoundActionReadRoles(&ca.CompoundActions[i], roles)
	}
}

// copyLink makes the Link's copy with the copy in the authored node's place.
func copyLink(link *document.Link, authored, copied *document.Node, areas map[string]string, suffix string) *document.Link {
	l := *link
	l.ID = copyLinkID(link, authored, suffix)
	l.Binds = slices.Clone(link.Binds)
	for i := range l.Binds {
		b := &l.Binds[i]
		if b.Component != authored.ID && b.Component != authored.Path {
			continue
		}
		b.Component = copied.ID
		if id, ok := areas[b.Interface]; ok {
			b.Interface = id
		}
		b.BindParams = slices.Clone(b.BindParams)
	}
	l.LinkParams = slices.Clone(link.LinkParams)
	return &l
}

func copyLinkID(link *document.Link, authored *document.Node, suffix string) string {
	if link.ID != "" {
		return link.ID + suffix
	}
	return authored.ID + "LINK" + suffix
}

// holdReadingLinks holds the authored Links that read node while its Placement is a class.
func (s *State) holdReadingLinks(v view.Presentation, node *document.Node) []boundary.Request {
	var raised []boundary.Request
	held := s.held[node.Path]
	for _, r := range readingLinks(v.Root(), node) {
		link := boundary.ReadingLink{OwnerPath: r.owner.Path, ID: r.link.ID, Index: slices.Index(r.owner.Links, r.link)}
		if slices.Contains(held, link) {
			continue
		}
		held = append(held, link)
		raised = append(raised, boundary.ReadingLinkHeld{Link: link})
	}
	s.held[node.Path] = held
	return raised
}

// unholdReadingLinks lets the authored Links fire again when the Placement is the Base device.
func (s *State) unholdReadingLinks(path string) []boundary.Request {
	var raised []boundary.Request
	for _, link := range s.held[path] {
		raised = append(raised, boundary.ReadingLinkUnheld{Link: link})
	}
	delete(s.held, path)
	return raised
}

func routed(r boundary.ActionRequest) boundary.ActionRequest { r.Routed = true; return r }
