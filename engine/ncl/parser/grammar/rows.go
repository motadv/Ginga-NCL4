package grammar

type Attr struct {
	Name      string
	ValueType ValueType
	Required  bool
	Source    string // where the norm's prose requires it, when its table does not underline it
}

type Child struct {
	Names    []string
	Min, Max int
	Source   string
}

const many = -1

type Row struct {
	Element string
	Module  string
	About   string
	Source  string
	Attrs   []Attr
	Content []Child
	// AnyContent leaves another vocabulary unchecked, such as metadata's RDF tree.
	AnyContent bool
	// Parameters marks a connector's elements, whose values may name a connectorParam as $name.
	Parameters   bool
	Wrong, Right string
}

func attr(name string, valueType ValueType) Attr { return Attr{Name: name, ValueType: valueType} }

func required(name string, valueType ValueType, source string) Attr {
	return Attr{Name: name, ValueType: valueType, Required: true, Source: source}
}

func texts(names ...string) []Attr {
	attrs := make([]Attr, len(names))
	for i, n := range names {
		attrs[i] = attr(n, Text)
	}
	return attrs
}

func one(names ...string) Child      { return Child{Names: names, Min: 1, Max: 1} }
func optional(names ...string) Child { return Child{Names: names, Min: 0, Max: 1} }
func anyOf(names ...string) Child    { return Child{Names: names, Min: 0, Max: many} }
func some(names ...string) Child     { return Child{Names: names, Min: 1, Max: many} }

func plus(attrs []Attr, more ...Attr) []Attr { return append(attrs, more...) }

const (
	tableA1  = "A.3.3 Table A.1 p.98"
	tableA2  = "A.3.4 Table A.2 p.99"
	tableA3  = "A.3.5 Table A.3 p.99"
	tableA4  = "A.3.6 Table A.4 p.100"
	tableA5  = "A.3.7 Table A.5 p.101"
	tableA6  = "A.3.8 Table A.6 p.101"
	tableA7  = "A.3.9 Table A.7 p.102"
	tableA8  = "A.3.10 Table A.8 p.103"
	tableA9  = "A.3.12 Table A.9 p.104"
	tableA10 = "A.3.15 Table A.10 p.104"
	tableA11 = "A.3.16 Table A.11 p.104"
	tableA12 = "A.3.17 Table A.12 p.105"
	tableA13 = "A.3.19 Table A.13 p.105"
)

var nodes = []string{"port", "property", "media", "effect", "context", "switch", "link", "meta", "metadata"}

// Rows is the MainDTV grammar, as A.3.2.1 lays it out with the profile's inherited attributes.
var Rows = []Row{
	{Element: "ncl", Module: "Structure", Source: tableA1,
		About:   "The root of every NCL document.",
		Attrs:   []Attr{required("id", ID, ""), attr("title", Text), attr("xmlns", Text)},
		Content: []Child{optional("head"), optional("body")},
		Wrong:   `<ncl xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/><body/></ncl>`,
		Right:   `<ncl id="quiz" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/><body/></ncl>`},
	{Element: "head", Module: "Structure", Source: tableA1,
		About: "Holds what the body uses: regions, descriptors, connectors, rules, transitions, fonts, users and imports.",
		Content: []Child{optional("importedDocumentBase"), optional("ruleBase"), optional("transitionBase"), anyOf("regionBase"),
			optional("descriptorBase"), optional("fontBase"), optional("connectorBase"), anyOf("meta"), anyOf("metadata"),
			{Names: []string{"userBase"}, Min: 0, Max: 1, Source: "A.3.17 p.144"}},
		Wrong: `<head><body/></head>`,
		Right: `<head><regionBase><region id="full"/></regionBase></head>`},
	{Element: "body", Module: "Structure", Source: tableA1,
		About:   "The document's outermost context: the nodes and links that are presented.",
		Attrs:   []Attr{attr("id", ID)},
		Content: []Child{anyOf(nodes...)},
		Wrong:   `<body><region id="full"/></body>`,
		Right:   `<body id="b"><media id="intro" src="intro.mp4"/></body>`},

	{Element: "regionBase", Module: "Layout", Source: tableA2,
		About:   "A set of regions of one device's screen.",
		Attrs:   []Attr{attr("id", ID), attr("device", Text)},
		Content: []Child{some("importBase", "region")},
		Wrong:   `<regionBase/>`,
		Right:   `<regionBase><region id="full" width="100%" height="100%"/></regionBase>`},
	{Element: "region", Module: "Layout", Source: tableA2,
		About: "A rectangle of the screen where media are shown; regions nest.",
		Attrs: plus(texts("title", "left", "right", "top", "bottom", "height", "width", "zIndex", "azimuthal", "polar", "direction", "location"),
			required("id", ID, "")),
		Content: []Child{anyOf("region")},
		Wrong:   `<region width="50%"/>`,
		Right:   `<region id="half" width="50%"/>`},

	{Element: "media", Module: "Media", Source: tableA3,
		About: "A content to present: video, audio, image, text, an NCL document, an NCLua script or the settings.",
		Attrs: []Attr{required("id", ID, ""), attr("src", Text), attr("refer", Reference), attr("instance", Instance),
			attr("type", MIME), attr("descriptor", Reference), attr("user", Text)},
		Content: []Child{anyOf("area", "property")},
		Wrong:   `<media id="intro" src="intro.mp4" type="vidoe/mp4"/>`,
		Right:   `<media id="intro" src="intro.mp4" type="video/mp4"/>`},
	{Element: "context", Module: "Context", Source: tableA3,
		About:   "A composition of nodes and links, presented together.",
		Attrs:   []Attr{required("id", ID, ""), attr("refer", Reference)},
		Content: []Child{anyOf(nodes...)},
		Wrong:   `<context><media id="intro" src="intro.mp4"/></context>`,
		Right:   `<context id="scene"><media id="intro" src="intro.mp4"/></context>`},

	{Element: "area", Module: "MediaContentAnchor", Source: tableA4,
		About: "A part of a media's content (a time span, a region, a text span, a labelled part of a script) links can refer to.",
		Attrs: plus(texts("coords", "beginText", "beginPosition", "endText", "endPosition", "first", "last", "label", "clip"),
			required("id", ID, ""), attr("begin", MediaTime), attr("end", MediaTime)),
		Wrong: `<area id="chorus" begin="five"/>`,
		Right: `<area id="chorus" begin="5s" end="10s"/>`},
	{Element: "port", Module: "CompositeNodeInterface", Source: tableA4,
		About: "An entry point of a composition: which of its nodes (and which interface) starts with it.",
		Attrs: []Attr{required("id", ID, ""), required("component", Reference, ""), attr("interface", Text)},
		Wrong: `<port id="entry"/>`,
		Right: `<port id="entry" component="intro"/>`},
	{Element: "property", Module: "PropertyAnchor", Source: tableA4,
		About: "A property of a node, such as its position or volume, that links can read and set.",
		Attrs: []Attr{required("name", Text, "A.3.6 p.120"), attr("value", Text)},
		Wrong: `<property value="10%"/>`,
		Right: `<property name="top" value="10%"/>`},
	{Element: "switchPort", Module: "SwitchInterface", Source: tableA4,
		About:   "An interface of a switch, mapped to an interface of each of its alternatives.",
		Attrs:   []Attr{required("id", ID, "A.3.6 p.120")},
		Content: []Child{some("mapping")},
		Wrong:   `<switchPort id="sp"/>`,
		Right:   `<switchPort id="sp"><mapping component="en" interface="chorus"/></switchPort>`},
	{Element: "mapping", Module: "SwitchInterface", Source: tableA4,
		About: "Inside a switchPort: the alternative, and its interface, the switchPort stands for.",
		Attrs: []Attr{attr("component", Reference), attr("interface", Text)},
		Wrong: `<mapping component="en" area="chorus"/>`,
		Right: `<mapping component="en" interface="chorus"/>`},

	{Element: "descriptor", Module: "Descriptor", Source: tableA5,
		About: "How a media is presented: where, for how long, and how it takes the focus.",
		Attrs: plus(texts("player", "freeze", "moveLeft", "moveRight", "moveUp", "moveDown", "focusIndex", "focusBorderWidth",
			"focusBorderTransparency", "focusSrc", "focusSelSrc", "transIn", "transOut"),
			required("id", ID, "A.3.7 p.120"), attr("explicitDur", Time), attr("region", Reference),
			attr("focusBorderColor", Color), attr("selBorderColor", Color)),
		Content: []Child{anyOf("descriptorParam")},
		Wrong:   `<descriptor id="dFull" region="full" explicitDur="5"/>`,
		Right:   `<descriptor id="dFull" region="full" explicitDur="5s"/>`},
	{Element: "descriptorParam", Module: "Descriptor", Source: tableA5,
		About: "One presentation setting of a descriptor, by name.",
		Attrs: texts("name", "value"),
		Wrong: `<descriptorParam name="soundLevel" content="0.5"/>`,
		Right: `<descriptorParam name="soundLevel" value="0.5"/>`},
	{Element: "descriptorBase", Module: "Descriptor", Source: tableA5,
		About:   "The document's descriptors.",
		Attrs:   []Attr{attr("id", ID)},
		Content: []Child{some("importBase", "descriptor", "descriptorSwitch")},
		Wrong:   `<descriptorBase/>`,
		Right:   `<descriptorBase><descriptor id="dFull" region="full"/></descriptorBase>`},
	{Element: "fontBase", Module: "Font", Source: tableA5,
		About:   "The fonts the document brings.",
		Attrs:   []Attr{attr("id", ID)},
		Content: []Child{anyOf("importBase", "font")},
		Wrong:   `<fontBase><region id="full"/></fontBase>`,
		Right:   `<fontBase><font fontFamily="Tiresias" src="fonts/tiresias.ttf"/></fontBase>`},
	{Element: "font", Module: "Font", Source: tableA5,
		About: "A font family, and the file it is read from.",
		Attrs: texts("fontFamily", "src", "fontStyle", "fontWeight"),
		Wrong: `<font family="Tiresias" src="fonts/tiresias.ttf"/>`,
		Right: `<font fontFamily="Tiresias" src="fonts/tiresias.ttf"/>`},

	{Element: "link", Module: "Linking", Source: tableA6,
		About:   "Uses a connector: says which nodes play each of its roles.",
		Attrs:   []Attr{attr("id", ID), required("xconnector", Reference, "A.3.8 p.124")},
		Content: []Child{anyOf("linkParam"), some("bind")},
		Wrong:   `<link xconnector="onEndStart"/>`,
		Right: `<link xconnector="onEndStart">
  <bind role="onEnd" component="intro"/>
  <bind role="start" component="question"/>
</link>`},
	{Element: "bind", Module: "Linking", Source: tableA6,
		About: "Inside a link: puts one node, or one of its interfaces, in one role of the connector.",
		Attrs: []Attr{required("role", Text, "A.3.8 p.124"), required("component", Reference, "A.3.8 p.124"),
			attr("interface", Text), attr("descriptor", Reference)},
		Content: []Child{anyOf("bindParam")},
		Wrong:   `<bind component="intro"/>`,
		Right:   `<bind role="onEnd" component="intro"/>`},
	{Element: "bindParam", Module: "Linking", Source: tableA6,
		About: "A value for a connector parameter, for one bind.",
		Attrs: []Attr{required("name", Text, "A.3.8 p.124"), attr("value", Text)},
		Wrong: `<bindParam value="5s"/>`,
		Right: `<bindParam name="delay" value="5s"/>`},
	{Element: "linkParam", Module: "Linking", Source: tableA6,
		About: "A value for a connector parameter, for the whole link.",
		Attrs: []Attr{required("name", Text, "A.3.8 p.124"), attr("value", Text)},
		Wrong: `<linkParam value="5s"/>`,
		Right: `<linkParam name="delay" value="5s"/>`},

	{Element: "causalConnector", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About:   `A reusable "when … then …" relation, whose roles a link fills in.`,
		Attrs:   []Attr{required("id", ID, "A.3.9 p.128")},
		Content: []Child{anyOf("connectorParam"), one("simpleCondition", "compoundCondition"), one("simpleAction", "compoundAction")},
		Wrong: `<causalConnector id="onEndStart">
  <simpleCondition role="onEnd"/>
</causalConnector>`,
		Right: `<causalConnector id="onEndStart">
  <simpleCondition role="onEnd"/>
  <simpleAction role="start"/>
</causalConnector>`},
	{Element: "connectorParam", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About: "A parameter of a connector, given its value by a link's linkParam or a bind's bindParam.",
		Attrs: texts("name", "type"),
		Wrong: `<connectorParam name="delay" value="5s"/>`,
		Right: `<connectorParam name="delay"/>`},
	{Element: "simpleCondition", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About: `A "when" of a connector: a role, such as onBegin, and the event transition it waits for.`,
		Attrs: plus(texts("eventType", "key", "user"),
			required("role", Text, "A.3.9 p.128"), attr("transition", Transition), attr("delay", Time), attr("min", Min), attr("max", Max), attr("qualifier", Boolean)),
		Wrong: `<simpleCondition role="onBegin" max="unbounded" qualifier="xor"/>`,
		Right: `<simpleCondition role="onBegin" max="unbounded" qualifier="or"/>`},
	{Element: "compoundCondition", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About:   "Conditions and statements joined by and or or.",
		Attrs:   []Attr{attr("operator", Boolean), attr("delay", Time)},
		Content: []Child{some("simpleCondition", "compoundCondition"), anyOf("assessmentStatement", "compoundStatement")},
		Wrong:   `<compoundCondition operator="and"/>`,
		Right: `<compoundCondition operator="and">
  <simpleCondition role="onBegin"/>
  <simpleCondition role="onSelection" key="RED"/>
</compoundCondition>`},
	{Element: "simpleAction", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About: `A "then" of a connector: a role, such as start, and the action it takes.`,
		Attrs: plus(texts("eventType", "value", "repeat", "by"),
			required("role", Text, "A.3.9 p.131"), attr("actionType", ActionType), attr("delay", Time), attr("min", Min), attr("max", Max),
			attr("qualifier", Sequential), attr("repeatDelay", Time), attr("duration", Time)),
		Wrong: `<simpleAction actionType="start"/>`,
		Right: `<simpleAction role="start"/>`},
	{Element: "compoundAction", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About:   "Actions taken in sequence.",
		Attrs:   []Attr{attr("operator", Sequential), attr("delay", Time)},
		Content: []Child{some("simpleAction", "compoundAction")},
		Wrong: `<compoundAction operator="par">
  <simpleAction role="start" max="unbounded"/>
</compoundAction>`,
		Right: `<compoundAction operator="seq">
  <simpleAction role="start" max="unbounded"/>
</compoundAction>`},
	{Element: "assessmentStatement", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About:   "Compares an event attribute or node property with another, or with a value.",
		Attrs:   []Attr{required("comparator", Comparator, "A.3.9 p.134")},
		Content: []Child{one("attributeAssessment"), one("attributeAssessment", "valueAssessment")},
		Wrong: `<assessmentStatement comparator="==">
  <attributeAssessment role="score" eventType="attribution" attributeType="nodeProperty"/>
  <valueAssessment value="10"/>
</assessmentStatement>`,
		Right: `<assessmentStatement comparator="gte">
  <attributeAssessment role="score" eventType="attribution" attributeType="nodeProperty"/>
  <valueAssessment value="10"/>
</assessmentStatement>`},
	{Element: "attributeAssessment", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About: "Inside an assessmentStatement: the event attribute or node property a role reads.",
		Attrs: texts("role", "eventType", "key", "attributeType", "offset"),
		Wrong: `<attributeAssessment role="score" property="points"/>`,
		Right: `<attributeAssessment role="score" eventType="attribution" attributeType="nodeProperty"/>`},
	{Element: "valueAssessment", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About: "Inside an assessmentStatement: the value compared.",
		Attrs: texts("value"),
		Wrong: `<valueAssessment content="10"/>`,
		Right: `<valueAssessment value="10"/>`},
	{Element: "compoundStatement", Module: "CausalConnectorFunctionality", Source: tableA7, Parameters: true,
		About:   "Statements joined by and or or, optionally negated.",
		Attrs:   []Attr{attr("operator", Boolean), attr("isNegated", TrueOrFalse)},
		Content: []Child{some("assessmentStatement", "compoundStatement")},
		Wrong:   `<compoundStatement operator="or"/>`,
		Right: `<compoundStatement operator="or" isNegated="true">
  <assessmentStatement comparator="eq">
    <attributeAssessment role="answer" eventType="attribution" attributeType="nodeProperty"/>
    <valueAssessment value="yes"/>
  </assessmentStatement>
</compoundStatement>`},
	{Element: "connectorBase", Module: "ConnectorBase", Source: tableA7,
		About:   "The document's connectors.",
		Attrs:   []Attr{attr("id", ID)},
		Content: []Child{anyOf("importBase", "causalConnector")},
		Wrong:   `<connectorBase><descriptor id="dFull"/></connectorBase>`,
		Right:   `<connectorBase><importBase alias="conn" documentURI="connectors.ncl"/></connectorBase>`},

	{Element: "ruleBase", Module: "TestRule", Source: tableA8,
		About:   "The rules switches use to choose an alternative.",
		Attrs:   []Attr{attr("id", ID)},
		Content: []Child{some("importBase", "rule", "compositeRule")},
		Wrong:   `<ruleBase/>`,
		Right:   `<ruleBase><rule id="rEn" var="system.language" comparator="eq" value="en"/></ruleBase>`},
	{Element: "rule", Module: "TestRule", Source: tableA8,
		About: "Compares a settings property with a value.",
		Attrs: []Attr{required("id", ID, "A.3.10 p.135"), required("var", Text, "A.3.10 p.135"),
			required("comparator", Comparator, "A.3.10 p.135"), required("value", Text, "A.3.10 p.135")},
		Wrong: `<rule id="rEn" var="system.language" value="en"/>`,
		Right: `<rule id="rEn" var="system.language" comparator="eq" value="en"/>`},
	{Element: "compositeRule", Module: "TestRule", Source: tableA8,
		About:   "Rules joined by and or or.",
		Attrs:   []Attr{required("id", ID, "A.3.10 p.135"), required("operator", Boolean, "A.3.10 p.135")},
		Content: []Child{some("rule", "compositeRule")},
		Wrong: `<compositeRule id="rEnHD" operator="xor">
  <rule id="rEn" var="system.language" comparator="eq" value="en"/>
</compositeRule>`,
		Right: `<compositeRule id="rEnHD" operator="and">
  <rule id="rEn" var="system.language" comparator="eq" value="en"/>
  <rule id="rHD" var="system.screenSize" comparator="eq" value="1920,1080"/>
</compositeRule>`},
	{Element: "bindRule", Module: "TestRuleUse", Source: tableA8,
		About: "Chooses an alternative of a switch, or a descriptor of a descriptorSwitch, when a rule holds.",
		Attrs: []Attr{required("constituent", Reference, "A.3.10 p.135"), required("rule", Reference, "A.3.10 p.135")},
		Wrong: `<bindRule constituent="en"/>`,
		Right: `<bindRule constituent="en" rule="rEn"/>`},
	{Element: "switch", Module: "ContentControl", Source: tableA8,
		About:   "Alternative nodes, of which the rules choose one when the switch starts.",
		Attrs:   []Attr{required("id", ID, "A.3.10 p.136"), attr("refer", Reference)},
		Content: []Child{optional("defaultComponent"), anyOf("switchPort", "bindRule", "media", "context", "switch")},
		Wrong:   `<switch id="language"><port id="entry" component="en"/></switch>`,
		Right: `<switch id="language">
  <bindRule constituent="en" rule="rEn"/>
  <media id="en" src="en.png"/>
</switch>`},
	{Element: "defaultComponent", Module: "ContentControl", Source: tableA8,
		About: "The alternative a switch chooses when no rule holds.",
		Attrs: []Attr{attr("component", Reference)},
		Wrong: `<defaultComponent component="#en"/>`,
		Right: `<defaultComponent component="en"/>`},
	{Element: "descriptorSwitch", Module: "DescriptorControl", Source: tableA8,
		About:   "Alternative descriptors, of which the rules choose one.",
		Attrs:   []Attr{required("id", ID, "A.3.10 p.136")},
		Content: []Child{optional("defaultDescriptor"), anyOf("bindRule", "descriptor")},
		Wrong:   `<descriptorSwitch><descriptor id="dEn" region="full"/></descriptorSwitch>`,
		Right: `<descriptorSwitch id="dLanguage">
  <bindRule constituent="dEn" rule="rEn"/>
  <descriptor id="dEn" region="full"/>
</descriptorSwitch>`},
	{Element: "defaultDescriptor", Module: "DescriptorControl", Source: tableA8,
		About: "The descriptor a descriptorSwitch chooses when no rule holds.",
		Attrs: []Attr{attr("descriptor", Reference)},
		Wrong: `<defaultDescriptor descriptor="d En"/>`,
		Right: `<defaultDescriptor descriptor="dEn"/>`},

	{Element: "importBase", Module: "Import", Source: tableA9,
		About: "Brings in a base (regions, descriptors, connectors…) of another document, named by an alias.",
		Attrs: []Attr{required("alias", ID, "A.3.12 p.137"), required("documentURI", Text, "A.3.12 p.137"),
			attr("region", Reference), attr("baseId", Text)},
		Wrong: `<importBase documentURI="connectors.ncl"/>`,
		Right: `<importBase alias="conn" documentURI="connectors.ncl"/>`},
	{Element: "importedDocumentBase", Module: "Import", Source: tableA9,
		About:   "The documents this one imports whole.",
		Attrs:   []Attr{attr("id", ID)},
		Content: []Child{some("importNCL")},
		Wrong:   `<importedDocumentBase/>`,
		Right:   `<importedDocumentBase><importNCL alias="lib" documentURI="lib.ncl"/></importedDocumentBase>`},
	{Element: "importNCL", Module: "Import", Source: tableA9,
		About: "Brings in another document, whose elements are named through an alias.",
		Attrs: []Attr{required("alias", ID, "A.3.12 p.138"), required("documentURI", Text, "A.3.12 p.138")},
		Wrong: `<importNCL alias="1lib" documentURI="lib.ncl"/>`,
		Right: `<importNCL alias="lib" documentURI="lib.ncl"/>`},

	{Element: "transitionBase", Module: "TransitionBase", Source: tableA10,
		About: "The document's transition effects.",
		Attrs: []Attr{attr("id", ID)},
		// Table A.10 writes ( importBase, transition )+, but no other base pairs its children, so they are read as alternatives.
		Content: []Child{some("importBase", "transition")},
		Wrong:   `<transitionBase/>`,
		Right:   `<transitionBase><transition id="fade" type="fade" dur="1s"/></transitionBase>`},
	{Element: "transition", Module: "Transition", Source: tableA10,
		About: "A transition effect a descriptor plays when its media starts or ends.",
		Attrs: plus(texts("subtype", "startProgress", "endProgress", "direction", "horzRepeat", "vertRepeat", "borderWidth"),
			required("id", ID, "A.3.15 p.142"), required("type", Text, "A.3.15 p.142"), attr("dur", Time),
			attr("fadeColor", Color), attr("borderColor", Color)),
		Wrong: `<transition id="fade" dur="1s"/>`,
		Right: `<transition id="fade" type="fade" dur="1s"/>`},

	{Element: "meta", Module: "Metainformation", Source: tableA11,
		About: "A name and value describing the document.",
		Attrs: texts("name", "content"),
		Wrong: `<meta name="author" value="UFF"/>`,
		Right: `<meta name="author" content="UFF"/>`},
	{Element: "metadata", Module: "Metainformation", Source: tableA11, AnyContent: true,
		About: "An RDF tree describing the document.",
		Wrong: `<metadata id="about"/>`,
		Right: `<metadata><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"/></metadata>`},

	{Element: "userBase", Module: "Users", Source: tableA12,
		About:   "The viewer profiles the document targets.",
		Attrs:   []Attr{attr("id", ID)},
		Content: []Child{some("importBase", "userProfile")},
		Wrong:   `<userBase/>`,
		Right:   `<userBase><userProfile id="viewer" src="viewer.sparql"/></userBase>`},
	{Element: "userProfile", Module: "Users", Source: tableA12,
		About: "A viewer profile: a query over the viewer's attributes, and how many viewers it takes.",
		Attrs: []Attr{attr("id", ID), attr("src", Text), attr("min", Text), attr("max", Text)},
		Wrong: `<userProfile id="viewer" query="viewer.sparql"/>`,
		Right: `<userProfile id="viewer" src="viewer.sparql"/>`},

	{Element: "effect", Module: "SensoryEffect", Source: tableA13,
		About:   "A sensory effect, such as light, wind or scent, presented as a node.",
		Attrs:   []Attr{attr("id", ID), attr("type", Text), attr("descriptor", Reference)},
		Content: []Child{anyOf("area", "property")},
		Wrong:   `<effect id="wind" type="WindType"><media id="fan" src="fan.png"/></effect>`,
		Right:   `<effect id="wind" type="WindType"><property name="intensity" value="0.5"/></effect>`},
}
