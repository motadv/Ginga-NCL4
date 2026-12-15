package diagnostic

import "strings"

type Severity int

const (
	Debug Severity = iota
	Warn
	Error
)

func (s Severity) String() string {
	switch s {
	case Debug:
		return "debug"
	case Warn:
		return "warn"
	default:
		return "error"
	}
}

type Diagnostic struct {
	Code     Code
	Severity Severity
	Norm     string
	Subject  string
	Source   string
	Message  string
	// Rule is empty where no grammar row or rule raised it, such as an import that fails, so its Code explains it.
	Rule Rule
}

type Rule string

// Entry lowercases, as GitHub does a heading's anchor.
func (r Rule) Entry() string { return strings.ToLower(string(r)) }

func (d Diagnostic) Entry() string {
	if d.Rule == "" {
		return d.Code.Entry()
	}
	return d.Rule.Entry()
}

func (d Diagnostic) String() string {
	parts := make([]string, 0, 5)
	if d.Source != "" {
		parts = append(parts, d.Source)
	}
	parts = append(parts, d.Severity.String(), d.Code.String())
	if d.Subject != "" {
		parts = append(parts, d.Subject)
	}
	parts = append(parts, d.Message+" ("+d.Norm+") [see docs/ncl-rules.md#"+d.Entry()+"]")
	return strings.Join(parts, ": ")
}

type Code int

type Row struct {
	Name     string
	Severity Severity
	Norm     string
	Means    string
}

func (code Code) String() string { return Table[code].Name }

func (code Code) Entry() string { return "code-" + Table[code].Name }

func (code Code) New(subject, message string) Diagnostic {
	row := Table[code]
	return Diagnostic{Code: code, Severity: row.Severity, Norm: row.Norm, Subject: subject, Message: message}
}

const (
	XMLMalformed Code = iota
	UnexpectedElement
	InvalidID
	DuplicateID
	MissingAttribute
	MissingChild
	ValueBreaksRule
	UndefinedReference
	BindCount
	BindComponent
	BindRole
	ParamNotInConnector
	NotASwitchMember
	UndeclaredInterface
	InterfaceIDClash
	ReuseRefer
	ImportFailed
	OutsideBundle

	ModuleNotInProfile
	UnknownNamespace
	ImportProfileDiffers
	UndefinedAttribute
	TimeUnreadable
	LinkCycle
	ParamUnsupplied
	RepeatedMapping
	ReuseIgnores
	CodeArea
	LuaSyntax
	BodyIDClash
	NamedFocus
	RoleNeedsEvent
	RoleUnsupported

	PathEndsNowhere
	ValueUnreadable
	TransitionIgnored
	RecognitionUnaddressed

	SeekIgnored
	PreparationNotMedia
	PreparationBackstop
	DisplayReportIgnored
	DisplayBackstop
	DisplayClockSkew
	DisplayPositionGap
	ValueIgnored
	InstantAttribution
	StepUnit
	PresentationReportIgnored

	BindInterface
	PortComponent
	PortInterface
	MappingComponent
	MappingInterface
	BindRuleConstituent
	DefaultComponent
	VoidRefer

	codeCount
)

var Table = [codeCount]Row{
	XMLMalformed:        {"xml-malformed", Error, "A.3.1 p.96", "The document is not well-formed XML, so nothing in it can be read."},
	UnexpectedElement:   {"unexpected-element", Error, "A.3.2 p.98", "An element appears where its parent's content does not allow it."},
	InvalidID:           {"invalid-id", Error, "A.3.2 p.98", "A required id is missing, or an id is not an NCName."},
	DuplicateID:         {"duplicate-id", Error, "A.3.12 p.138", "Two elements of one document declare the same id."},
	MissingAttribute:    {"missing-attribute", Error, "A.3.2 p.98", "A mandatory attribute is not written."},
	MissingChild:        {"missing-child", Error, "A.3.2 p.98", "An element has none of the children it needs, such as a link with no bind."},
	ValueBreaksRule:     {"value-breaks-rule", Error, "A.3.2.2 p.107", "An attribute or property value is not one its rule allows."},
	UndefinedReference:  {"undefined-reference", Error, "A.3.12 p.138", "A reference names no element, alias or imported element that is declared."},
	BindCount:           {"bind-count", Error, "A.3.9 p.131", "A link binds a role fewer times than its min or more than its max."},
	BindComponent:       {"bind-component", Warn, "A.3.8 p.124", "A bind names a component that is not a child of the link's composition."},
	BindRole:            {"bind-role", Error, "A.3.8 p.124", "A bind names a role its connector does not define."},
	ParamNotInConnector: {"param-not-in-connector", Error, "A.3.8 p.124", "A linkParam or bindParam names a parameter its connector does not define."},
	NotASwitchMember:    {"not-a-switch-member", Error, "A.3.10 p.135", "A bindRule, defaultComponent or mapping names what is not a member of its switch."},
	UndeclaredInterface: {"undeclared-interface", Error, "A.3.6 p.120", "A mapping names an interface its component does not declare."},
	InterfaceIDClash:    {"interface-id-clash", Error, "A.3.6 p.118", "A property's name already identifies another interface of the same node."},
	ReuseRefer:          {"reuse-refer", Error, "A.3.12 p.139", "A refer names what cannot be reused from there."},
	ImportFailed:        {"import-failed", Error, "A.3.12 p.138", "An imported document cannot be read or is not valid."},
	OutsideBundle:       {"outside-bundle", Error, "A.3.5 p.111", "A src or documentURI leads outside the App bundle."},

	ModuleNotInProfile:        {"module-not-in-profile", Error, "A.3.1 p.97", "An element belongs to a module the document's profile does not include."},
	UnknownNamespace:          {"unknown-namespace", Warn, "A.3.3 p.107", "The xmlns names no NCL 4.0 profile, so the document is read as MainDTV."},
	ImportProfileDiffers:      {"import-profile-differs", Warn, "A.3.12 p.138", "An imported document is validated against another profile than its importer's."},
	UndefinedAttribute:        {"undefined-attribute", Warn, "A.3.1 p.97", "An attribute the element does not define is ignored."},
	TimeUnreadable:            {"time-unreadable", Warn, "A.3.2.2 p.107", "A time value cannot be read, so the attribute acts as absent."},
	LinkCycle:                 {"link-cycle", Warn, "A.3.8 p.124", "Links may cause each other forever within one instant."},
	ParamUnsupplied:           {"param-unsupplied", Warn, "A.3.8 p.124", "A connector parameter gets no value from a bindParam or linkParam, so it acts as not written."},
	RepeatedMapping:           {"repeated-mapping", Warn, "A.3.6 p.120", "A switchPort maps one component more than once; only the first mapping is used."},
	ReuseIgnores:              {"reuse-ignores", Warn, "A.3.12 p.139", "A referrer declares what its reuse ignores."},
	CodeArea:                  {"code-area", Warn, "A.4.5 p.187", "An NCLua area is timed or has no label to name its part of the code."},
	LuaSyntax:                 {"lua-syntax", Warn, "A.4.5 p.188", "An NCLua script does not parse, so starting it does nothing."},
	BodyIDClash:               {"body-id-clash", Warn, "A.3.3 p.107; Wire contract", "The body's id, the first level of every node topic, is a name the document's own topics use."},
	NamedFocus:                {"named-focus", Warn, "Wire contract", "A child node or interface named focus has topics beside its parent's Focus flag."},
	RoleNeedsEvent:            {"role-needs-event", Error, "A.3.9 p.128, p.132", "A condition's or action's role is no reserved value and does not write the eventType and transition or actionType it needs."},
	RoleUnsupported:           {"role-unsupported", Warn, "A.3.18 p.149", "A condition role Table A.29 reserves is not supported yet, so its links never fire."},
	PathEndsNowhere:           {"path-ends-nowhere", Warn, "A.3.10 p.135", "An action reaches a port with no target or a switchPort whose switch chose no member or has no mapping for its chosen member."},
	ValueUnreadable:           {"value-unreadable", Warn, "A.3.10 p.135", "A $ value is read along a path that reaches no anchor, so the assignment is dropped."},
	TransitionIgnored:         {"transition-ignored", Debug, "Table A.22 p.127", "An action requests a transition that does not exist from the current event state."},
	RecognitionUnaddressed:    {"recognition-unaddressed", Debug, "A.3.18 p.149", "A Recognition triggers no Link, as no object a Link listens on for it is being presented."},
	SeekIgnored:               {"seek-ignored", Warn, "A.4.2.11 p.185", "A currentTime assignment is not a real position this media can seek to and is ignored."},
	PreparationNotMedia:       {"preparation-not-media", Warn, "A.3.9 p.132", "A preparation action names a composition, which loads no content, and is ignored."},
	PreparationBackstop:       {"preparation-backstop", Warn, "A.4.2.10 p.184; main-player-timing ADR", "The Player did not report a preparation complete before its backstop, so the Engine completes it on its own clock."},
	DisplayReportIgnored:      {"display-report-ignored", Debug, "A.3.9 p.127; main-player-timing ADR", "A display report names another occurrence or no matching pending start or held playhead."},
	DisplayBackstop:           {"display-backstop", Warn, "A.3.9 p.127; main-player-timing ADR", "A display timing report did not arrive before its backstop, so the Engine runs on its own clock."},
	DisplayClockSkew:          {"display-clock-skew", Warn, "main-player-timing ADR", "A display report's shownAt is ahead of its arrival or more than one second behind it, so timing uses arrival."},
	DisplayPositionGap:        {"display-position-gap", Warn, "main-player-timing ADR", "The displayed position differs by more than 100 ms from the authored discontinuity."},
	ValueIgnored:              {"value-ignored", Warn, "A.3.6 p.119; A.3.7 p.122", "A property value is not one its rule allows, so the assignment is ignored."},
	InstantAttribution:        {"instant-attribution", Warn, "A.3.14 p.141", "A set declares a duration on a property whose rule reads no number, length or colour, so the value is assigned at once."},
	StepUnit:                  {"step-unit", Warn, "A.3.14 p.141", "A set's by is written in a unit its value is not, so the change runs linearly."},
	PresentationReportIgnored: {"presentation-report-ignored", Debug, "A.3.9 p.127", "A Player's event report names an object or an event state the Engine has no use for, so it is dropped."},
	BindInterface:             {"bind-interface", Warn, "A.3.8 p.124; ADR Void", "A bind names an interface its component does not declare and reaches Void."},
	PortComponent:             {"port-component", Warn, "A.3.6 p.120; ADR Void", "A port names no component and reaches Void."},
	PortInterface:             {"port-interface", Warn, "A.3.6 p.120; ADR Void", "A port names no interface on its component and reaches Void."},
	MappingComponent:          {"mapping-component", Warn, "A.3.6 p.120; ADR Void", "A mapping names no member of its switch and reaches Void."},
	MappingInterface:          {"mapping-interface", Warn, "A.3.6 p.120; ADR Void", "A mapping names no interface on its member and reaches Void."},
	BindRuleConstituent:       {"bind-rule-constituent", Warn, "A.3.10 p.135; ADR Void", "A bindRule names no member of its switch and is skipped."},
	DefaultComponent:          {"default-component", Warn, "A.3.10 p.135; ADR Void", "A defaultComponent names no member of its switch, which has no default."},
	VoidRefer:                 {"void-refer", Warn, "A.3.12 p.139; ADR Void", "A refer names no node and its Referrer reaches Void."},
}
