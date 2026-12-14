package bundle_test

import (
	"ncl4/engine/shell/bundle"
	"strings"
	"testing"

	"ncl4/engine/ncl/diagnostic"
)

const partsDocument = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="parts" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="r1" left="5%" width="10%" height="10%"/></regionBase>
    <ruleBase><rule id="rEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <transitionBase><transition id="fade" type="fade"/></transitionBase>
    <descriptorBase>
      <descriptor id="d1" region="r1"/>
      <descriptorSwitch id="dsw">
        <bindRule rule="rEn" constituent="dEn"/>
        <defaultDescriptor descriptor="dEn"/>
        <descriptor id="dEn" region="r1"/>
      </descriptorSwitch>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
    <userBase><userProfile id="viewer" src="viewer.json"/></userBase>
  </head>
  <body/>
</ncl>`

func baseImportHost(head, body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><importBase alias="r" documentURI="lib/parts.ncl"/></ruleBase>
    <transitionBase><importBase alias="t" documentURI="lib/parts.ncl"/></transitionBase>
    <connectorBase><importBase alias="c" documentURI="lib/parts.ncl"/></connectorBase>
    <userBase><importBase alias="u" documentURI="lib/parts.ncl"/></userBase>` + head + `
  </head>
  <body id="main">
    <port id="entry" component="video"/>
    <media id="video" src="video.mp4"/>` + body + `
  </body>
</ncl>`
}

func loadBaseImportHost(t *testing.T, head, body string) (*bundle.Result, error) {
	t.Helper()
	result, err := bundle.Load(bundle.Memory{bundle.MainDocument: baseImportHost(head, body), "lib/parts.ncl": partsDocument}, "")
	if result == nil {
		t.Fatalf("load failed: %v", err)
	}
	return result, err
}

// A.3.12 p.137: each base's importBase makes that base's children visible under its alias.
func TestImportBase_EachBaseImportsItsChildren(t *testing.T) {
	result, err := loadBaseImportHost(t, `
    <descriptorBase><descriptor id="d" transIn="t#fade" transOut="t#fade"/></descriptorBase>`, `
    <media id="other" src="other.png" descriptor="d"/>
    <media id="settings" type="application/x-ncl-user-settings" user="u#viewer"/>
    <switch id="sw">
      <bindRule rule="r#rEn" constituent="en"/>
      <media id="en" src="en.png"/>
    </switch>
    <link xconnector="c#onBeginStart">
      <bind role="onBegin" component="video"/>
      <bind role="start" component="other"/>
    </link>`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", result.Warnings)
	}
}

// A.3.12 p.137: an importBase alias reaches only the base it imports.
func TestImportBase_UnresolvedIsError(t *testing.T) {
	cases := map[string]struct {
		head, body string
		want       wanted
	}{
		"undeclared connector": {``, `<link xconnector="c#ghost"><bind role="onBegin" component="video"/></link>`,
			wanted{diagnostic.UndefinedReference, "link.xconnector", "main.ncl:11:46"}},
		"undeclared rule": {``, `<switch id="sw"><bindRule rule="r#ghost" constituent="en"/><media id="en" src="en.png"/></switch>`,
			wanted{diagnostic.UndefinedReference, "bindRule.rule", "main.ncl:11:66"}},
		"undeclared transition": {`<descriptorBase><descriptor id="d" transIn="t#ghost"/></descriptorBase>`, ``,
			wanted{diagnostic.UndefinedReference, "descriptor.transIn", "main.ncl:7:112"}},
		"undeclared user profile": {``, `<media id="s" type="application/x-ncl-user-settings" user="u#ghost"/>`,
			wanted{diagnostic.UndefinedReference, "media.user", "main.ncl:11:93"}},
		"descriptor through a connector import": {``, `<media id="other" src="o.png" descriptor="c#d1"/>`,
			wanted{diagnostic.UndefinedReference, "media.descriptor", "main.ncl:11:70"}},
		"rule through a transition import": {``, `<switch id="sw"><bindRule rule="t#rEn" constituent="en"/><media id="en" src="en.png"/></switch>`,
			wanted{diagnostic.UndefinedReference, "bindRule.rule", "main.ncl:11:66"}},
		"connector through a user import": {``, `<link xconnector="u#onBeginStart"><bind role="onBegin" component="video"/><bind role="start" component="video"/></link>`,
			wanted{diagnostic.UndefinedReference, "link.xconnector", "main.ncl:11:46"}},
		"refer through a rule import": {``, `<context id="c2"><media id="copy" refer="r#video"/></context>`,
			wanted{diagnostic.ReuseRefer, "media.refer", "main.ncl:11:74"}},
		"alias clashing with an id": {``, `<media id="c" src="c.png"/>`,
			wanted{diagnostic.DuplicateID, "media.id", "main.ncl:11:47"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := loadBaseImportHost(t, c.head, c.body)
			expectError(t, err, c.want)
		})
	}
}

// An Imported document's errors fail the load.
func TestImportBase_BrokenImportIsError(t *testing.T) {
	cases := map[string]struct {
		parts string
		want  wanted
	}{
		"missing document": {"", wanted{diagnostic.ImportFailed, "importBase.documentURI", "main.ncl:4:37"}},
		"invalid document": {strings.Replace(partsDocument, `</head>`, ``, 1), wanted{diagnostic.XMLMalformed, "", "lib/parts.ncl:24:7"}},
		"failing validation": {strings.Replace(partsDocument, `<transition id="fade"`, `<transition id="rEn"`, 1),
			wanted{diagnostic.DuplicateID, "transition.id", "lib/parts.ncl:6:33"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			files := bundle.Memory{bundle.MainDocument: baseImportHost(``,
				`<link xconnector="c#onBeginStart"><bind role="onBegin" component="video"/><bind role="start" component="video"/></link>`)}
			if c.parts != "" {
				files["lib/parts.ncl"] = c.parts
			}
			_, err := bundle.Load(files, "")
			expectOnlyError(t, err, c.want)
		})
	}
}

// The Parser reads each path once, so a missing document fails at the first importBase naming it, whatever the other aliases.
func TestImportBase_AMissingImportFailsOnceWhateverItsAliases(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{bundle.MainDocument: baseImportHost(``, `
    <link xconnector="c#onBeginStart"><bind role="onBegin" component="video"/><bind role="start" component="video"/></link>`)}, "")
	expectOnlyError(t, err, wanted{diagnostic.ImportFailed, "importBase.documentURI", "main.ncl:4:37"})
}

// The place an import sits in decides what it reaches, even when the import fails to load.
func TestImportBase_AMismatchIsReportedThoughTheImportFails(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{bundle.MainDocument: baseImportHost(``, `
    <media id="other" src="o.png" descriptor="c#d1"/>`)}, "")
	expectError(t, err, wanted{diagnostic.UndefinedReference, "media.descriptor", "main.ncl:12:35"})
}

func descriptorImportHost(head, body string) bundle.Memory {
	return bundle.Memory{
		bundle.MainDocument: `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>` + head + `
  </head>
  <body id="main">
    <port id="entry" component="video"/>
    <media id="video" src="video.mp4"/>` + body + `
  </body>
</ncl>`,
		"lib/parts.ncl": partsDocument,
	}
}

const descriptorImport = `
    <descriptorBase><importBase alias="d" documentURI="lib/parts.ncl"/>`

// A.3.12 p.137: a descriptorBase import brings its region, transition and rule bases along.
func TestImportBase_DescriptorBaseBringsItsBasesAlong(t *testing.T) {
	result, err := bundle.Load(descriptorImportHost(descriptorImport+`
      <descriptor id="dHost" region="d#r1" transIn="d#fade"/>
      <descriptorSwitch id="dswHost">
        <bindRule rule="d#rEn" constituent="dInner"/>
        <descriptor id="dInner"/>
      </descriptorSwitch>
    </descriptorBase>`, `
    <media id="other" src="other.png" descriptor="d#d1"/>
    <media id="switched" src="switched.png" descriptor="d#dsw"/>
    <switch id="sw">
      <bindRule rule="d#rEn" constituent="en"/>
      <media id="en" src="en.png"/>
    </switch>`), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", result.Warnings)
	}
	bound, err := result.Bound()
	if err != nil {
		t.Fatal(err)
	}
	other := bound.Body.Component("other")
	if other == nil || other.Media.Region == nil || other.Media.Region.Geometry()["left"] != "5%" {
		t.Errorf("other = %+v, want the imported d1 on the imported r1 at left 5%%", other)
	}
}

// A.3.12 p.137: a descriptorBase import brings no other base, and never a body.
func TestImportBase_DescriptorBaseReachesOnlyItsBases(t *testing.T) {
	cases := map[string]struct {
		body string
		want wanted
	}{
		"connector": {`<link xconnector="d#onBeginStart"><bind role="onBegin" component="video"/><bind role="start" component="video"/></link>`,
			wanted{diagnostic.UndefinedReference, "link.xconnector", "main.ncl:8:46"}},
		"user profile": {`<media id="s" type="application/x-ncl-user-settings" user="d#viewer"/>`,
			wanted{diagnostic.UndefinedReference, "media.user", "main.ncl:8:93"}},
		"undeclared descriptor": {`<media id="o" src="o.png" descriptor="d#ghost"/>`,
			wanted{diagnostic.UndefinedReference, "media.descriptor", "main.ncl:8:66"}},
		"refer": {`<context id="c2"><media id="copy" refer="d#video"/></context>`, wanted{diagnostic.ReuseRefer, "media.refer", "main.ncl:8:74"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := bundle.Load(descriptorImportHost(descriptorImport+`</descriptorBase>`, c.body), "")
			expectError(t, err, c.want)
		})
	}
}
