package bind_test

import (
	"slices"
	"strings"
	"testing"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser/bind"
	"ncl4/engine/ncl/parser/syntax"
)

func bound(t *testing.T, text string) (*document.Document, []string) {
	t.Helper()
	root, ds := syntax.Read("main.ncl", []byte(text))
	if root == nil {
		t.Fatalf("the document does not read: %v", ds)
	}
	doc, ds := bind.Bind(&bind.Document{Path: "main.ncl", Root: root})
	var lines []string
	for _, d := range ds {
		lines = append(lines, d.Source+": "+d.Code.String()+": "+d.Message)
	}
	return doc, lines
}

const quiz = `<ncl id="quiz" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="b">
    <port id="pIntro" component="intro"/>
    <media id="intro" src="intro.mp4"/>
    <context id="quiz">
      <port id="pQuestion" component="question"/>
      <media id="question" src="question.png"><property name="top" value="10%"/></media>
    </context>
    <link id="next" xconnector="onEndStart">
      <bind role="onEnd" component="intro"/>
      <bind role="start" component="quiz" interface="pQuestion"/>
    </link>
    <link id="again" xconnector="onEndStart">
      <bind role="onEnd" component="intro"/>
      <bind role="start" component="intro"/>
    </link>
  </body>
</ncl>`

// A.3.8 p.124: a link's xconnector names a connector, and each bind a component of the link's composition.
func TestEveryReferenceBecomesAPointerToWhatItNames(t *testing.T) {
	doc, ds := bound(t, quiz)
	if len(ds) > 0 {
		t.Fatalf("want no Diagnostics, got:\n%s", strings.Join(ds, "\n"))
	}
	body := doc.Body
	if got := body.Ports[0].Target; got != body.Children[0] || got.Path != "intro" {
		t.Errorf("port pIntro targets %+v, want the media intro", got)
	}
	quiz := body.Children[1]
	if inner := quiz.Ports[0]; inner.Target != quiz.Children[0] || inner.Target.Path != "quiz/question" {
		t.Errorf("port pQuestion targets %+v, want quiz/question", inner.Target)
	}
	if len(body.Links) != 2 || body.Links[0].Connector != body.Links[1].Connector || body.Links[0].Connector.ID != "onEndStart" {
		t.Errorf("both links should point to the one connector onEndStart, got %+v", body.Links)
	}
}

// A.3.8 p.124: a bind names a component that is a child of the link's composition.
func TestABindNamingNothingIsPlacedAndTheRestStillBinds(t *testing.T) {
	doc, ds := bound(t, strings.Replace(quiz, `<bind role="start" component="intro"/>`, `<bind role="start" component="outro"/>`, 1))
	want := `main.ncl:23:26: ` + diagnostic.BindComponent.String() + `: bind "start": component "outro" is no child of body "b"`
	if len(ds) != 1 || ds[0] != want {
		t.Errorf("Diagnostics:\n%s\nwant:\n%s", strings.Join(ds, "\n"), want)
	}
	if links := doc.Body.Links; len(links) != 2 || links[0].ID != "next" || links[1].ID != "again" || !links[1].Binds[1].Void {
		t.Errorf("want both links kept and again at Void, got %+v", links)
	}
}

// A.3.6 p.118: a port's interface is an interface of its component.
func TestAPortToAnUndeclaredInterfaceIsPlacedAndKeptAtVoid(t *testing.T) {
	doc, ds := bound(t, strings.Replace(quiz, `<port id="pIntro" component="intro"/>`, `<port id="pIntro" component="intro" interface="chorus"/>`, 1))
	if want := `main.ncl:11:41: port-interface: media "intro" declares no interface "chorus"`; len(ds) != 1 || ds[0] != want {
		t.Errorf("Diagnostics:\n%s\nwant:\n%s", strings.Join(ds, "\n"), want)
	}
	if len(doc.Body.Ports) != 1 {
		t.Errorf("want the port kept at Void, got %+v", doc.Body.Ports)
	}
}

// boundGraph takes imports as a map, so a test can leave an alias unread as a failed import.
func boundGraph(t *testing.T, files map[string]string, imports map[string]map[string]string) (*document.Document, []string) {
	t.Helper()
	docs := map[string]*bind.Document{}
	for path, text := range files {
		root, ds := syntax.Read(path, []byte(text))
		if root == nil {
			t.Fatalf("%s does not read: %v", path, ds)
		}
		docs[path] = &bind.Document{Path: path, Root: root, Imports: map[string]*bind.Document{}}
	}
	for path, aliases := range imports {
		for alias, imported := range aliases {
			docs[path].Imports[alias] = docs[imported]
		}
	}
	doc, ds := bind.Bind(docs["main.ncl"])
	var lines []string
	for _, d := range ds {
		lines = append(lines, d.Source+": "+d.Code.String()+": "+d.Message)
	}
	return doc, lines
}

const library = `<ncl id="library" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="systemScreen(1)">
      <region id="screen" width="100%">
        <region id="corner" width="20%"/>
      </region>
    </regionBase>
    <ruleBase>
      <rule id="pt" var="system.language" comparator="eq" value="pt"/>
    </ruleBase>
    <descriptorBase>
      <descriptor id="dCorner" region="corner"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="lb">
    <media id="logo" src="../img/logo.png"/>
  </body>
</ncl>`

const withLibrary = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <importedDocumentBase>
      <importNCL alias="lib" documentURI="lib/library.ncl"/>
    </importedDocumentBase>
    <ruleBase>
      <importBase alias="rules" documentURI="lib/library.ncl"/>
    </ruleBase>
  </head>
  <body id="b">
    <port id="p" component="logo"/>
    <media id="logo" refer="lib#logo"/>
    <media id="hint" src="hint.png" descriptor="lib#dCorner"/>
    <switch id="lang">
      <bindRule constituent="hint2" rule="rules#pt"/>
      <media id="hint2" src="hint.png"/>
    </switch>
    <link xconnector="lib#onBeginStart">
      <bind role="onBegin" component="logo"/>
      <bind role="start" component="hint"/>
    </link>
  </body>
</ncl>`

// A.3.12 pp.138–139: alias#id names what the aliased document declares, and a Referrer reuses an element of it.
func TestAReferenceThroughAnAliasBindsToTheImportedElement(t *testing.T) {
	doc, ds := boundGraph(t, map[string]string{"main.ncl": withLibrary, "lib/library.ncl": library},
		map[string]map[string]string{"main.ncl": {"lib": "lib/library.ncl", "rules": "lib/library.ncl"}})
	if len(ds) > 0 {
		t.Fatalf("want no Diagnostics, got:\n%s", strings.Join(ds, "\n"))
	}
	logo, hint, lang := doc.Body.Children[0], doc.Body.Children[1], doc.Body.Children[2]
	if logo.Media.Src != "img/logo.png" || logo.Media.Referent == nil || logo.Media.Referent.ID != "logo" {
		t.Errorf("logo should reuse lib#logo with its src rebased onto the bundle, got %+v", logo.Media)
	}
	if hint.Media.Region == nil || hint.Media.Region.ID != "corner" || len(hint.Media.RegionAncestors) != 1 ||
		hint.Media.RegionAncestors[0].ID != "screen" || hint.Media.Device != "systemScreen(1)" {
		t.Errorf("hint should be placed in screen/corner on systemScreen(1), got %+v", hint.Media)
	}
	if c := doc.Body.Links[0].Connector; c == nil || c.ID != "onBeginStart" {
		t.Errorf("the link should point to lib's onBeginStart, got %+v", c)
	}
	if br := lang.BindRules; len(br) != 1 || br[0].RuleID != "lib/library.ncl#pt" || doc.Rules[br[0].RuleID] == nil {
		t.Errorf("the bindRule should name the imported rule by its path, got %+v and rules %v", br, doc.Rules)
	}
}

// A.3.7 p.120: a media's descriptor names a descriptor of the descriptorBase.
func TestAMediaWhoseDescriptorNamesNothingIsPlacedAndSkippedWithoutAFollowingFault(t *testing.T) {
	doc, ds := bound(t, strings.Replace(quiz, `<media id="intro" src="intro.mp4"/>`, `<media id="intro" src="intro.mp4" descriptor="dNone"/>`, 1))
	if want := `main.ncl:12:39: undefined-reference: media "intro": no descriptor "dNone" is declared`; len(ds) != 1 || ds[0] != want {
		t.Errorf("Diagnostics:\n%s\nwant:\n%s", strings.Join(ds, "\n"), want)
	}
	if len(doc.Body.Children) != 1 || len(doc.Body.Ports) != 1 || len(doc.Body.Links) != 2 {
		t.Errorf("want intro and what names it skipped, the quiz kept, got children %d, ports %+v, links %+v",
			len(doc.Body.Children), doc.Body.Ports, doc.Body.Links)
	}
}

// A.3.12 p.138: the reader reports an import that fails, so a reference through its alias is not reported again.
func TestAReferenceThroughAFailedImportIsSkippedSilently(t *testing.T) {
	doc, ds := boundGraph(t, map[string]string{"main.ncl": withLibrary}, nil)
	if len(ds) > 0 {
		t.Errorf("want no Diagnostics, got:\n%s", strings.Join(ds, "\n"))
	}
	if len(doc.Body.Ports) != 1 || len(doc.Body.Links) != 0 || len(doc.Body.Children) != 1 || len(doc.Body.Children[0].BindRules) != 1 {
		t.Errorf("want logo, hint and what names them skipped, and the switch kept, got %+v", doc.Body)
	}
}

// A.3.12 p.139: a context Referrer copies its Referent's children, so a copy cannot contain its own Referrer.
func TestAContextReferrerInsideItsOwnReferentIsPlaced(t *testing.T) {
	doc, ds := bound(t, `<ncl id="loop" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head/>
  <body id="b">
    <context id="menu">
      <media id="icon" src="icon.png"/>
      <context id="again" refer="menu"/>
    </context>
  </body>
</ncl>`)
	if want := `main.ncl:6:27: reuse-refer: context "menu/again/again" refers to "menu", a composition that contains it`; len(ds) != 1 || ds[0] != want {
		t.Errorf("Diagnostics:\n%s\nwant:\n%s", strings.Join(ds, "\n"), want)
	}
	again := doc.Body.Children[0].Children[1]
	if again.Path != "menu/again" || len(again.Children) != 1 || again.Children[0].Path != "menu/again/icon" {
		t.Errorf("want menu/again to hold a copy of icon only, got %+v", again.Children)
	}
}

// A.3.10 p.135: a mapping names a member of its switch.
func TestAMappingToANonMemberIsPlacedAndTheOthersKept(t *testing.T) {
	doc, ds := bound(t, `<ncl id="sw" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head/>
  <body id="b">
    <switch id="lang">
      <switchPort id="sp">
        <mapping component="en"/>
        <mapping component="fr"/>
        <mapping component="en"/>
      </switchPort>
      <media id="en" src="en.png"/>
    </switch>
  </body>
</ncl>`)
	want := []string{`main.ncl:7:18: mapping-component: switch "lang": component "fr" is not a member of the switch`,
		`main.ncl:8:18: repeated-mapping: switchPort "sp" maps component "en" more than once; only its first mapping is used`}
	if !slices.Equal(ds, want) {
		t.Errorf("Diagnostics:\n%s\nwant:\n%s", strings.Join(ds, "\n"), strings.Join(want, "\n"))
	}
	if sp := doc.Body.Children[0].SwitchPorts; len(sp) != 1 || len(sp[0].Mappings) != 2 || sp[0].Mappings[0].Member.ID != "en" {
		t.Errorf("want one mapping to en, got %+v", sp)
	}
}

// A.3.5 p.111: a src in an imported document that leaves the App bundle is placed, and what reuses it is skipped.
func TestAnImportedSrcLeavingTheBundleIsPlaced(t *testing.T) {
	doc, ds := boundGraph(t, map[string]string{"main.ncl": withLibrary, "lib/library.ncl": strings.Replace(library, "../img", "../../img", 1)},
		map[string]map[string]string{"main.ncl": {"lib": "lib/library.ncl", "rules": "lib/library.ncl"}})
	if want := `lib/library.ncl:22:22: outside-bundle: media "logo": src "../../img/logo.png": path leaves the App bundle`; len(ds) != 1 || ds[0] != want {
		t.Errorf("Diagnostics:\n%s\nwant:\n%s", strings.Join(ds, "\n"), want)
	}
	if doc.Body.Children[0].ID != "hint" || len(doc.Body.Ports) != 1 {
		t.Errorf("want the Referrer of the outside media skipped with its port, got %+v", doc.Body)
	}
}
