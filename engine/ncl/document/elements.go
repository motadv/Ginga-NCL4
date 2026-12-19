package document

import (
	"path"
	"strings"
)

type Document struct {
	ID             string
	Body           *Node
	Rules          map[string]*Rule
	CompositeRules map[string]*CompositeRule
	Fonts          []Font
	// Settings is the node scripts read the application group from, when the document declares one (A.3.5 p.114).
	Settings *Node

	// Regions and Descriptors hold every one the document declares, used or not, so the bound rules check them all.
	Regions     []*Region
	Descriptors []*Descriptor
}

type Media struct {
	ID       string
	Src      string
	Refer    string
	Instance string
	Type     string
	// EffectType names the sensory effect type of an <effect> leaf, such as WindType (A.3.19 p.150).
	EffectType string

	Areas      []Area
	Properties []Property

	Descriptor      *Descriptor
	Region          *Region
	RegionAncestors []*Region
	Device          string
	// RemoteDevice is the RDM's identifier of the device a remote copy presents on (A.3.20.4 p.160).
	RemoteDevice string

	DescriptorSwitch *DescriptorSwitch

	Referent *Media
	Place    Place
}

func (m *Media) MIME() string { return MIME(m.Type, m.Src) }

func (m *Media) Imperative() bool { return IsNCLuaMediaType(m.MIME()) }

// ScriptPath leaves out a remote src or one leaving the bundle, as it names no file of the App bundle.
func (m *Media) ScriptPath() (string, bool) {
	if !m.Imperative() || strings.Contains(m.Src, "://") {
		return "", false
	}
	name := path.Clean(strings.TrimPrefix(m.Src, "/"))
	return name, name != "." && name != ".." && !strings.HasPrefix(name, "../")
}

func (m *Media) Discrete() bool {
	t := m.MIME()
	return strings.HasPrefix(t, "image/") || strings.HasPrefix(t, "text/")
}

const persistentMediaPlayer = "1"

// Persistent reports the media belongs to the Persistent Media Player (A.3.4 p.110).
func (m *Media) Persistent() bool {
	if m.Descriptor != nil && m.Descriptor.Player == persistentMediaPlayer {
		return true
	}
	for _, p := range m.Properties {
		if p.Name == "player" && p.Value == persistentMediaPlayer {
			return true
		}
	}
	return false
}

func (m *Media) Placement() string {
	for _, p := range m.Properties {
		if p.Name == "device" {
			return p.Value
		}
	}
	return m.Device
}

func (m *Media) Choice() DescriptorChoice {
	return DescriptorChoice{Descriptor: m.Descriptor, Region: m.Region, RegionAncestors: m.RegionAncestors, Device: m.Device}
}

const (
	InstanceInstSame = "instSame"
	InstanceGradSame = "gradSame"
)

type Area struct {
	ID            string
	Coords        string
	Begin         string
	End           string
	BeginText     string
	BeginPosition string
	EndText       string
	EndPosition   string
	First         string
	Last          string
	Label         string
	Clip          string
}

func (a *Area) InterfaceID() string { return a.ID }

func (a *Area) Anchor() Anchor { return Anchor(a.ID) }

func (a *Area) CodeLabel() string {
	if a.Label != "" {
		return a.Label
	}
	return a.ID
}

func (a Area) Temporal() bool {
	return a.Begin != "" || a.End != ""
}

type Property struct {
	Name  string
	Value string
	Place Place
}

func (p *Property) InterfaceID() string { return p.Name }

func (p *Property) Anchor() Anchor { return Anchor(p.Name) }

type Descriptor struct {
	ID string

	Player      string
	ExplicitDur string
	Region      string
	Freeze      string

	MoveLeft  string
	MoveRight string
	MoveUp    string
	MoveDown  string

	FocusIndex              string
	FocusBorderColor        string
	FocusBorderWidth        string
	FocusBorderTransparency string
	FocusSrc                string
	FocusSelSrc             string
	SelBorderColor          string

	TransIn  string
	TransOut string

	DescriptorParams []DescriptorParam
	// NamedBy holds every element naming the descriptor across the Document graph, at most one per kind of element.
	NamedBy []Namer
	Place   Place
}

// Namer is an element naming a descriptor, directly or through a bind, so its params follow that element's Property rule.
type Namer struct {
	Element     string
	ID          string
	Document    string
	ThroughBind bool
}

type DescriptorParam struct {
	Name  string
	Value string
	Place Place
}

type DescriptorSwitch struct {
	ID        string
	BindRules []DescriptorBind
	Default   *DescriptorChoice
}

type DescriptorBind struct {
	RuleID string
	Choice DescriptorChoice
}

type DescriptorChoice struct {
	Descriptor      *Descriptor
	Region          *Region
	RegionAncestors []*Region
	Device          string
}

type Region struct {
	ID string

	Title     string
	Left      *string
	Right     *string
	Top       *string
	Bottom    *string
	Height    *string
	Width     *string
	ZIndex    *string
	Azimuthal string
	Polar     string
	Direction string
	Location  *string
	Place     Place
}

func (r *Region) Geometry() map[string]string {
	g := map[string]string{}
	for name, v := range map[string]*string{
		"left": r.Left, "right": r.Right, "top": r.Top, "bottom": r.Bottom,
		"width": r.Width, "height": r.Height,
	} {
		if v != nil {
			g[name] = *v
		}
	}
	return g
}

type Link struct {
	ID         string
	Connector  *CausalConnector
	LinkParams []LinkParam
	Binds      []Bind
	Place      Place
}

type LinkParam struct {
	Name  string
	Value string
	Place Place
}

type Bind struct {
	Void       bool
	Role       string
	Component  string
	Interface  string
	Descriptor string
	BindParams []BindParam
	Place      Place
}

type BindParam struct {
	Name  string
	Value string
	Place Place
}

type CausalConnector struct {
	ID string

	ConnectorParams []ConnectorParam

	SimpleCondition   SimpleCondition
	CompoundCondition CompoundCondition

	SimpleAction   SimpleAction
	CompoundAction CompoundAction
}

type ConnectorParam struct {
	Name string
	Type string
}

type SimpleCondition struct {
	Role       string
	Delay      string
	EventType  string
	Key        string
	User       string
	Transition string
	Min        string
	Max        string
	Qualifier  string
	Place      Place
}

type CompoundCondition struct {
	Operator string
	Delay    string

	SimpleConditions   []SimpleCondition
	CompoundConditions []CompoundCondition

	AssessmentStatements []AssessmentStatement
	CompoundStatements   []CompoundStatement
}

type SimpleAction struct {
	Role        string
	Delay       string
	EventType   string
	ActionType  string
	Value       string
	Min         string
	Max         string
	Qualifier   string
	Repeat      string
	RepeatDelay string
	Duration    string
	By          string
	Place       Place
}

type CompoundAction struct {
	Operator string
	Delay    string

	SimpleActions   []SimpleAction
	CompoundActions []CompoundAction
}

type AssessmentStatement struct {
	Comparator string

	AttributeAssessments []AttributeAssessment
	ValueAssessment      []ValueAssessment
}

type AttributeAssessment struct {
	Role          string
	EventType     string
	Key           string
	AttributeType string
	Offset        string
}

type ValueAssessment struct {
	Value string
}

type CompoundStatement struct {
	Operator  string
	IsNegated string

	AssessmentStatements []AssessmentStatement
	CompoundStatements   []CompoundStatement
}

type Rule struct {
	ID         string
	Var        string
	Comparator string
	Value      string
}

type CompositeRule struct {
	ID       string
	Operator string

	Rules          []Rule
	CompositeRules []CompositeRule
}

type Font struct {
	FontFamily string
	Src        string
	FontStyle  string
	FontWeight string
}

type Transition struct {
	ID            string
	Type          string
	Subtype       string
	Dur           string
	StartProgress string
	EndProgress   string
	Direction     string
	FadeColor     string
	HorzRepeat    string
	VertRepeat    string
	BorderWidth   string
	BorderColor   string
}

// Place is where an element and its attributes are written, so a bound rule points at the fault.
type Place struct {
	At    string
	Attrs map[string]string
}

// Of falls back to the element, as an attribute left unwritten has no place of its own.
func (p Place) Of(attribute string) string {
	if at, ok := p.Attrs[attribute]; ok && at != "" {
		return at
	}
	return p.At
}
