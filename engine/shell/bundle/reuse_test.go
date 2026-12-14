package bundle_test

import (
	"fmt"
	"ncl4/engine/shell/bundle"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/ncl/diagnostic"
)

func reuseValidation(t *testing.T, body string) ([]string, error) {
	t.Helper()
	return reuseValidationWithHead(t, `<head/>`, body)
}

func reuseValidationWithHead(t *testing.T, head, body string) ([]string, error) {
	t.Helper()
	doc := `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  ` + head + `
  <body id="main">
    <port id="entry" component="video"/>
    <media id="video" src="video.mp4"/>` + body + `
  </body>
</ncl>`
	result, err := bundle.Load(bundle.Memory{bundle.MainDocument: doc, "other.ncl": nestedDocument}, "")
	if result == nil {
		t.Fatalf("load failed: %v", err)
	}
	return warningMessages(result.Warnings), err
}

const nestedDocument = `<ncl id="other" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/><body id="b"/></ncl>`

func expectError(t *testing.T, err error, want wanted) {
	t.Helper()
	if errs := validationErrors(t, err); !slices.ContainsFunc(errs, want.matches) {
		t.Errorf("errors = %v, want %s", errs, want)
	}
}

func expectOnlyError(t *testing.T, err error, want wanted) {
	t.Helper()
	if errs := validationErrors(t, err); len(errs) != 1 || !want.matches(errs[0]) {
		t.Errorf("errors = %v, want only %s", errs, want)
	}
}

func (w wanted) String() string { return fmt.Sprintf("%s on %s at %s", w.code, w.subject, w.at) }

func expectReuseError(t *testing.T, body string, want wanted) {
	t.Helper()
	_, err := reuseValidation(t, body)
	expectOnlyError(t, err, want)
}

func referError(element, at string) wanted {
	return wanted{diagnostic.ReuseRefer, element + ".refer", at}
}

func expectReuseClean(t *testing.T, body string) {
	t.Helper()
	warnings, err := reuseValidation(t, body)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(warnings) != 0 {
		t.Errorf("unexpected warnings: %v", warnings)
	}
}

func expectReuseWarnings(t *testing.T, body string, want ...string) {
	t.Helper()
	expectReuseWarningsWithHead(t, `<head/>`, body, want...)
}

func expectReuseWarningsWithHead(t *testing.T, head, body string, want ...string) {
	t.Helper()
	warnings, err := reuseValidationWithHead(t, head, body)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !slices.Equal(warnings, want) {
		t.Errorf("warnings:\n got %q\nwant %q", warnings, want)
	}
}

// A.3.12 p.138: a refer names an element id that will be reused.
func TestReuse_ReferToUndefinedIDWarns(t *testing.T) {
	expectReuseWarnings(t, `<context id="c"><media id="copy" refer="ghost"/></context>`, `media "copy" refers to "ghost", which no <media> defines`)
}

// A.3.12 p.139: a media reuses a media defined in another composition.
func TestReuse_ReferToDefinedMediaInAnotherCompositionPasses(t *testing.T) {
	expectReuseClean(t, `<context id="c"><media id="copy" refer="video"/></context>`)
}

// A.3.12 p.139: a media or switch reuses its own kind, a context a context or body.
func TestReuse_ReferToWrongElementTypeIsError(t *testing.T) {
	cases := []struct {
		name, body string
		want       wanted
	}{
		{"media to context", `<context id="c"/><context id="d"><media id="copy" refer="c"/></context>`, referError("media", "main.ncl:6:90")},
		{"switch to media", `<context id="d"><switch id="copy" refer="video"/></context>`, referError("switch", "main.ncl:6:74")},
		{"context to media", `<context id="d"><context id="copy" refer="video"/></context>`, referError("context", "main.ncl:6:75")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { expectReuseError(t, c.body, c.want) })
	}
}

// A.3.12 p.139: a media or switch reuses its own kind, a context a context or body.
func TestReuse_ReferToElementOfAllowedTypePasses(t *testing.T) {
	cases := []struct{ name, body string }{
		{"switch to switch", `<switch id="s"/><context id="d"><switch id="copy" refer="s"/></context>`},
		{"context to context", `<context id="c"/><context id="d"><context id="copy" refer="c"/></context>`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { expectReuseClean(t, c.body) })
	}
}

// A.3.12 p.138: an element that references another cannot be reused.
func TestReuse_ReferToAReferrerIsError(t *testing.T) {
	expectReuseError(t, `<context id="c"><media id="first" refer="video"/></context>
    <context id="d"><media id="second" refer="first"/></context>`,
		referError("media", "main.ncl:7:40"))
}

// A.3.12 p.139: one node may be represented by several elements in different compositions.
func TestReuse_TwoReferrersOfTheSameElementPass(t *testing.T) {
	expectReuseClean(t, `<context id="c"><media id="first" refer="video"/></context>
    <context id="d"><media id="second" refer="video"/></context>`)
}

// A.3.12 p.139: each element representing one node is declared within a different composition.
func TestReuse_ReferToASiblingIsError(t *testing.T) {
	cases := []struct {
		name, body string
		want       wanted
	}{
		{"body", `<media id="copy" refer="video"/>`, referError("media", "main.ncl:6:57")},
		{"context", `<context id="c"><media id="m" src="m.mp4"/><media id="copy" refer="m"/></context>`, referError("media", "main.ncl:6:100")},
		{"switch", `<switch id="s"><context id="a"/><context id="copy" refer="a"/></switch>`, referError("context", "main.ncl:6:91")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { expectReuseError(t, c.body, c.want) })
	}
}

// A.3.12 p.139: each element representing one node is declared within a different composition.
func TestReuse_ReferToANestedCompositionsElementPasses(t *testing.T) {
	expectReuseClean(t, `<context id="c"><media id="m" src="m.mp4"/><context id="inner"><media id="copy" refer="m"/></context></context>`)
}

// A.3.12 p.139: instance is new, instSame or gradSame.
func TestReuse_UnknownInstanceIsError(t *testing.T) {
	expectReuseError(t, `<context id="c"><media id="copy" refer="video" instance="same"/></context>`,
		wanted{diagnostic.ValueBreaksRule, "media.instance", "main.ncl:6:87"})
}

// A.3.12 p.139: instance is new, instSame or gradSame.
func TestReuse_KnownInstancesPass(t *testing.T) {
	for _, instance := range []string{"new", "instSame", "gradSame"} {
		t.Run(instance, func(t *testing.T) {
			expectReuseClean(t, `<context id="c"><media id="copy" refer="video" instance="`+instance+`"/></context>`)
		})
	}
}

// A.3.12 p.139: the referenced element is any defined in the body, before or after.
func TestReuse_ForwardReferPasses(t *testing.T) {
	expectReuseClean(t, `<context id="c"><media id="copy" refer="later"/></context>
    <context id="d"><media id="later" src="later.mp4"/></context>`)
}

// A.3.12 p.139: a node is represented by only one element within a composition.
func TestReuse_TwoReferrersOfTheSameElementInOneCompositionIsError(t *testing.T) {
	expectReuseError(t, `<context id="c"><media id="first" refer="video"/><media id="second" refer="video"/></context>`,
		referError("media", "main.ncl:6:108"))
}

// A.3.12 p.138: an element that references another cannot be reused, itself included.
func TestReuse_ReferToItselfIsError(t *testing.T) {
	expectReuseError(t, `<context id="c"><media id="copy" refer="copy"/></context>`,
		referError("media", "main.ncl:6:73"))
}

// A.3.12 p.138: an imported element is named alias#id.
func TestReuse_ReferWithEmptyAliasIsError(t *testing.T) {
	_, err := reuseValidation(t, `<context id="c"><media id="copy" refer="#video"/></context>`)
	expectError(t, err, wanted{diagnostic.ValueBreaksRule, "media.refer", "main.ncl:6:73"})
}

// A.3.12 p.139: a Referrer is the same node as its Referent, so a composition cannot contain itself.
func TestReuse_ReferToAnAncestorIsError(t *testing.T) {
	cases := []struct {
		name, body string
		want       wanted
	}{
		{"body", `<context id="c"><context id="copy" refer="main"/></context>`, referError("context", "main.ncl:6:75")},
		{"context", `<context id="b"><context id="a"><context id="copy" refer="b"/></context></context>`, referError("context", "main.ncl:6:91")},
		{"switch", `<switch id="s"><switch id="inner"><switch id="copy" refer="s"/></switch></switch>`, referError("switch", "main.ncl:6:92")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { expectReuseError(t, c.body, c.want) })
	}
}

// A.3.5 p.117: a media of type application/x-ginga-NCL has no instance or refer.
func TestReuse_NCLMediaWithReferOrInstanceIsError(t *testing.T) {
	cases := []struct {
		name, body string
		want       wanted
	}{
		{"refer", `<context id="c"><media id="doc" type="application/x-ginga-NCL" refer="video"/></context>`, referError("media", "main.ncl:6:103")},
		{"refer, alias type", `<context id="c"><media id="doc" type="application/x-ncl-NCL" refer="video"/></context>`, referError("media", "main.ncl:6:101")},
		{"instance", `<media id="doc" src="other.ncl" instance="new"/>`, wanted{diagnostic.ReuseRefer, "media.instance", "main.ncl:6:72"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { expectReuseError(t, c.body, c.want) })
	}
}

// A.3.5 p.117: a media of type application/x-ginga-NCL has no instance or refer.
func TestReuse_NCLMediaWithoutReferOrInstancePasses(t *testing.T) {
	expectReuseClean(t, `<media id="doc" src="other.ncl"/>`)
}

// A.3.12 p.139: a Referrer's own attributes are ignored, but for id and instance.
func TestReuse_MediaReferrerAttributesWarn(t *testing.T) {
	expectReuseWarnings(t, `<context id="c"><media id="copy" refer="video" src="other.mp4" type="video/mp4" user="u1"/></context>`,
		`media "copy" refers to "video"; its src "other.mp4" is ignored (A.3.12)`,
		`media "copy" refers to "video"; its type "video/mp4" is ignored (A.3.12)`,
		`media "copy" refers to "video"; its user "u1" is ignored (A.3.12)`)
}

// A.3.12 p.139: a Referrer's own attributes are ignored, but for id and instance.
func TestReuse_MediaReferrerDescriptorWarnsTowardABindDescriptor(t *testing.T) {
	expectReuseWarningsWithHead(t, `<head><descriptorBase><descriptor id="d1"/></descriptorBase></head>`,
		`<context id="c"><media id="copy" refer="video" descriptor="d1"/></context>`,
		`media "copy" refers to "video"; its descriptor "d1" is ignored (A.3.12); give the descriptor on the <bind> that starts it instead (A.4.2.1)`)
}

// A.3.12 p.139: a Referrer's own children are ignored, but for a media's new areas and properties.
func TestReuse_ContextReferrerChildrenWarn(t *testing.T) {
	expectReuseWarnings(t, `<context id="c"><media id="m" src="m.mp4"/></context>
    <context id="outer"><context id="copy" refer="c">
      <port id="p" component="extra"/>
      <property name="volume"/>
      <media id="extra" src="extra.mp4"/>
      <context id="inner"/>
      <switch id="sw"/>
      <meta name="author" content="me"/>
    </context></context>`,
		`context "copy" refers to "c"; its <port> "p" is ignored (A.3.12)`,
		`context "copy" refers to "c"; its <property> "volume" is ignored (A.3.12)`,
		`context "copy" refers to "c"; its <media> "extra" is ignored (A.3.12)`,
		`context "copy" refers to "c"; its <context> "inner" is ignored (A.3.12)`,
		`context "copy" refers to "c"; its <switch> "sw" is ignored (A.3.12)`,
		`context "copy" refers to "c"; its <meta> "author" is ignored (A.3.12)`)
}

// A.3.12 p.139: a Referrer's own children are ignored, but for a media's new areas and properties.
func TestReuse_SwitchReferrerChildrenWarn(t *testing.T) {
	expectReuseWarningsWithHead(t, `<head><ruleBase><rule id="r" var="x" comparator="eq" value="1"/></ruleBase></head>`,
		`<switch id="s"><media id="a" src="a.mp4"/></switch>
    <context id="outer"><switch id="copy" refer="s">
      <defaultComponent component="b"/>
      <bindRule constituent="b" rule="r"/>
      <media id="b" src="b.mp4"/>
    </switch></context>`,
		`switch "copy" refers to "s"; its <defaultComponent> "b" is ignored (A.3.12)`,
		`switch "copy" refers to "s"; its <bindRule> "b" is ignored (A.3.12)`,
		`switch "copy" refers to "s"; its <media> "b" is ignored (A.3.12)`)
}

// A.3.12 p.139: a media Referrer may add areas, properties and instance.
func TestReuse_MediaReferrerNewAreasPropertiesAndInstancePass(t *testing.T) {
	expectReuseClean(t, `<context id="c"><media id="lib" src="lib.mp4"><area id="a1" begin="1s"/><property name="top"/></media></context>
    <context id="d"><media id="copy" refer="lib" instance="instSame"><area id="a2" begin="2s"/><property name="left"/></media></context>`)
}

// A.3.12 p.139: a new property named like the Referent's is ignored.
func TestReuse_MediaReferrerRepeatedPropertyWarns(t *testing.T) {
	expectReuseWarnings(t, `<context id="c"><media id="lib" src="lib.mp4"><property name="top"/></media></context>
    <context id="d"><media id="copy" refer="lib"><property name="top" value="10%"/><property name="left"/></media></context>`,
		`media "copy" refers to "lib"; its <property> "top" is ignored (A.3.12); "lib" already declares one`)
}

// A.3.12 p.138: a refer naming nothing reuses nothing, so nothing of it is ignored.
func TestReuse_BrokenReferWarnsNothingIgnored(t *testing.T) {
	expectReuseWarnings(t, `<context id="c"><media id="copy" refer="ghost" src="own.mp4"/></context>`, `media "copy" refers to "ghost", which no <media> defines`)
}

const menuDocument = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="menu" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="r1" width="10%" height="10%"/></regionBase>
    <descriptorBase><descriptor id="d1" region="r1"/></descriptorBase>
  </head>
  <body id="menuBody">
    <media id="icon" src="img/icon.png" descriptor="d1"><property name="top"/></media>
    <media id="remote" src="http://example.com/a.png"/>
    <context id="panel">
      <media id="label" src="../label.txt"/>
      <media id="chained" refer="icon"/>
    </context>
    <switch id="pick"><media id="a" src="a.png"/></switch>
  </body>
</ncl>`

const anonymousDocument = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="anon" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head/>
  <body><media id="m" src="m.png"/></body>
</ncl>`

func importingDocument(body string, imports ...string) string {
	var base string
	for _, pair := range imports {
		alias, uri, _ := strings.Cut(pair, "=")
		base += fmt.Sprintf(`<importNCL alias=%q documentURI=%q/>`, alias, uri)
	}
	return `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head><importedDocumentBase>` + base + `</importedDocumentBase></head>
  <body id="main">
    <port id="entry" component="video"/>
    <media id="video" src="video.mp4"/>` + body + `
  </body>
</ncl>`
}

func loadImporting(t *testing.T, body string, imports ...string) (*bundle.Result, error) {
	t.Helper()
	if len(imports) == 0 {
		imports = []string{"x=menu/menu.ncl", "a=anon.ncl"}
	}
	result, err := bundle.Load(bundle.Memory{
		bundle.MainDocument: importingDocument(body, imports...),
		"menu/menu.ncl":     menuDocument,
		"anon.ncl":          anonymousDocument,
	}, "")
	if result == nil {
		t.Fatalf("load failed: %v", err)
	}
	return result, err
}

// A.3.12 p.139: a refer may name a media, context, switch or body of an imported document.
func TestImportedReuse_EachReusableNodePasses(t *testing.T) {
	result, err := loadImporting(t, `<context id="c">
      <media id="icon" refer="x#icon"/>
      <context id="panel" refer="x#panel"/>
      <switch id="pick" refer="x#pick"/>
      <context id="whole" refer="x#menuBody"/>
    </context>`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", result.Warnings)
	}
}

// A.3.12 pp.138–139: an imported refer names a reusable element through an importNCL alias.
func TestImportedReuse_UnresolvedReferIsError(t *testing.T) {
	cases := map[string]struct {
		body string
		want wanted
	}{
		"unknown alias": {`<context id="c"><media id="copy" refer="y#icon"/></context>`,
			wanted{diagnostic.ReuseRefer, "media.refer", "main.ncl:6:73"}},
		"unknown id": {`<context id="c"><media id="copy" refer="x#ghost"/></context>`,
			wanted{diagnostic.ReuseRefer, "media.refer", "main.ncl:6:73"}},
		"wrong kind": {`<context id="c"><media id="copy" refer="x#panel"/></context>`,
			wanted{diagnostic.ReuseRefer, "media.refer", "main.ncl:6:73"}},
		"a referrer": {`<context id="c"><media id="copy" refer="x#chained"/></context>`,
			wanted{diagnostic.ReuseRefer, "media.refer", "main.ncl:6:73"}},
		"a body without an id": {`<context id="c"><context id="copy" refer="a#anon"/></context>`,
			wanted{diagnostic.ReuseRefer, "context.refer", "main.ncl:6:75"}},
		"the same element twice in one composition": {
			`<context id="c"><media id="first" refer="x#icon"/><media id="second" refer="again#icon"/></context>`,
			wanted{diagnostic.ReuseRefer, "media.refer", "main.ncl:6:109"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			result, err := loadImporting(t, c.body, "x=menu/menu.ncl", "again=./menu/menu.ncl", "a=anon.ncl")
			if name == "unknown alias" || name == "unknown id" || name == "a body without an id" {
				if err != nil {
					t.Fatal(err)
				}
				c.want.code = diagnostic.VoidRefer
				if !reports(result.Warnings, c.want) {
					t.Errorf("warnings = %v, want %v", result.Warnings, c.want)
				}
			} else {
				expectError(t, err, c.want)
			}
		})
	}
}

// A broken import is reported once, at the import.
func TestImportedReuse_ReferThroughABrokenImportAddsNoError(t *testing.T) {
	_, err := loadImporting(t, `<context id="c"><media id="copy" refer="gone#icon"/></context>`, "gone=absent.ncl")
	if err == nil || strings.Contains(err.Error(), "gone#icon") {
		t.Errorf("got %v, want only the broken import's error", err)
	}
}

// A.3.12 p.139: a Referrer's own attributes and repeated properties are ignored.
func TestImportedReuse_IgnoredDeclarationsWarn(t *testing.T) {
	result, err := loadImporting(t, `<context id="c"><media id="copy" refer="x#icon" src="own.png"><property name="top"/></media></context>`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{
		`media "copy" refers to "x#icon"; its src "own.png" is ignored (A.3.12)`,
		`media "copy" refers to "x#icon"; its <property> "top" is ignored (A.3.12); "icon" already declares one`,
	}
	if !slices.Equal(warningMessages(result.Warnings), want) {
		t.Errorf("warnings:\n got %q\nwant %q", result.Warnings, want)
	}
}
