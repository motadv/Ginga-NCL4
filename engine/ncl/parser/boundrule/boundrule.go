package boundrule

import (
	"fmt"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// Rule holds what reads through a pointer, as it needs the element a reference names.
type Rule struct {
	Name         string
	About        string
	Source       string
	Wrong, Right string
	// Files are the other files of each example's App bundle, by path.
	WrongFiles, RightFiles map[string]string
	check                  func(in input, report reporter)
}

// Script reads an NCLua media's code by its bundle path; the Parser hands it its own source, as it does no I/O.
type Script func(src string) ([]byte, error)

type input struct {
	*document.Document
	script Script
}

type reporter func(at string, code diagnostic.Code, subject, message string)

var Rules = []Rule{
	{Name: "bind-role", About: "A bind's role is a role of the link's connector.", Source: "A.3.8 p.124", check: bindRole,
		Wrong: wrapLink(`<bind role="onEnd" component="intro"/>
    <bind role="begin" component="question"/>`),
		Right: wrapLink(`<bind role="onEnd" component="intro"/>
    <bind role="start" component="question"/>`)},
	{Name: "role-event", About: "A simpleCondition or simpleAction whose role is no reserved value of Table A.23 or A.26 writes its eventType and its transition or actionType; a Table A.29 role the Engine does not support yet loads with a warning, as its links never fire.",
		Source: "A.3.9 p.128, p.132; A.3.18 p.149", check: roleEvent,
		Wrong: roleLink(`<simpleAction role="show"/>`, "show", "onBeginTouch"),
		Right: roleLink(`<simpleAction role="show" eventType="presentation" actionType="start"/>`, "show", "onSelection")},
	{Name: "bind-count", About: "A link binds each role of its connector at least min and at most max times, both 1 when not written.",
		Source: "A.3.9 p.131", check: bindCount,
		Wrong: wrapLink(`<bind role="onEnd" component="intro"/>
    <bind role="start" component="question"/>
    <bind role="start" component="intro"/>`),
		Right: wrapLink(`<bind role="onEnd" component="intro"/>
    <bind role="start" component="question"/>`)},
	{Name: "param-not-in-connector", About: "A linkParam's or bindParam's name is a parameter of the link's connector.",
		Source: "A.3.8 p.124", check: paramNotInConnector,
		Wrong: wrapLink(`<linkParam name="delay" value="2s"/>
    <bind role="onEnd" component="intro"/>
    <bind role="start" component="question"/>`),
		Right: wrapLink(`<bind role="onEnd" component="intro"/>
    <bind role="start" component="question"/>`)},
	{Name: "param-unsupplied", About: "A connector parameter an attribute reads as `$name` gets its value from a bindParam or linkParam; without one, the attribute acts as not written.",
		Source: "A.3.9 p.134", check: paramUnsupplied,
		Wrong: wrapLink(`<bind role="onEnd" component="intro"/>
    <bind role="start" component="question"/>`, `<connectorParam name="wait"/>`),
		Right: wrapLink(`<linkParam name="wait" value="2s"/>
    <bind role="onEnd" component="intro"/>
    <bind role="start" component="question"/>`, `<connectorParam name="wait"/>`)},
	{Name: "link-cycle", About: "Links that cause each other within one instant may loop forever; the reaction depth guard cuts the loop.",
		Source: "A.3.8 p.124", check: linkCycle,
		Wrong: `<ncl id="loop" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>
  <connectorBase>
    <causalConnector id="onBeginStop"><simpleCondition role="onBegin"/><simpleAction role="stop"/></causalConnector>
    <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
  </connectorBase>
</head>
<body id="b">
  <port id="entry" component="a"/>
  <media id="a" src="a.mp4"/>
  <link id="stopOnBegin" xconnector="onBeginStop"><bind role="onBegin" component="a"/><bind role="stop" component="a"/></link>
  <link id="restartOnEnd" xconnector="onEndStart"><bind role="onEnd" component="a"/><bind role="start" component="a"/></link>
</body>
</ncl>`,
		Right: `<ncl id="loop" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>
  <connectorBase>
    <causalConnector id="onBeginStop"><simpleCondition role="onBegin"/><simpleAction role="stop" delay="5s"/></causalConnector>
    <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
  </connectorBase>
</head>
<body id="b">
  <port id="entry" component="a"/>
  <media id="a" src="a.mp4"/>
  <link id="stopOnBegin" xconnector="onBeginStop"><bind role="onBegin" component="a"/><bind role="stop" component="a"/></link>
  <link id="restartOnEnd" xconnector="onEndStart"><bind role="onEnd" component="a"/><bind role="start" component="a"/></link>
</body>
</ncl>`},
	{Name: "lua-syntax", About: "An NCLua media's src is Lua code that parses; a script that does not is never run.",
		Source: "A.4.5 p.188", check: luaSyntax,
		Wrong: script, WrongFiles: map[string]string{"game.lua": "function start("},
		Right: script, RightFiles: map[string]string{"game.lua": "function start() end"}},
	{Name: "region-value", About: "A region's left, right, top, bottom, width, height, zIndex and location are values their Property rule allows, whether or not a media uses the region.",
		Source: "A.3.4 p.109", check: regionValues,
		Wrong: values(`<regionBase><region id="full" width="lots"/></regionBase>`, ``),
		Right: values(`<regionBase><region id="full" width="100%"/></regionBase>`, ``)},
	{Name: "descriptor-value", About: "A descriptor's focusBorderTransparency is a value the media's Property rule allows, and each descriptorParam's value one the Property rule of every element naming the descriptor allows; a descriptor nothing names follows the media's.",
		Source: "A.3.7 p.121", check: descriptorValues,
		Wrong: values(`<descriptorBase><descriptor id="loud"><descriptorParam name="soundLevel" value="loud"/></descriptor></descriptorBase>`, ``),
		Right: values(`<descriptorBase><descriptor id="loud"><descriptorParam name="soundLevel" value="1"/></descriptor></descriptorBase>`, ``)},
	{Name: "property-value", About: "A media's property value is one its name's Property rule allows.",
		Source: "A.3.6 p.118", check: propertyValues,
		Wrong: values(``, `<media id="logo" src="logo.png"><property name="transparency" value="half"/></media>`),
		Right: values(``, `<media id="logo" src="logo.png"><property name="transparency" value="50%"/></media>`)},
	{Name: "instant-attribution", About: "A set with a duration names a media's property whose Property rule reads a number, a length or a colour; any other property takes its value at once.",
		Source: "A.3.14 p.141", check: instantAttribution,
		Wrong: gradualSet(`visible`, `false`, ``), Right: gradualSet(`transparency`, `100%`, ``)},
	{Name: "step-unit", About: "A set's by is written with no unit or in the unit of its value; one in another unit runs the change linearly.",
		Source: "A.3.14 p.141", check: stepUnits,
		Wrong: gradualSet(`transparency`, `1`, `25%`), Right: gradualSet(`transparency`, `100%`, `25%`)},
}

// Check reports each Diagnostic once, as a Referrer's copy holds the links its Referent wrote.
func Check(d *document.Document, script Script) []diagnostic.Diagnostic {
	var ds []diagnostic.Diagnostic
	reported := map[string]bool{}
	for _, r := range Rules {
		r.check(input{d, script}, func(at string, code diagnostic.Code, subject, message string) {
			diag := code.New(subject, message)
			diag.Source, diag.Rule = at, diagnostic.Rule(r.Name)
			if key := at + message; !reported[key] {
				reported[key] = true
				ds = append(ds, diag)
			}
		})
	}
	return ds
}

func bindRole(d input, report reporter) {
	eachLink(d, func(l *document.Link) {
		roles := roles(l.Connector)
		for _, b := range l.Binds {
			if !roles[b.Role] {
				report(b.Place.Of("role"), diagnostic.BindRole, "bind.role",
					fmt.Sprintf("role %q is not in connector %q", b.Role, l.Connector.ID))
			}
		}
	})
}

// bindCount skips a link binding a role its connector lacks, as that bind is most likely the one missing.
func bindCount(d input, report reporter) {
	eachLink(d, func(l *document.Link) {
		counts := map[string]int{}
		roles := roles(l.Connector)
		for _, b := range l.Binds {
			if !roles[b.Role] {
				return
			}
			counts[b.Role]++
		}
		for _, c := range cardinalities(l.Connector) {
			n := counts[c.role]
			switch {
			case n < c.min:
				report(l.Place.At, diagnostic.BindCount, "link.bind", fmt.Sprintf(
					"%s: role %q of connector %q has %s, at least %d", label(l), c.role, l.Connector.ID, binds(n), c.min))
			case c.max != unbounded && n > c.max:
				report(l.Place.At, diagnostic.BindCount, "link.bind", fmt.Sprintf(
					"%s: role %q of connector %q has %s, at most %d", label(l), c.role, l.Connector.ID, binds(n), c.max))
			}
		}
	})
}

func paramNotInConnector(d input, report reporter) {
	eachLink(d, func(l *document.Link) {
		declared := map[string]bool{}
		for _, p := range l.Connector.ConnectorParams {
			declared[p.Name] = true
		}
		check := func(element, name string, at document.Place) {
			if !declared[name] {
				report(at.Of("name"), diagnostic.ParamNotInConnector, element+".name", fmt.Sprintf(
					"%s: %s %q is not a parameter of connector %q", label(l), element, name, l.Connector.ID))
			}
		}
		for _, p := range l.LinkParams {
			check("linkParam", p.Name, p.Place)
		}
		for _, b := range l.Binds {
			for _, p := range b.BindParams {
				check("bindParam", p.Name, p.Place)
			}
		}
	})
}

func binds(n int) string {
	if n == 1 {
		return "1 bind"
	}
	return fmt.Sprintf("%d binds", n)
}

func label(l *document.Link) string {
	if l.ID == "" {
		return fmt.Sprintf("<link xconnector=%q>", l.Connector.ID)
	}
	return fmt.Sprintf("link %q", l.ID)
}

// eachLink skips a link without a connector, as binding already reported the xconnector it could not bind.
func eachLink(d input, visit func(l *document.Link)) {
	eachLinkIn(d, func(_ *document.Node, l *document.Link) { visit(l) })
}

func eachLinkIn(d input, visit func(owner *document.Node, l *document.Link)) {
	var walk func(n *document.Node)
	walk = func(n *document.Node) {
		for _, l := range n.Links {
			if l.Connector != nil {
				visit(n, l)
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	if d.Body != nil {
		walk(d.Body)
	}
}

func roleLink(action, actionRole string, conditionRole ...string) string {
	condition := "onEnd"
	if len(conditionRole) > 0 {
		condition = conditionRole[0]
	}
	return `<ncl id="quiz" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>
  <connectorBase>
    <causalConnector id="whenThen">
      <simpleCondition role="` + condition + `"/>
      ` + action + `
    </causalConnector>
  </connectorBase>
</head>
<body id="b">
  <media id="intro" src="intro.mp4"/>
  <media id="question" src="question.png"/>
  <link xconnector="whenThen">
    <bind role="` + condition + `" component="intro"/>
    <bind role="` + actionRole + `" component="question"/>
  </link>
</body>
</ncl>`
}

func values(head, body string) string {
	return `<ncl id="quiz" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>` + head + `</head>
<body id="b">` + body + `</body>
</ncl>`
}

const script = `<ncl id="quiz" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<body id="b">
  <port id="entry" component="game"/>
  <media id="game" src="game.lua"/>
</body>
</ncl>`

func gradualSet(property, value, by string) string {
	if by != "" {
		by = ` by="` + by + `"`
	}
	return `<ncl id="quiz" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>
  <connectorBase>
    <causalConnector id="onEndFade">
      <simpleCondition role="onEnd"/>
      <simpleAction role="set" value="` + value + `" duration="2s"` + by + `/>
    </causalConnector>
  </connectorBase>
</head>
<body id="b">
  <media id="intro" src="intro.mp4"/>
  <media id="logo" src="logo.png"><property name="` + property + `"/></media>
  <link xconnector="onEndFade">
    <bind role="onEnd" component="intro"/>
    <bind role="set" component="logo" interface="` + property + `"/>
  </link>
</body>
</ncl>`
}

// wrapLink gives an example one connector: with a param, its action waits on it.
func wrapLink(binds string, param ...string) string {
	action := `<simpleAction role="start"/>`
	if len(param) > 0 {
		action = param[0] + `
      <simpleAction role="start" delay="$wait"/>`
	}
	return `<ncl id="quiz" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>
  <connectorBase>
    <causalConnector id="onEndStart">
      <simpleCondition role="onEnd"/>
      ` + action + `
    </causalConnector>
  </connectorBase>
</head>
<body id="b">
  <media id="intro" src="intro.mp4"/>
  <media id="question" src="question.png"/>
  <link xconnector="onEndStart">
    ` + binds + `
  </link>
</body>
</ncl>`
}
