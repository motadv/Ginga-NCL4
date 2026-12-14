package document

import (
	"cmp"
	"slices"
)

type NodeType int

const (
	NodeMedia NodeType = iota
	NodeEffect
	NodeContext
	NodeBody
	NodeSwitch
)

func (t NodeType) String() string {
	switch t {
	case NodeMedia:
		return "media"
	case NodeEffect:
		return "effect"
	case NodeContext:
		return "context"
	case NodeBody:
		return "body"
	case NodeSwitch:
		return "switch"
	default:
		return "unknown"
	}
}

type Node struct {
	ID       string
	Path     string
	Type     NodeType
	Parent   *Node
	Children []*Node
	Ports    []Port
	Links    []*Link
	Media    *Media
	Group    *ReuseGroup

	Properties []Property

	BindRules        []BindRule
	DefaultComponent *Node
	SwitchPorts      []SwitchPort
}

type Interface interface {
	InterfaceID() string
}

// UnresolvedInterface keeps the authored name when its reference reaches Void (ADR Void).
type UnresolvedInterface string

func (i UnresolvedInterface) InterfaceID() string { return string(i) }

type Port struct {
	Source    string
	ID        string
	Target    *Node
	Interface Interface
}

func (p *Port) InterfaceID() string { return p.ID }

type SwitchPort struct {
	Source   string
	ID       string
	Mappings []Mapping
}

func (sp *SwitchPort) InterfaceID() string { return sp.ID }

type Mapping struct {
	// Index retains the authored position because ignored duplicates leave no bound slot.
	Index     int
	Member    *Node
	Interface Interface
}

type BindRule struct {
	RuleID      string
	Constituent *Node
}

func NewBody(id string) *Node {
	return &Node{ID: id, Path: id, Type: NodeBody}
}

func (n *Node) DeclaredProperties() []Property {
	if n == nil {
		return nil
	}
	if n.Media != nil {
		return n.Media.Properties
	}
	return n.Properties
}

func (n *Node) AreaAt(anchor Anchor) *Area {
	if n == nil || n.Media == nil || anchor == LambdaAnchor {
		return nil
	}
	areas := n.Media.Areas
	for i := range areas {
		if areas[i].Anchor() == anchor {
			return &areas[i]
		}
	}
	return nil
}

func (n *Node) HasArea(id Anchor) bool {
	return n.Media != nil && slices.ContainsFunc(n.Media.Areas, func(a Area) bool { return a.Anchor() == id })
}

func (n *Node) IsSettings() bool {
	return n != nil && n.Media != nil && IsSettingsMediaType(n.Media.Type)
}

// SettingsNode is the first settings media in document order, the document's settings node (A.3.5 p.114).
func (n *Node) SettingsNode() *Node {
	var settings *Node
	n.Walk(func(c *Node) {
		if settings == nil && c.IsSettings() {
			settings = c
		}
	})
	return settings
}

func (n *Node) ChildPath(id string) string {
	if n.Type == NodeBody {
		return id
	}
	return n.Path + "/" + id
}

// Walk visits a node before its children, so an index built from it keeps the document's order.
func (n *Node) Walk(visit func(*Node)) {
	if n == nil {
		return
	}
	visit(n)
	for _, child := range n.Children {
		child.Walk(visit)
	}
}

func (n *Node) Component(id string) *Node {
	if id == "" {
		return nil
	}
	if n.ID == id {
		return n
	}
	for _, c := range n.Children {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// PresentsContent reports the node presents its own content, whether a media or a sensory effect.
func (n *Node) PresentsContent() bool { return n.Media != nil }

// Drawn reports the Player draws the node: an effect, the Persistent Media Player's media and the settings node are not drawn.
func (n *Node) Drawn() bool {
	return n != nil && n.Type != NodeEffect && (n.Media == nil || (!n.Media.Persistent() && !IsSettingsMediaType(n.Media.Type)))
}

func (n *Node) IsComposite() bool { return !n.PresentsContent() }

type ReuseGroup struct {
	Referent *Node
	Members  []*Node

	Inherited []Property
}

func (g *ReuseGroup) StartsWithInstance(member *Node) bool {
	return member == g.Referent || member.Media.Instance == InstanceInstSame
}

func (g *ReuseGroup) Object() *Node {
	return cmp.Or(g.Referent, g.Members[0])
}
