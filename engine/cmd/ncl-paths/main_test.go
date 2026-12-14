package main

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/shell/bundle"
)

const menuDocument = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="menu" xmlns="http://www.ncl.org.br/NCL4.0/EDTVProfile">
  <body id="menuBody">
    <port id="pIcon" component="icon"/>
    <media id="icon" src="icon.png"/>
  </body>
</ncl>`

const mainDocument = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/EDTVProfile">
  <head>
    <importedDocumentBase><importNCL alias="x" documentURI="menu.ncl"/></importedDocumentBase>
    <ruleBase><rule id="pt" var="system.language" comparator="eq" value="pt"/></ruleBase>
  </head>
  <body id="appBody">
    <port id="pVideo" component="video"/>
    <media id="video" src="video.mp4"/>
    <context id="panel">
      <port id="pPick" component="pick"/>
      <switch id="pick">
        <bindRule rule="pt" constituent="label"/>
        <media id="label" src="label.png" type="image/jpeg"/>
      </switch>
      <context id="menu" refer="x#menuBody"/>
    </context>
  </body>
</ncl>`

func TestInspectBundle_ReportsCompositionPathsAndMediaTypes(t *testing.T) {
	info, err := inspectBundle(bundle.Memory{bundle.MainDocument: mainDocument, "menu.ncl": menuDocument})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantPaths := []string{"appBody", "panel", "panel/menu", "panel/menu/icon", "panel/pick", "panel/pick/label", "video"}
	if !slices.Equal(info.Paths, wantPaths) {
		t.Errorf("paths = %v, want %v", info.Paths, wantPaths)
	}
	// A.3.5 p.115 gives the declared type precedence over the source extension.
	wantTypes := map[string]string{"panel/menu/icon": "image/png", "panel/pick/label": "image/jpeg", "video": "video/mp4"}
	if !maps.Equal(info.MediaTypes, wantTypes) {
		t.Errorf("media types = %v, want %v", info.MediaTypes, wantTypes)
	}
}

func TestInspectBundleReportsNestedCompositionPathsUnderTheMedia(t *testing.T) {
	child := `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="child" xmlns="http://www.ncl.org.br/NCL4.0/EDTVProfile">
  <body id="childBody">
    <port id="pGreen" component="green"/>
    <media id="green" src="green.png"/>
  </body>
</ncl>`
	main := `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/EDTVProfile">
  <body id="appBody">
    <port id="pDocument" component="document"/>
    <media id="document" src="child.ncl"/>
  </body>
</ncl>`
	info, err := inspectBundle(bundle.Memory{bundle.MainDocument: main, "child.ncl": child})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"document/childBody", "document/childBody/green"} {
		if !slices.Contains(info.Paths, path) {
			t.Errorf("paths = %v, want %q", info.Paths, path)
		}
	}
	if !slices.Contains(info.WirePaths, "appBody/document/childBody/green") {
		t.Errorf("wire paths = %v, want appBody/document/childBody/green", info.WirePaths)
	}
	if got := info.MediaTypes["document/childBody/green"]; got != "image/png" {
		t.Errorf("media type of the nested media = %q, want image/png", got)
	}
}

func TestInspectBundle_InvalidDocumentFails(t *testing.T) {
	invalid := strings.Replace(mainDocument, `src="video.mp4"`, `src="video.mp4" descriptor="ghost"`, 1)
	_, err := inspectBundle(bundle.Memory{bundle.MainDocument: invalid, "menu.ncl": menuDocument})
	if err == nil || !strings.Contains(err.Error(), `"ghost"`) {
		t.Fatalf("err = %v, want one naming the media's descriptor \"ghost\"", err)
	}
}

func TestInspectBundleReportsWirePathsWithTheBodyLevel(t *testing.T) {
	for _, bodyID := range []string{"appBody", ""} {
		doc := strings.Replace(mainDocument, `body id="appBody"`, `body id="`+bodyID+`"`, 1)
		if bodyID == "" {
			doc = strings.Replace(doc, `body id=""`, `body`, 1)
		}
		info, err := inspectBundle(bundle.Memory{bundle.MainDocument: doc, "menu.ncl": menuDocument})
		if err != nil {
			t.Fatal(err)
		}
		// A.3.3 p.107 makes the body's id optional; the wire uses the ncl id in its absence.
		root := bodyID
		if root == "" {
			root = "app"
		}
		want := []string{root, root + "/panel", root + "/panel/menu", root + "/panel/menu/icon", root + "/panel/pick", root + "/panel/pick/label", root + "/video"}
		if !slices.Equal(info.WirePaths, want) {
			t.Errorf("wire paths = %v, want %v", info.WirePaths, want)
		}
	}
}
