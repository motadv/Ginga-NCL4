package bundle_test

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"ncl4/engine/shell/bundle"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/parser"
)

const (
	mainDTV         = "http://www.ncl.org.br/NCL4.0/MainDTVProfile"
	causalProfile   = "CausalConnectorProfile"
	causalNamespace = "http://www.ncl.org.br/NCL4.0/CausalConnectorProfile"
)

func importing(id string, imports ...string) string {
	var base string
	if len(imports) > 0 {
		base = "<importedDocumentBase>"
		for _, pair := range imports {
			alias, uri, _ := strings.Cut(pair, "=")
			base += fmt.Sprintf(`<importNCL alias=%q documentURI=%q/>`, alias, uri)
		}
		base += "</importedDocumentBase>"
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<ncl id=%q xmlns=%q>
  <head>%s</head>
  <body id="%s_body">
    <port id="%s_entry" component="%s_video"/>
    <media id="%s_video" src="video.mp4"/>
  </body>
</ncl>`, id, mainDTV, base, id, id, id, id)
}

func validationErrors(t *testing.T, err error) parser.Errors {
	t.Helper()
	var errs parser.Errors
	if !errors.As(err, &errs) {
		t.Fatalf("got %v, want validation errors", err)
	}
	return errs
}

// wanted names a Diagnostic by what it decides and the path:line:col the Parser places it at.
type wanted struct {
	code    diagnostic.Code
	subject string
	at      string
}

func (w wanted) matches(d diagnostic.Diagnostic) bool {
	return d.Code == w.code && d.Subject == w.subject && d.Source == w.at
}

func reports(ds []diagnostic.Diagnostic, w wanted) bool { return slices.ContainsFunc(ds, w.matches) }

func mentioning(warnings []string, fragments ...string) (count int) {
	for _, w := range warnings {
		all := true
		for _, f := range fragments {
			all = all && strings.Contains(w, f)
		}
		if all {
			count++
		}
	}
	return count
}

func warningMessages(ws []diagnostic.Diagnostic) []string {
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = w.Message
	}
	return out
}

func anErrorMentions(errs parser.Errors, fragments ...string) bool {
	messages := make([]string, len(errs))
	for i, e := range errs {
		messages[i] = e.String()
	}
	return mentioning(messages, fragments...) > 0
}

func TestLoad_FollowsRelativeImportsTransitively(t *testing.T) {
	result, err := bundle.Load(bundle.Memory{
		"main.ncl":       importing("main", "m=menu/menu.ncl"),
		"menu/menu.ncl":  importing("menu", "p=parts.ncl", "m=../shared.ncl"),
		"menu/parts.ncl": importing("parts"),
		"shared.ncl":     importing("shared"),
	}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	menu := result.Graph.Main().Imports["m"]
	if menu == nil || menu.ID() != "menu" || menu.Path != "menu/menu.ncl" {
		t.Fatalf("alias m = %+v, want menu/menu.ncl", menu)
	}
	if parts := menu.Imports["p"]; parts == nil || parts.ID() != "parts" || parts.Path != "menu/parts.ncl" {
		t.Errorf("menu's alias p = %+v, want menu/parts.ncl beside menu.ncl", parts)
	}
	if shared := menu.Imports["m"]; shared == nil || shared.ID() != "shared" {
		t.Errorf("menu's alias m = %+v, want shared.ncl", shared)
	}
	if _, ok := result.Graph.Main().Imports["p"]; ok || len(result.Graph.Main().Imports) != 1 {
		t.Errorf("main sees aliases %v, want only its own m", result.Graph.Main().Imports)
	}
}

func TestLoad_ReportsABrokenImportWithItsAliasAndURI(t *testing.T) {
	cases := map[string]struct {
		uri  string
		code diagnostic.Code
	}{
		"escaping the bundle": {"../secret.ncl", diagnostic.OutsideBundle},
		"absolute path":       {"/secret.ncl", diagnostic.OutsideBundle},
		"another host":        {"http://example.com/menu.ncl", diagnostic.OutsideBundle},
		"unreadable":          {"absent.ncl", diagnostic.ImportFailed},
		"no documentURI":      {"", diagnostic.OutsideBundle},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			result, err := bundle.Load(bundle.Memory{
				"main.ncl": importing("main", "m="+c.uri),
			}, "")
			want := wanted{c.code, "importNCL.documentURI", "main.ncl:3:52"}
			if errs := validationErrors(t, err); len(errs) != 1 || !want.matches(errs[0]) {
				t.Errorf("errors = %v, want only %v", errs, want)
			}
			if result == nil || result.Graph.Main().Imports["m"] != nil {
				t.Errorf("result = %+v, want the main document without alias m", result)
			}
		})
	}
}

func TestLoad_PlacesAnImportsErrorOnceInItsOwnDocumentWhateverTheRoute(t *testing.T) {
	for name, c := range map[string]struct{ text, at string }{
		"malformed": {"<ncl id=", "invalid.ncl:1:9"},
		"invalid":   {invalidDoc, "invalid.ncl:7:12"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := bundle.Load(bundle.Memory{
				"main.ncl":      importing("main", "a=invalid.ncl", "m=menu/menu.ncl"),
				"menu/menu.ncl": importing("menu", "s=../invalid.ncl"),
				"invalid.ncl":   c.text,
			}, "")
			if errs := validationErrors(t, err); len(errs) != 1 || errs[0].Source != c.at {
				t.Errorf("errors = %v, want one at %s", errs, c.at)
			}
		})
	}
}

func TestLoad_ReportsAnImportCycleWithItsChain(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{
		"main.ncl":      importing("main", "m=menu/menu.ncl"),
		"menu/menu.ncl": importing("menu", "back=../main.ncl"),
	}, "")
	if errs := validationErrors(t, err); !anErrorMentions(errs, "main.ncl → menu/menu.ncl → main.ncl") {
		t.Errorf("errors = %v, want one naming the chain main.ncl → menu/menu.ncl → main.ncl", errs)
	}

	_, err = bundle.Load(bundle.Memory{"main.ncl": importing("main", "self=main.ncl")}, "")
	if errs := validationErrors(t, err); !anErrorMentions(errs, "main.ncl → main.ncl") {
		t.Errorf("errors = %v, want one naming the chain main.ncl → main.ncl", errs)
	}
}

func TestLoad_ReadsEachDocumentOnceWhateverTheAliasOrRoute(t *testing.T) {
	result, err := bundle.Load(bundle.Memory{
		"main.ncl":      importing("main", "a=shared.ncl", "b=./shared.ncl", "m=menu/menu.ncl"),
		"menu/menu.ncl": importing("menu", "s=../shared.ncl"),
		"shared.ncl":    importing("shared"),
	}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	a, b, viaMenu := result.Graph.Main().Imports["a"], result.Graph.Main().Imports["b"], result.Graph.Main().Imports["m"].Imports["s"]
	if a == nil || a != b || a != viaMenu {
		t.Errorf("a = %p, b = %p, m's s = %p, want one document", a, b, viaMenu)
	}
	if a.Root != b.Root {
		t.Errorf("a and b hold different elements")
	}
}

func TestLoad_FetchesEachTextOnceThoughTheSyntaxStageRereadsTheGraph(t *testing.T) {
	files := map[string]string{
		"main.ncl":      importing("main", "a=shared.ncl", "m=menu/menu.ncl"),
		"menu/menu.ncl": importing("menu", "s=../shared.ncl"),
		"shared.ncl":    importing("shared"),
	}
	var mu sync.Mutex
	reads := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		mu.Lock()
		reads[name]++
		mu.Unlock()
		if doc, ok := files[name]; ok {
			io.WriteString(w, doc)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	if _, err := bundle.Load(bundle.At(server.URL), ""); err != nil {
		t.Fatalf("Load: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if want := map[string]int{"main.ncl": 1, "menu/menu.ncl": 1, "shared.ncl": 1}; !maps.Equal(reads, want) {
		t.Errorf("reads = %v, want %v", reads, want)
	}
}

func TestLoad_ReportsAnImportsWarningsOnceUnderItsPath(t *testing.T) {
	shared := strings.Replace(importing("shared"), "<head>", `<head><meta name="x"/>`, 1)
	result, err := bundle.Load(bundle.Memory{
		"main.ncl":   importing("main", "a=shared.ncl", "b=shared.ncl"),
		"shared.ncl": strings.Replace(shared, "NCL4.0/MainDTVProfile", "NCL4.0/Unknown", 1),
	}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if n := slices.IndexFunc(result.Warnings, func(w diagnostic.Diagnostic) bool {
		return strings.HasPrefix(w.Source, "shared.ncl:") && w.Code == diagnostic.UnknownNamespace
	}); n < 0 || len(result.Warnings) != 1 {
		t.Errorf("warnings = %v, want shared.ncl's unrecognized xmlns once", result.Warnings)
	}
}

func TestLoad_ValidatesAnImportAgainstItsOwnProfile(t *testing.T) {
	result, err := bundle.Load(bundle.Memory{
		"main.ncl": importing("main", "m=menu.ncl"),
		"menu.ncl": fmt.Sprintf(`<ncl id="menu" xmlns=%q><head><connectorBase/></head></ncl>`, causalNamespace),
	}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := result.Graph.Main().Imports["m"].Profile(); got != causalProfile {
		t.Errorf("menu.ncl profile = %q, want %q", got, causalProfile)
	}
	if want := (wanted{diagnostic.ImportProfileDiffers, "importNCL.documentURI", "main.ncl:3:52"}); len(result.Warnings) != 1 || !want.matches(result.Warnings[0]) {
		t.Errorf("warnings = %v, want only %v", result.Warnings, want)
	}
}

func TestLoad_AnAliasIsAnIDOfItsDocument(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{
		"main.ncl": importing("main", "m=a.ncl", "m=b.ncl", "main_video=a.ncl"),
		"a.ncl":    importing("a"),
		"b.ncl":    importing("b"),
	}, "")
	errs := validationErrors(t, err)
	if !reports(errs, wanted{diagnostic.DuplicateID, "importNCL.alias", "main.ncl:3:84"}) || !reports(errs, wanted{diagnostic.DuplicateID, "media.id", "main.ncl:6:12"}) {
		t.Errorf("errors = %v, want the alias m twice, and main_video both an alias and a media", errs)
	}

	if _, err := bundle.Load(bundle.Memory{
		"main.ncl": importing("main", "x=a.ncl"),
		"a.ncl":    importing("a", "x=b.ncl"),
		"b.ncl":    importing("b"),
	}, ""); err != nil {
		t.Errorf("Load: %v", err)
	}
}

func TestLoad_FailsAlikeOnABrokenImportInEveryLocation(t *testing.T) {
	files := map[string]string{
		"main.ncl":   importing("main", "out=../secret.ncl", "gone=absent.ncl", "a=broken.ncl", "b=broken.ncl"),
		"broken.ncl": "<ncl id=",
	}
	for kind, loc := range locations(t, files) {
		t.Run(kind, func(t *testing.T) {
			_, err := bundle.Load(loc, "")
			errs := validationErrors(t, err)
			if len(errs) != 3 || !reports(errs, wanted{diagnostic.OutsideBundle, "importNCL.documentURI", "main.ncl:3:54"}) ||
				!reports(errs, wanted{diagnostic.ImportFailed, "importNCL.documentURI", "main.ncl:3:107"}) ||
				!reports(errs, wanted{diagnostic.XMLMalformed, "", "broken.ncl:1:9"}) {
				t.Errorf("errors = %v, want the escaping and missing imports, and the malformed one once", errs)
			}
		})
	}
}

func TestLoad_AnImportsValueBreakingItsRuleFailsTheLoad(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{
		"main.ncl": importing("main", "m=menu.ncl"),
		"menu.ncl": `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="menu" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="r" left="-10"/></regionBase>
    <descriptorBase>
      <descriptor id="d" region="r"><descriptorParam name="transparency" value="150%"/></descriptor>
    </descriptorBase>
  </head>
  <body id="menu_body">
    <port id="menu_entry" component="v"/>
    <media id="v" src="video.mp4" descriptor="d"><property name="zIndex" value="999"/></media>
  </body>
</ncl>`,
	}, "")
	errs := validationErrors(t, err)
	for _, want := range [][]string{
		{"menu.ncl:", "region", "left", `"-10"`},
		{"menu.ncl:", "descriptorParam", "transparency", `"150%"`},
		{"menu.ncl:", "property", "zIndex", `"999"`},
	} {
		if !anErrorMentions(errs, want...) {
			t.Errorf("errors = %v, want one naming %q", errs, want)
		}
	}
}

func descriptorDoc(id, head, body string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<ncl id=%q xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>%s</head>
  <body id="%s_body">
    <port id="%s_entry" component="%s_video"/>
    <media id="%s_video" src="video.mp4"/>%s
  </body>
</ncl>`, id, head, id, id, id, id, body)
}

func locationDescriptor(id, value string) string {
	return fmt.Sprintf(`<descriptor id=%q><descriptorParam name="location" value=%q/></descriptor>`, id, value)
}

func TestLoad_AnImportedDescriptorFollowsTheRuleOfAnEffectNamingIt(t *testing.T) {
	load := func(location string) error {
		_, err := bundle.Load(bundle.Memory{
			"main.ncl": descriptorDoc("main", `<importedDocumentBase><importNCL alias="s" documentURI="shared.ncl"/></importedDocumentBase>`,
				`<effect id="wind" type="WindType" descriptor="s#d"/>`),
			"shared.ncl": descriptorDoc("shared", "<descriptorBase>"+locationDescriptor("d", location)+"</descriptorBase>", ""),
		}, "")
		return err
	}
	if err := load("left:top:front"); err != nil {
		t.Errorf("an effect naming s#d: %v, want no error", err)
	}

	errs := validationErrors(t, load("nowhere:x:y"))
	if !anErrorMentions(errs, "shared.ncl:3:77: ", `"nowhere" of "nowhere:x:y" is neither "*" nor one of ["left"`, `<effect> "wind" in main.ncl`) {
		t.Errorf("errors = %v, want the effect rule's error placed in shared.ncl naming the effect", errs)
	}
	if anErrorMentions(errs, "is not a list of 2 elements") {
		t.Errorf("errors = %v, want no media rule error for a descriptor only an effect names", errs)
	}
}

func TestLoad_AnImportedDescriptorFollowsEveryElementNamingItAcrossDocuments(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{
		"main.ncl": descriptorDoc("main", `<importedDocumentBase><importNCL alias="s" documentURI="shared.ncl"/><importNCL alias="m" documentURI="menu.ncl"/></importedDocumentBase>`,
			`<effect id="wind" type="WindType" descriptor="s#d"/>`),
		"menu.ncl": descriptorDoc("menu", `<importedDocumentBase><importNCL alias="sh" documentURI="shared.ncl"/></importedDocumentBase>`,
			`<media id="audio" src="a.mp3" descriptor="sh#d"/>`),
		"shared.ncl": descriptorDoc("shared", "<descriptorBase>"+locationDescriptor("d", "nowhere:x:y")+"</descriptorBase>", ""),
	}, "")
	errs := validationErrors(t, err)
	if !anErrorMentions(errs, "shared.ncl:3:77: ", "breaks the effect rule", `<effect> "wind" in main.ncl`, `is neither "*"`) {
		t.Errorf("errors = %v, want the effect rule's error naming the effect in main.ncl", errs)
	}
	if !anErrorMentions(errs, "shared.ncl:3:77: ", "breaks the media rule", `<media> "audio" in menu.ncl`, "is not a list of 2 elements") {
		t.Errorf("errors = %v, want the media rule's error naming the media in menu.ncl", errs)
	}
}

func TestLoad_AnEffectReachesADescriptorThroughTwoImportsAndASwitch(t *testing.T) {
	files := bundle.Memory{
		"a.ncl": descriptorDoc("a", `<descriptorBase><importBase alias="b" documentURI="b.ncl"/></descriptorBase>`,
			`<effect id="wind" type="WindType" descriptor="b#d"/><effect id="fan" type="WindType" descriptor="b#ds"/>`),
		"b.ncl": descriptorDoc("b", `<descriptorBase><importBase alias="c" documentURI="c.ncl"/></descriptorBase>`, ""),
		"c.ncl": descriptorDoc("c", "<descriptorBase>"+locationDescriptor("d", "left:top:front")+
			`<descriptorSwitch id="ds">`+locationDescriptor("sd", "right:bottom:back")+`</descriptorSwitch></descriptorBase>`, ""),
	}
	if _, err := bundle.Load(files, "a.ncl"); err != nil {
		t.Errorf("Load: %v, want no error", err)
	}
}

func TestLoad_AnImportedDescriptorNothingNamesFollowsTheMediaRule(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{
		"main.ncl":   importing("main", "s=shared.ncl"),
		"shared.ncl": descriptorDoc("shared", "<descriptorBase>"+locationDescriptor("d", "left:top:front")+"</descriptorBase>", ""),
	}, "")
	if errs := validationErrors(t, err); !anErrorMentions(errs, "shared.ncl:3:77: ", "breaks the media rule", "is not a list of 2 elements") {
		t.Errorf("errors = %v, want the media rule's error", errs)
	}
}

func TestLoad_AnEffectAndAMediaReachingADescriptorThroughTwoImportsAndASwitchApplyBothRules(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{
		"a.ncl": descriptorDoc("a", `<descriptorBase><importBase alias="b" documentURI="b.ncl"/></descriptorBase>`,
			`<effect id="wind" type="WindType" descriptor="b#d"/><effect id="fan" type="WindType" descriptor="b#ds"/>`),
		"b.ncl": descriptorDoc("b", `<descriptorBase><importBase alias="c" documentURI="c.ncl"/></descriptorBase>`,
			`<media id="audio" src="a.mp3" descriptor="c#ds"/>`),
		"c.ncl": descriptorDoc("c", "<descriptorBase>"+locationDescriptor("d", "nowhere:x:y")+
			`<descriptorSwitch id="ds">`+locationDescriptor("sd", "up:x:y")+`</descriptorSwitch></descriptorBase>`, ""),
	}, "a.ncl")
	errs := validationErrors(t, err)
	if !anErrorMentions(errs, "c.ncl:3:77: ") || !anErrorMentions(errs, "c.ncl:3:190: ") {
		t.Fatalf("errors = %v, want them placed in c.ncl, which declares the descriptors", errs)
	}
	lines := strings.Split(errs.Error(), "\n")
	for _, want := range [][]string{
		{`"nowhere:x:y"`, "breaks the effect rule", `<effect> "wind" in a.ncl`},
		{`"up:x:y"`, "breaks the effect rule", `<effect> "fan" in a.ncl`},
		{`"up:x:y"`, "breaks the media rule", `<media> "audio" in b.ncl`},
	} {
		if mentioning(lines, want...) != 1 {
			t.Errorf("errors = %v, want one line naming %q", errs, want)
		}
	}
	if mentioning(lines, `"nowhere:x:y"`, "breaks the media rule") > 0 {
		t.Errorf("errors = %v, want no media rule error for d, which only an effect names", errs)
	}
}

const bindingConnectors = `<connectorBase>
<causalConnector id="onBegin_start"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
<causalConnector id="onBegin_prepare"><simpleCondition role="onBegin"/><simpleAction role="prepare" eventType="preparation" actionType="start"/></causalConnector>
</connectorBase>`

func bindingLink(action, component, descriptor string) string {
	return fmt.Sprintf(`<link xconnector="onBegin_%s"><bind role="onBegin" component=%q/><bind role=%q component=%q descriptor=%q/></link>`,
		action, component, action, component, descriptor)
}

func failing(t *testing.T, err error, element, attribute string) (count int) {
	t.Helper()
	if err == nil {
		return 0
	}
	for _, e := range validationErrors(t, err) {
		if e.Subject == element+"."+attribute {
			count++
		}
	}
	return count
}

const (
	location3D = "left:top:front"
	location2D = "10%,20%"
)

func TestLoad_ABindNamesItsDescriptorWithTheBoundComponentsElement(t *testing.T) {
	load := func(location string) error {
		_, err := bundle.Load(bundle.Memory{"main.ncl": descriptorDoc("main",
			"<descriptorBase>"+locationDescriptor("d", location)+"</descriptorBase>"+bindingConnectors,
			`<media id="radio" src="r.mp3" descriptor="d"/><media id="audio" src="a.mp3"/>`+bindingLink("start", "audio", "d"))}, "")
		return err
	}
	if got := failing(t, load(location3D), "descriptorParam", "value"); got != 1 {
		t.Errorf("an NCL 3D location: %d descriptorParam.value errors, want 1, under the media rule once", got)
	}
	if err := load(location2D); err != nil {
		t.Errorf("a 2D location: %v, want no error", err)
	}
}

// A.3.19 p.150: an <effect> is a node, so a port and a Link reach it like a media.
func TestLoad_ABindAndPortNameAnEffect(t *testing.T) {
	result, err := bundle.Load(bundle.Memory{"main.ncl": descriptorDoc("main", bindingConnectors,
		`<context id="room"><port id="p" component="wind"/><effect id="wind" type="WindType"/></context>`+
			`<effect id="fan" type="WindType"/><link xconnector="onBegin_start"><bind role="onBegin" component="fan"/><bind role="start" component="fan"/></link>`)}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Warnings) != 0 {
		t.Errorf("warnings = %v, want none for a port and Links naming an effect", result.Warnings)
	}
}
