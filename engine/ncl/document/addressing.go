package document

import (
	"fmt"
	"maps"
	"slices"
)

type AddressedAnchor struct {
	node   *Node
	anchor Anchor
}

// AddressedAnchorOf rebuilds an address from the node and anchor an earlier one named.
func AddressedAnchorOf(node *Node, anchor Anchor) AddressedAnchor {
	return AddressedAnchor{node: node, anchor: anchor}
}

func (a AddressedAnchor) Node() *Node    { return a.node }
func (a AddressedAnchor) Anchor() Anchor { return a.anchor }

func (a AddressedAnchor) Area() *Area { return a.node.AreaAt(a.anchor) }

type SwitchMembers interface {
	Member(sw *Node) *Node
	Select(sw *Node) *Node
}

type PathFailure struct {
	Path, Interface, Source, Message string
}

func (f *PathFailure) Error() string { return f.Message }

// Addressing reads the switches' current members, so a consumer holding it can never freeze a Switch resolution (A.3.10).
type Addressing interface {
	ReadingPath(node *Node, name string) (AddressedAnchor, *PathFailure)
	Reading(node *Node, name string) (AddressedAnchor, bool)
	Edited(node *Node, propertyID string) (AddressedAnchor, error)
	Own(object *Node, eventType, name string) (AddressedAnchor, bool)
	Candidates(node *Node, name string) []AddressedAnchor
	IsProperty(a AddressedAnchor) bool
}

// ActingAddressing is held only by Presentation control, whose starts freeze each Switch resolution on the path.
type ActingAddressing interface {
	Addressing
	Acting(node *Node, name string) (AddressedAnchor, *PathFailure)
}

type addressing struct {
	switches SwitchMembers
	starting func(*Node) []Property
}

// NewAddressing reads the switches' current members, so a consumer holding it can never freeze a Switch resolution (A.3.10).
// A List property also declares its members (A.3.6), and splitting one takes the property rules a leaf cannot import.
func NewAddressing(switches SwitchMembers, starting func(*Node) []Property) Addressing {
	return addressing{switches: switches, starting: starting}
}

// NewActingAddressing is for Presentation control alone, whose starts freeze each Switch resolution on the path.
func NewActingAddressing(switches SwitchMembers, starting func(*Node) []Property) ActingAddressing {
	return addressing{switches: switches, starting: starting}
}

func (ad addressing) IsProperty(a AddressedAnchor) bool {
	return a.node != nil && a.anchor != LambdaAnchor && ad.declares(a.node, a.anchor)
}

func (ad addressing) declares(n *Node, name Anchor) bool {
	has := func(p Property) bool { return p.Anchor() == name }
	return slices.ContainsFunc(n.DeclaredProperties(), has) || slices.ContainsFunc(ad.starting(n), has)
}

func (ad addressing) Reading(node *Node, name string) (AddressedAnchor, bool) {
	a, err := ad.ReadingPath(node, name)
	return a, err == nil
}

func (ad addressing) Acting(node *Node, name string) (AddressedAnchor, *PathFailure) {
	return follow(node, name, ad.switches.Select)
}

func (ad addressing) ReadingPath(node *Node, name string) (AddressedAnchor, *PathFailure) {
	return follow(node, name, ad.switches.Member)
}

func (ad addressing) Edited(node *Node, propertyID string) (AddressedAnchor, error) {
	a, err := follow(node, propertyID, ad.switches.Member)
	if err != nil {
		return AddressedAnchor{}, err
	}
	n, name := a.node, a.anchor
	switch {
	case name == LambdaAnchor:
		return AddressedAnchor{}, fmt.Errorf("%s.%s reaches node %q itself, not a <property>", node.Path, propertyID, n.Path)
	case ad.declares(n, name):
		return a, nil
	case n.HasArea(name):
		return AddressedAnchor{}, fmt.Errorf("%s.%s reaches <area> %q of %q, not a <property>", node.Path, propertyID, name, n.Path)
	}
	return AddressedAnchor{}, fmt.Errorf("node %q has no <property> %q (Table A.38 p.175)", n.Path, name)
}

func (ad addressing) Own(object *Node, eventType, name string) (AddressedAnchor, bool) {
	if eventType == EventTypeAttribution {
		a := AddressedAnchor{node: object, anchor: Anchor(name)}
		return a, ad.IsProperty(a)
	}
	if name == "" {
		return AddressedAnchor{node: object, anchor: LambdaAnchor}, true
	}
	if object.Media != nil {
		for i := range object.Media.Areas {
			if area := &object.Media.Areas[i]; area.CodeLabel() == name {
				return AddressedAnchor{node: object, anchor: area.Anchor()}, true
			}
		}
	}
	return AddressedAnchor{}, false
}

func (ad addressing) Candidates(node *Node, name string) []AddressedAnchor {
	if node == nil {
		return nil
	}
	if p := portNamed(node, name); p != nil {
		if _, unresolved := p.Interface.(UnresolvedInterface); p.Target == nil || unresolved {
			return nil
		}
		return ad.Candidates(p.Target, interfaceIDOf(p.Interface))
	}
	if sp := switchPortNamed(node, name); sp != nil {
		var all []AddressedAnchor
		for _, m := range sp.Mappings {
			if _, unresolved := m.Interface.(UnresolvedInterface); unresolved {
				continue
			}
			all = append(all, ad.Candidates(m.Member, interfaceIDOf(m.Interface))...)
		}
		return all
	}

	return []AddressedAnchor{{node: node, anchor: Anchor(name)}}
}

func NodeNamed(nodes map[string]*Node, nodeID string) (*Node, error) {
	if n := nodes[nodeID]; n != nil && nodeID != "" {
		return n, nil
	}
	var named []*Node
	for _, path := range slices.Sorted(maps.Keys(nodes)) {
		if n := nodes[path]; n.ID == nodeID {
			named = append(named, n)
		}
	}
	switch len(named) {
	case 0:
		return nil, fmt.Errorf("no node %q in the document", nodeID)
	case 1:
		return named[0], nil
	}
	return nil, fmt.Errorf("id %q names %d nodes: name one by its composition path", nodeID, len(named))
}

func follow(node *Node, name string, member func(sw *Node) *Node) (AddressedAnchor, *PathFailure) {
	for {
		if node == nil {
			return AddressedAnchor{}, &PathFailure{Interface: name, Message: "reference reaches Void"}
		}
		if p := portNamed(node, name); p != nil {
			if _, unresolved := p.Interface.(UnresolvedInterface); p.Target == nil || unresolved {
				return AddressedAnchor{}, &PathFailure{node.Path, name, p.Source, fmt.Sprintf("port %s.%s has no component", node.Path, name)}
			}
			node, name = p.Target, interfaceIDOf(p.Interface)
			continue
		}
		if sp := switchPortNamed(node, name); sp != nil {
			current := member(node)
			if current == nil {
				return AddressedAnchor{}, &PathFailure{node.Path, name, sp.Source, fmt.Sprintf("switch %q has no member for switchPort %q (A.3.10)", node.Path, name)}
			}
			m := mappingFor(sp, current)
			if m == nil {
				return AddressedAnchor{}, &PathFailure{node.Path, name, sp.Source, fmt.Sprintf("switchPort %s.%s has no mapping for member %q (A.3.10)", node.Path, name, current.Path)}
			}
			node, name = m.Member, interfaceIDOf(m.Interface)
			continue
		}
		return AddressedAnchor{node: node, anchor: Anchor(name)}, nil
	}
}

func portNamed(node *Node, id string) *Port {
	if node == nil || id == "" {
		return nil
	}
	for i := range node.Ports {
		if node.Ports[i].ID == id {
			return &node.Ports[i]
		}
	}
	return nil
}

func switchPortNamed(node *Node, id string) *SwitchPort {
	if node == nil || id == "" {
		return nil
	}
	for i := range node.SwitchPorts {
		if node.SwitchPorts[i].ID == id {
			return &node.SwitchPorts[i]
		}
	}
	return nil
}

func mappingFor(sp *SwitchPort, member *Node) *Mapping {
	if member == nil {
		return nil
	}
	for i := range sp.Mappings {
		if _, unresolved := sp.Mappings[i].Interface.(UnresolvedInterface); sp.Mappings[i].Member == member && !unresolved {
			return &sp.Mappings[i]
		}
	}
	return nil
}

func interfaceIDOf(iface Interface) string {
	if iface == nil {
		return ""
	}
	return iface.InterfaceID()
}
