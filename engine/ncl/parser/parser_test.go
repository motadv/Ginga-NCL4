package parser_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/parser"
)

func bundle(files map[string]string) parser.Source {
	return func(name string) ([]byte, error) {
		text, ok := files[name]
		if !ok {
			return nil, fs.ErrNotExist
		}
		return []byte(text), nil
	}
}

func parse(t *testing.T, files map[string]string) []string {
	t.Helper()
	var lines []string
	ds, err := parser.Parse(bundle(files), "main.ncl")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		lines = append(lines, d.Source+": "+d.Severity.String()+": "+d.Code.String()+": "+d.Message)
	}
	return lines
}

func expect(t *testing.T, got []string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !slices.ContainsFunc(got, func(g string) bool { return strings.HasPrefix(g, w) }) {
			t.Errorf("no Diagnostic starting %q in:\n%s", w, strings.Join(got, "\n"))
		}
	}
}

func errorsIn(ds []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	return slices.DeleteFunc(slices.Clone(ds), func(d diagnostic.Diagnostic) bool { return d.Severity != diagnostic.Error })
}

const head = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">`

// A.3.1 p.96: an NCL document is XML.
func TestMalformedXMLIsPlacedAndEndsTheDocument(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": "<ncl id=\"app\">\n<head/>\n  <body></head>\n</ncl>"})
	expect(t, got, "main.ncl:3:16: error: xml-malformed: ")
	if len(got) != 1 {
		t.Errorf("want only the malformed XML, got:\n%s", strings.Join(got, "\n"))
	}
}

const quiz = `<ncl id="quiz" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="full" width="100%" height="100%"/>
    </regionBase>
    <descriptorBase>
      <descriptor id="dFull" region="full"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="b">
    <port id="intro" component="intro"/>
    <media id="intro" src="intro.mp4" type="vidoe/mp4" descriptor="dFull"/>
    <media id="question" src="question.png" descriptor="dFull"/>
    <link xconnector="onEndStart">
      <bind role="onEnd" component="intro"/>
      <bind role="begin" component="question"/>
    </link>
  </body>
</ncl>`

// A.3.5 p.111: type follows the MIME Media Types format of RFC 2046.
func TestAValueOutsideItsValueTypeIsPlacedOnTheAttribute(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": quiz})
	expect(t, got, `main.ncl:18:39: error: value-breaks-rule: type of <media>: "vidoe/mp4" is not a MIME type`)
}

// A.3.3 p.107: an id uniquely identifies an element within a document.
func TestAnIDUsedTwiceIsPlacedOnItsSecondUse(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": quiz})
	expect(t, got, `main.ncl:18:12: error: duplicate-id: id "intro" is already used at line 17`)
}

// A.3.8 p.124: a bind's role references a role in the connector.
func TestABindRoleItsConnectorLacksIsPlacedOnTheRole(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": quiz})
	expect(t, got, `main.ncl:22:13: error: bind-role: role "begin" is not in connector "onEndStart"`)
}

func TestEveryStageReportsSoAllMistakesComeOutTogether(t *testing.T) {
	ds, _ := parser.Parse(bundle(map[string]string{"main.ncl": quiz}), "main.ncl")
	if n := len(errorsIn(ds)); n != 3 {
		t.Errorf("want the MIME type, the duplicate id and the bind role, got %d errors: %v", n, ds)
	}
}

// A.3.6 Table A.4 p.100: <area> has no content.
func TestAChildItsParentDoesNotHoldIsReported(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<body>
<media id="m" src="a.png"><area id="a"><property name="label"/></area></media>
</body></ncl>`})
	expect(t, got, "main.ncl:2:40: error: unexpected-element: <property> cannot be a child of <area>")
}

// A.3.1 p.97: the CausalConnector profile has no Descriptor module.
func TestOutOfProfileElementsAreErrorsAndCascadeNothing(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": `<ncl id="c" xmlns="http://www.ncl.org.br/NCL4.0/CausalConnectorProfile">
<head>
  <descriptorBase><descriptor id="dVideo"/></descriptorBase>
  <connectorBase><causalConnector id="cc"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector></connectorBase>
</head>
</ncl>`})
	expect(t, got, "main.ncl:3:3: error: module-not-in-profile:", "main.ncl:3:19: error: module-not-in-profile:")
	if len(got) != 2 {
		t.Errorf("want only the two out-of-profile elements, got:\n%s", strings.Join(got, "\n"))
	}
}

// A.3.5 p.115: type is optional except for a <media> without src.
func TestAMediaWithoutSrcNeedsAType(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<body>
<media id="m"/><media id="settings" type="application/x-ginga-settings"/><context id="c"><media id="r" refer="m"/></context>
</body></ncl>`})
	expect(t, got, "main.ncl:2:1: error: missing-attribute: <media> without src needs the type attribute")
	if len(got) != 1 {
		t.Errorf("want only the media without src or type, got:\n%s", strings.Join(got, "\n"))
	}
}

// A.3.6 p.120: each interface of a node has its own identifier.
func TestAPropertyNamedLikeAnotherInterfaceClashes(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<body>
<media id="m" src="a.png"><area id="top" begin="1s"/><property name="top"/></media>
</body></ncl>`})
	expect(t, got, `main.ncl:2:64: error: interface-id-clash: property "top" has the same name as area "top" of <media id="m">`)
}

// A.4.5 p.187: an NCLua area names a part of the code by its label.
func TestAnNCLuaAreaNamesAPartOfTheCode(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<body>
<media id="lua" src="main.lua"><area id="a" begin="1s" label="menu"/><area id="b"/></media>
</body></ncl>`})
	expect(t, got,
		`main.ncl:2:45: warn: code-area: area "a" of NCLua media "lua": begin is ignored, as a part of the code has no time`,
		`main.ncl:2:70: warn: code-area: area "b" of NCLua media "lua" has no label to name its part of the code`)
}

func importing(imports string) string {
	return head + `<head>
<importedDocumentBase>` + imports + `</importedDocumentBase>
</head><body/></ncl>`
}

// A.3.12 p.138: an imported document is a document of its own.
func TestAnImportedDocumentIsCheckedAtItsOwnPath(t *testing.T) {
	got := parse(t, map[string]string{
		"main.ncl":    importing(`<importNCL alias="lib" documentURI="lib/lib.ncl"/>`),
		"lib/lib.ncl": `<ncl id="lib" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body><media id="m" type="vidoe/mp4"/></body></ncl>`,
	})
	expect(t, got, `lib/lib.ncl:1:87: error: value-breaks-rule: type of <media>: "vidoe/mp4"`)
}

// A.3.12 p.137: imports are transitive, so a document may be reached twice.
func TestADocumentImportedTwiceIsReadOnce(t *testing.T) {
	got := parse(t, map[string]string{
		"main.ncl": importing(`<importNCL alias="a" documentURI="lib.ncl"/><importNCL alias="b" documentURI="./lib.ncl"/>`),
		"lib.ncl":  `<ncl id="lib" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body><media id="m" type="vidoe/mp4"/></body></ncl>`,
	})
	if len(got) != 1 {
		t.Errorf("want lib.ncl's error once, got:\n%s", strings.Join(got, "\n"))
	}
}

// A.3.12 p.137: documentURI names a document of the App bundle.
func TestAnImportThatCannotBeReadIsPlacedOnItsDocumentURI(t *testing.T) {
	got := parse(t, map[string]string{
		"main.ncl": importing(`<importNCL alias="a" documentURI="missing.ncl"/>
<importNCL alias="b" documentURI="../outside.ncl"/>
<importNCL alias="c" documentURI="cycle.ncl"/>`),
		"cycle.ncl": `<ncl id="cycle" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><importedDocumentBase>
<importNCL alias="m" documentURI="main.ncl"/></importedDocumentBase></head></ncl>`,
	})
	expect(t, got,
		`main.ncl:2:44: error: import-failed: alias "a" imports "missing.ncl": `,
		`main.ncl:3:22: error: outside-bundle: alias "b" imports "../outside.ncl": the path leaves the App bundle`,
		`cycle.ncl:2:22: error: import-failed: alias "m" imports "main.ncl": import cycle main.ncl → cycle.ncl → main.ncl`)
}

// A.3.12 p.137: an imported base is read with its own document's profile.
func TestABaseImportedFromAnotherProfileIsWarned(t *testing.T) {
	got := parse(t, map[string]string{
		"main.ncl": head + `<head><connectorBase><importBase alias="c" documentURI="conn.ncl"/></connectorBase></head><body/></ncl>`,
		"conn.ncl": `<ncl id="conn" xmlns="http://www.ncl.org.br/NCL4.0/CausalConnectorProfile"><head><connectorBase/></head></ncl>`,
	})
	expect(t, got, `main.ncl:1:110: warn: import-profile-differs: alias "c" imports "conn.ncl", read with profile CausalConnectorProfile rather than MainDTVProfile`)
}

func TestAnUnreadableMainDocumentIsNoDiagnostic(t *testing.T) {
	if _, err := parser.Parse(bundle(nil), "main.ncl"); err == nil {
		t.Error("want an error for a bundle without its main document")
	}
}

// A.3.5 p.111: the MIME type check holds in an ISO-8859-1 document too.
func TestAnISO88591DocumentIsReadAndPlacedByCharacter(t *testing.T) {
	latin1 := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n" + head + "<body>\n<media id=\"m\" src=\"\xe9.png\" type=\"x\"/>\n</body></ncl>"
	got := parse(t, map[string]string{"main.ncl": latin1})
	expect(t, got, `main.ncl:3:27: error: value-breaks-rule: type of <media>: "x" is not a MIME type`)
}

// A.3.3 Table A.1 p.98: <ncl> holds head?.
func TestAnElementHeldMoreTimesThanItsRowAllowsIsReported(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + "<head/>\n<head/><body/></ncl>"})
	expect(t, got, "main.ncl:2:1: error: unexpected-element: <ncl> holds at most one <head>")
}

// A.3.6 p.118: an area's begin and end may be seconds, a time of day or a date and time.
func TestAnAreaTimeMayBeATimeOfDayOrADateAndTime(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<body>
<media id="clock" type="application/x-ginga-time"><area id="a" begin="2026-11-25T20:30:00-03:00" end="20:45:00.5"/><area id="b" begin="soon"/></media>
</body></ncl>`})
	expect(t, got, `main.ncl:2:129: warn: time-unreadable: begin of <area>: "soon"`)
	if len(got) != 1 {
		t.Errorf("want only the unreadable time, got:\n%s", strings.Join(got, "\n"))
	}
}

// A.3.12 p.137: an imported base is read with its own document's profile, however often it is imported.
func TestEveryImportOfADocumentFromAnotherProfileIsWarned(t *testing.T) {
	got := parse(t, map[string]string{
		"main.ncl": head + `<head><connectorBase><importBase alias="c" documentURI="conn.ncl"/><importBase alias="d" documentURI="conn.ncl"/></connectorBase></head><body/></ncl>`,
		"conn.ncl": `<ncl id="conn" xmlns="http://www.ncl.org.br/NCL4.0/CausalConnectorProfile"><head><connectorBase/></head></ncl>`,
	})
	expect(t, got, `main.ncl:1:110: warn: import-profile-differs: alias "c"`, `main.ncl:1:156: warn: import-profile-differs: alias "d"`)
}

func entries(t *testing.T, main string) []string {
	t.Helper()
	ds, err := parser.Parse(bundle(map[string]string{"main.ncl": main}), "main.ncl")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range ds {
		got = append(got, d.Code.String()+" → "+d.Entry())
	}
	return got
}

func TestEachDiagnosticLinksToTheRowOrRuleThatRaisedIt(t *testing.T) {
	got := append(entries(t, quiz), entries(t, head+`<body>
<media id="m" src="a.png"><area id="a"><property name="label"/></area></media>
<link><bind role="start" component="m"/></link>
</body></ncl>`)...)
	for _, want := range []string{"value-breaks-rule → media", "duplicate-id → duplicate-id",
		"unexpected-element → area", "missing-attribute → link"} {
		if !slices.Contains(got, want) {
			t.Errorf("want %s among %v", want, got)
		}
	}
}

func TestADiagnosticNoRowOrRuleRaisedLinksToItsCode(t *testing.T) {
	got := entries(t, "<ncl id=\"app\">\n<head/>\n  <body></head>\n</ncl>")
	if want := []string{"xml-malformed → code-xml-malformed"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// ADR nested-ncl-documents: a Nested document is part of the Document graph, and one that embeds itself fails the load.
func TestANestedDocumentIsCheckedAndOneEmbeddingItselfIsPlaced(t *testing.T) {
	nesting := func(src string) string {
		return head + `<head/><body id="b">
<media id="child" src="` + src + `"/></body></ncl>`
	}
	got := parse(t, map[string]string{
		"main.ncl":        nesting("child/inner.ncl"),
		"child/inner.ncl": nesting("../main.ncl"),
	})
	expect(t, got,
		`child/inner.ncl:2:19: error: import-failed: media "child" embeds "../main.ncl": import cycle main.ncl → child/inner.ncl → main.ncl`)
	got = parse(t, map[string]string{"main.ncl": nesting("http://tv/remote.ncl")})
	if slices.ContainsFunc(got, func(g string) bool { return strings.Contains(g, "import-failed") }) {
		t.Errorf("a Nested document outside the bundle is not read, got:\n%s", strings.Join(got, "\n"))
	}
}

// A.3.6 p.118: a port's component is a child of its composition.
func TestParseReportsAReferenceThatNamesNothing(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<head/><body id="b">
<port id="p" component="ghost"/></body></ncl>`})
	expect(t, got, `main.ncl:2:14: warn: port-component: port "p": component "ghost" is no child of body "b"`)
}

// A.3.2.2 p.107: an NCL color refers to CSS2, whose color names ignore case.
func TestAColorNameIgnoresCaseButAnythingElseBreaksTheValueType(t *testing.T) {
	descriptor := func(color string) string {
		return head + `<head><descriptorBase><descriptor id="d" focusBorderColor="` + color + `"/></descriptorBase></head><body/></ncl>`
	}
	for _, color := range []string{"WHITE", "Aqua", "white", "#00Ff00"} {
		if got := parse(t, map[string]string{"main.ncl": descriptor(color)}); len(got) != 0 {
			t.Errorf("focusBorderColor=%q: got %v, want no Diagnostic", color, got)
		}
	}
	for _, color := range []string{"orange", "transparent", " red", "#FF00"} {
		expect(t, parse(t, map[string]string{"main.ncl": descriptor(color)}),
			`main.ncl:1:108: error: value-breaks-rule: focusBorderColor of <descriptor>: "`+color+`" is not a color name or #rrggbb`)
	}
}

func linking(connector, link string) string {
	return head + `
<head><connectorBase>` + connector + `</connectorBase></head>
<body id="b">
<media id="a" src="a.png"><property name="p"/></media>
<media id="c" src="c.png"/>
` + link + `
</body></ncl>`
}

// A.3.9 p.131: a role's min and max bound its binds, and both are 1 when not written.
func TestALinkBindingARoleTooFewOrTooManyTimesIsPlacedOnTheLink(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": linking(`
<causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start" min="2" max="unbounded"/></causalConnector>`, `
<link id="l" xconnector="onEndStart"><bind role="onEnd" component="a"/><bind role="onEnd" component="c"/><bind role="start" component="c"/></link>`)})
	expect(t, got,
		`main.ncl:8:1: error: bind-count: link "l": role "onEnd" of connector "onEndStart" has 2 binds, at most 1`,
		`main.ncl:8:1: error: bind-count: link "l": role "start" of connector "onEndStart" has 1 bind, at least 2`)
}

// A.3.8 p.124: a linkParam's or bindParam's name references a connector parameter.
func TestAParamTheConnectorLacksIsPlacedOnItsName(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": linking(`
<causalConnector id="onEndStart"><connectorParam name="wait"/><simpleCondition role="onEnd" delay="$wait"/><simpleAction role="start"/></causalConnector>`, `
<link id="l" xconnector="onEndStart"><linkParam name="wait" value="1s"/><linkParam name="pause" value="2s"/>
<bind role="onEnd" component="a"/><bind role="start" component="c"><bindParam name="speed" value="2"/></bind></link>`)})
	expect(t, got,
		`main.ncl:8:84: error: param-not-in-connector: link "l": linkParam "pause" is not a parameter of connector "onEndStart"`,
		`main.ncl:9:79: error: param-not-in-connector: link "l": bindParam "speed" is not a parameter of connector "onEndStart"`)
}

// A.3.9 p.134: an attribute written $name takes its value from a bindParam or linkParam.
func TestAParameterNoParamSuppliesIsWarnedOnTheLink(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": linking(`
<causalConnector id="onEndStart"><connectorParam name="wait"/><simpleCondition role="onEnd"/><simpleAction role="start" delay="$wait"/></causalConnector>`, `
<link id="l" xconnector="onEndStart"><bind role="onEnd" component="a"/><bind role="start" component="c"/></link>`)})
	expect(t, got, `main.ncl:8:1: warn: param-unsupplied: link "l": parameter $wait in delay of <simpleAction role="start"> has no value for the bind of "c"`)
}

func TestAParameterABindParamSuppliesIsNotWarned(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": linking(`
<causalConnector id="onEndStart"><connectorParam name="wait"/><simpleCondition role="onEnd"/><simpleAction role="start" delay="$wait"/></causalConnector>`, `
<link id="l" xconnector="onEndStart"><bind role="onEnd" component="a"/><bind role="start" component="c"><bindParam name="wait" value="1s"/></bind></link>`)})
	if len(got) > 0 {
		t.Errorf("want nothing, got:\n%s", strings.Join(got, "\n"))
	}
}

// A.4.5 p.188: an NCLua media's src is Lua code the Parser reads through its source, like any document.
func TestAnNCLuaScriptThatDoesNotParseIsWarnedOnItsSrc(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<body>
<media id="game" src="game.lua"/><media id="fine" src="fine.lua"/><media id="gone" src="gone.lua"/>
</body></ncl>`, "game.lua": "function (", "fine.lua": "x = 1"})
	expect(t, got, `main.ncl:2:18: warn: lua-syntax: media "game": Lua syntax error in src "game.lua"`)
	if len(got) != 1 {
		t.Errorf("want only game.lua warned, got:\n%s", strings.Join(got, "\n"))
	}
}

const library = `<ncl id="lib" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head><connectorBase><causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector></connectorBase></head>
<body id="lb"><media id="a" src="a.mp4"/><media id="game" src="game.lua"/>
<link xconnector="onEndStart"><bind role="onEnd" component="a"/><bind role="begin" component="a"/></link>
</body></ncl>`

// A.3.12 p.138: an imported document is a document of its own, so its body is checked though nothing reuses it.
func TestAnImportedDocumentsOwnBodyIsCheckedThoughNothingReusesIt(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": importing(`<importNCL alias="lib" documentURI="sub/lib.ncl"/>`),
		"sub/lib.ncl": library, "sub/game.lua": "function ("})
	expect(t, got,
		`sub/lib.ncl:4:71: error: bind-role: role "begin" is not in connector "onEndStart"`,
		`sub/lib.ncl:3:59: warn: lua-syntax: media "game": Lua syntax error in src "sub/game.lua"`)
}

func valued(head, body string) string {
	return `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>` + head + `</head>
<body id="b">` + body + `</body></ncl>`
}

// A.3.4 p.109: a region's left, top, width, height and zIndex follow their W3C meanings, used or not.
func TestARegionValueBreakingItsRuleIsPlacedThoughNothingUsesTheRegion(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": valued(`<regionBase><region id="r" width="lots" zIndex="top"/></regionBase>`, ``)})
	expect(t, got,
		`main.ncl:2:34: error: value-breaks-rule: width of <region> breaks its rule`,
		`main.ncl:2:47: error: value-breaks-rule: zIndex of <region> breaks its rule`)
}

// A.3.7 p.121: a descriptorParam sets a property of the media its descriptor presents.
func TestADescriptorValueBreakingItsRuleIsPlacedThoughNothingUsesTheDescriptor(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": valued(`<descriptorBase><descriptor id="d" focusBorderTransparency="clear">
<descriptorParam name="soundLevel" value="loud"/></descriptor></descriptorBase>`, ``)})
	expect(t, got,
		`main.ncl:2:42: error: value-breaks-rule: focusBorderTransparency of <descriptor> breaks its rule`,
		`main.ncl:3:36: error: value-breaks-rule: soundLevel of <descriptorParam> breaks the media rule`)
}

// A.3.6 p.118: a property's value is one its name allows.
func TestAMediaPropertyValueBreakingItsRuleIsPlacedOnTheValue(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": valued(``, `<media id="m" src="a.png"><property name="transparency" value="half"/></media>`)})
	expect(t, got, `main.ncl:3:70: error: value-breaks-rule: transparency of <property> breaks its rule`)
}

// A.3.12 p.137: an alias is unique within its document, as an id is.
func TestAnAliasUsedTwiceOrAsAnIDIsPlacedOnItsSecondUse(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<head><importedDocumentBase>
<importNCL alias="lib" documentURI="a.ncl"/><importNCL alias="lib" documentURI="b.ncl"/><importNCL alias="v" documentURI="a.ncl"/>
</importedDocumentBase></head><body id="b"><media id="v" src="v.mp4"/></body></ncl>`,
		"a.ncl": head + `<body/></ncl>`, "b.ncl": head + `<body/></ncl>`})
	expect(t, got,
		`main.ncl:2:56: error: duplicate-id: id "lib" is already used at line 2`,
		`main.ncl:3:51: error: duplicate-id: id "v" is already used at line 2`)
}

// A.3.12 p.138: a reference names a declared element, or one an alias imports.
func TestAReferenceToNoDescriptorRuleTransitionOrUserIsPlaced(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<head>
<descriptorBase><descriptor id="d" transIn="fade;wipe"/></descriptorBase>
<connectorBase><causalConnector id="c"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector></connectorBase>
</head><body id="b"><media id="v" src="v.mp4" user="u#viewer"/>
<switch id="s"><bindRule rule="rEn" constituent="w"/><media id="w" src="w.mp4"/></switch>
<link xconnector="c"><bind role="onBegin" component="v"/><bind role="start" component="v" descriptor="dNone"/></link>
</body></ncl>`})
	expect(t, got,
		`main.ncl:2:36: error: undefined-reference: descriptor "d": no transition "fade" is declared`,
		`main.ncl:2:36: error: undefined-reference: descriptor "d": no transition "wipe" is declared`,
		`main.ncl:4:47: error: undefined-reference: media "v": no <importNCL> or <importBase> declares alias "u"`,
		`main.ncl:5:26: error: undefined-reference: bindRule: no rule "rEn" is declared`,
		`main.ncl:6:91: error: undefined-reference: bind "start": no descriptor "dNone" is declared`)
}

// A.3.6 p.120: a mapping defines a path from the switchPort to one component, so a second one to it is unused.
func TestASwitchPortMappingAComponentTwiceIsWarnedOnTheSecond(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<body id="b">
<switch id="s"><switchPort id="sp"><mapping component="w"/><mapping component="w"/></switchPort><media id="w" src="w.mp4"/></switch>
</body></ncl>`})
	expect(t, got, `main.ncl:2:69: warn: repeated-mapping: switchPort "sp" maps component "w" more than once; only its first mapping is used`)
}

// ADR editing: an edit checks the whole result as the load does, so a descriptor an effect names follows the effect's rule there too.
func TestAnEditChecksADescriptorByTheElementsNamingIt(t *testing.T) {
	src := bundle(map[string]string{"main.ncl": head + `<head><descriptorBase>
<descriptor id="d"><descriptorParam name="location" value="left:top:front"/></descriptor>
</descriptorBase></head>
<body id="b"><effect id="wind" type="WindType" descriptor="d"/></body></ncl>`})
	if ds, err := parser.Parse(src, "main.ncl"); err != nil || len(errorsIn(ds)) > 0 {
		t.Fatalf("the load: %v %v, want no error", err, errorsIn(ds))
	}
	g, _, err := parser.Read(src, "main.ncl")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := parser.EditTree(g, nil, func(_, _ *parser.Element) error { return nil }); err != nil {
		t.Errorf("an edit changing nothing: %v, want it accepted", err)
	}
}

// The body's id is the first level of every node topic (wire-contract.md §Conventions; A.3.3 p.107).
func TestABodyIDNamedLikeADocumentTopicIsWarned(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<body id="nodes"><media id="m" src="a.png"/></body></ncl>`})
	expect(t, got, `main.ncl:1:73: warn: body-id-clash: body id "nodes" is the name of the document's nodes topic`)
	bodiless := parse(t, map[string]string{"main.ncl": `<ncl id="head" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body/></ncl>`})
	expect(t, bodiless, `main.ncl:1:6: warn: body-id-clash: ncl id "head" is the name of the document's head topic`)
}

// focus is the leaf of a node's Focus flag (wire-contract.md §Focus).
func TestAChildOrInterfaceNamedFocusIsWarned(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": head + `<body>
<context id="menu"><media id="focus" src="a.png"><property name="focus"/></media></context>
</body></ncl>`})
	expect(t, got,
		`main.ncl:2:27: warn: named-focus: media "focus" shares its parent's focus topic level`,
		`main.ncl:2:60: warn: named-focus: property "focus" shares its parent's focus topic level`)
}

// A.3.9 p.128, p.132: a role that is not a reserved value needs its eventType and its transition or actionType.
func TestARoleThatIsNoReservedValueAndWritesNoEventIsPlacedOnTheRole(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": linking(`
<causalConnector id="k"><simpleCondition role="onBeginn"/><simpleAction role="show"/></causalConnector>`, `
<link id="l" xconnector="k"><bind role="onBeginn" component="a"/><bind role="show" component="c"/></link>`)})
	expect(t, got,
		`main.ncl:3:42: error: role-needs-event: role "onBeginn" is no reserved value, so its <simpleCondition> needs eventType and transition`,
		`main.ncl:3:73: error: role-needs-event: role "show" is no reserved value, so its <simpleAction> needs eventType and actionType`)
}

// A.3.18 p.149: Table A.29 reserves roles the Engine does not yet support, so a document using one still loads.
func TestAReservedRoleTheEngineLacksIsWarnedAndLoads(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": linking(`
<causalConnector id="k"><simpleCondition role="onBeginTouch"/><simpleAction role="start"/></causalConnector>`, `
<link id="l" xconnector="k"><bind role="onBeginTouch" component="a"/><bind role="start" component="c"/></link>`)})
	expect(t, got, `main.ncl:3:42: warn: role-unsupported: role "onBeginTouch" is not supported yet, so its links never fire`)
	if errs := slices.DeleteFunc(got, func(g string) bool { return !strings.Contains(g, ": error: ") }); len(errs) > 0 {
		t.Errorf("want no error, got:\n%s", strings.Join(errs, "\n"))
	}
}

// A.3.9 p.129, p.132: a transition and an actionType each take one of five values.
func TestAnActionTypeOrTransitionOutsideItsValuesBreaksItsValueType(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": linking(`
<causalConnector id="k"><simpleCondition role="when" eventType="presentation" transition="begins"/><simpleAction role="show" eventType="presentation" actionType="set"/></causalConnector>`, `
<link id="l" xconnector="k"><bind role="when" component="a"/><bind role="show" component="c"/></link>`)})
	expect(t, got,
		`main.ncl:3:79: error: value-breaks-rule: transition of <simpleCondition>: "begins" is not one of starts, stops, aborts, pauses, resumes`,
		`main.ncl:3:151: error: value-breaks-rule: actionType of <simpleAction>: "set" is not one of start, stop, abort, pause, resume`)
}

// A.3.9 p.134: an attribute written $name takes its value from a bindParam or linkParam, so the rules cannot judge it.
func TestARoleWritingItsEventAsAParameterRaisesNothing(t *testing.T) {
	got := parse(t, map[string]string{"main.ncl": linking(`
<causalConnector id="k"><connectorParam name="act"/><simpleCondition role="onBegin"/><simpleAction role="show" eventType="presentation" actionType="$act"/></causalConnector>`, `
<link id="l" xconnector="k"><linkParam name="act" value="start"/><bind role="onBegin" component="a"/><bind role="show" component="c"/></link>`)})
	if len(got) > 0 {
		t.Errorf("want nothing, got:\n%s", strings.Join(got, "\n"))
	}
}
