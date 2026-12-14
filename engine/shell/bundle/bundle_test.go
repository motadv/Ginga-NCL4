package bundle_test

import (
	"errors"
	"io/fs"
	"ncl4/engine/shell/bundle"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/parser"
)

const minimalDoc = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head/>
  <body id="main">
    <port id="entry" component="video"/>
    <media id="video" src="video.mp4"/>
  </body>
</ncl>`

const invalidDoc = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head/>
  <body id="main">
    <port id="entry" component="video"/>
    <media id="video" src="video.mp4"/>
    <media id="video" src="other.mp4"/>
  </body>
</ncl>`

func locations(t *testing.T, files map[string]string) map[string]bundle.Location {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("secret.ncl", minimalDoc)
	for name, text := range files {
		write("app/"+name, text)
	}
	server := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(server.Close)
	return map[string]bundle.Location{
		"memory": bundle.Memory(files),
		"folder": bundle.At(filepath.Join(dir, "app")),
		"http":   bundle.At(server.URL + "/app/"),
	}
}

func TestLoad_ReadsTheMainDocumentFromEveryLocation(t *testing.T) {
	files := map[string]string{"main.ncl": minimalDoc, "menu/start.ncl": minimalDoc}
	for kind, loc := range locations(t, files) {
		t.Run(kind, func(t *testing.T) {
			result, err := bundle.Load(loc, "")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if main := result.Graph.Main(); main.ID() != "app" || main.Profile() != "MainDTVProfile" {
				t.Errorf("got doc %q profile %q, want app in MainDTVProfile", result.Graph.Main().ID(), result.Graph.Main().Profile())
			}
			if _, err := bundle.Load(loc, "menu/start.ncl"); err != nil {
				t.Errorf("Load of a main document in a subfolder: %v", err)
			}
		})
	}
}

func TestLoad_FailsAlikeInEveryLocation(t *testing.T) {
	files := map[string]string{
		"main.ncl":    minimalDoc,
		"broken.ncl":  "<ncl id=",
		"invalid.ncl": invalidDoc,
	}
	for kind, loc := range locations(t, files) {
		t.Run(kind, func(t *testing.T) {
			if _, err := bundle.Load(loc, "absent.ncl"); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("missing document: got %v, want fs.ErrNotExist", err)
			}
			if _, err := bundle.Load(loc, "../secret.ncl"); !errors.Is(err, bundle.ErrOutsideBundle) {
				t.Errorf("escaping path: got %v, want ErrOutsideBundle", err)
			}
			if _, err := bundle.Load(loc, "/secret.ncl"); !errors.Is(err, bundle.ErrOutsideBundle) {
				t.Errorf("absolute path: got %v, want ErrOutsideBundle", err)
			}
			if _, err := bundle.Load(loc, "broken.ncl"); err == nil || !strings.Contains(err.Error(), "broken.ncl") {
				t.Errorf("malformed document: got %v, want an error naming it", err)
			}
			result, err := bundle.Load(loc, "invalid.ncl")
			var errs parser.Errors
			if !errors.As(err, &errs) || result == nil {
				t.Errorf("invalid document: got result %v, error %v, want its validation errors and warnings", result, err)
			}
		})
	}
}

func TestLoad_WarnsAboutAnUnknownProfile(t *testing.T) {
	doc := strings.Replace(minimalDoc, "NCL4.0/MainDTVProfile", "NCL4.0/Unknown", 1)
	result, err := bundle.Load(bundle.Memory{"main.ncl": doc}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(result.Warnings) != 1 || result.Warnings[0].Code != diagnostic.UnknownNamespace || result.Warnings[0].Source != "main.ncl:2:15" {
		t.Errorf("warnings = %v, want one unknown-namespace at the xmlns, main.ncl:2:15", result.Warnings)
	}
}

func TestLoad_ReportsAServerFailureAsOtherThanMissing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	_, err := bundle.Load(bundle.At(server.URL), "")
	if err == nil || errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "500") {
		t.Errorf("got %v, want an error naming status 500", err)
	}
}

func TestLoad_WarnsAboutALuaSyntaxError(t *testing.T) {
	doc := strings.Replace(minimalDoc, `<media id="video" src="video.mp4"/>`,
		`<media id="video" src="video.mp4"/><media id="lua" src="scripts/broken.lua"/><media id="fine" src="scripts/fine.lua"/>`, 1)
	result, err := bundle.Load(bundle.Memory{"main.ncl": doc, "scripts/broken.lua": "function (", "scripts/fine.lua": "x = 1"}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := (wanted{diagnostic.LuaSyntax, "media.src", "main.ncl:6:56"}); len(result.Warnings) != 1 || !want.matches(result.Warnings[0]) {
		t.Errorf("warnings = %v, want only %v, for the broken script", result.Warnings, want)
	}
}

func TestLoad_KeepsEveryNCLuaScriptItReads(t *testing.T) {
	doc := strings.Replace(minimalDoc, `<head/>`,
		`<head><importedDocumentBase><importNCL alias="lib" documentURI="sub/lib.ncl"/></importedDocumentBase></head>`, 1)
	doc = strings.Replace(doc, `<media id="video" src="video.mp4"/>`,
		`<media id="video" src="video.mp4"/><media id="lua" src="scripts/main.lua"/><media id="broken" src="/scripts/broken.lua"/><media id="gone" src="scripts/gone.lua"/>`, 1)
	lib := strings.Replace(minimalDoc, `<media id="video" src="video.mp4"/>`,
		`<media id="video" src="video.mp4"/><media id="libLua" src="lib.lua"/>`, 1)
	files := map[string]string{"main.ncl": doc, "sub/lib.ncl": lib,
		"scripts/main.lua": "x = 1", "scripts/broken.lua": "function (", "sub/lib.lua": "y = 2"}
	for name, loc := range locations(t, files) {
		t.Run(name, func(t *testing.T) {
			result, err := bundle.Load(loc, "")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			want := map[string]string{"scripts/main.lua": "x = 1", "scripts/broken.lua": "function (", "sub/lib.lua": "y = 2"}
			if len(result.Scripts) != len(want) {
				t.Errorf("scripts = %v, want %v", result.Scripts, want)
			}
			for path, code := range want {
				if string(result.Scripts[path]) != code {
					t.Errorf("script %q = %q, want %q", path, result.Scripts[path], code)
				}
			}
		})
	}
}

func TestLoad_PlacesEachDiagnosticInItsDocument(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{
		"main.ncl": importing("main", "m=lib/m.ncl"),
		"lib/m.ncl": `<ncl id="m" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/><body>
<media id="v" src="a.mp4"/><media id="v" src="a.mp4"/></body></ncl>`,
	}, "")
	errs := validationErrors(t, err)
	if len(errs) != 1 || errs[0].Code != diagnostic.DuplicateID || errs[0].Source != "lib/m.ncl:2:35" {
		t.Fatalf("errors = %v, want one duplicate-id at the second id, lib/m.ncl:2:35", errs)
	}
}

func TestLoad_PlacesMalformedXMLAtItsLineAndColumn(t *testing.T) {
	_, err := bundle.Load(bundle.Memory{"main.ncl": "<ncl id=\"app\">\n<head/>\n  <body></head>\n</ncl>"}, "")
	errs := validationErrors(t, err)
	if len(errs) != 1 || errs[0].Code != diagnostic.XMLMalformed || errs[0].Source != "main.ncl:3:16" {
		t.Errorf("errors = %v, want one xml-malformed at main.ncl:3:16", errs)
	}
}

// A bind names a component of the link's composition (A.3.8 p.124).
func TestLoad_WarnsOnABindNamingNothingAtItsPosition(t *testing.T) {
	doc := strings.Replace(minimalDoc, `<media id="video" src="video.mp4"/>`, `<media id="video" src="video.mp4"/>
    <link id="l" xconnector="c"><bind role="onBegin" component="nothing"/><bind role="start" component="video"/></link>`, 1)
	doc = strings.Replace(doc, `<head/>`, `<head><connectorBase><causalConnector id="c">
    <simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector></connectorBase></head>`, 1)
	result, err := bundle.Load(bundle.Memory{"main.ncl": doc}, "")
	if err != nil {
		t.Fatal(err)
	}
	errs := result.Warnings
	if want := (wanted{diagnostic.BindComponent, "bind.component", "main.ncl:8:54"}); len(errs) != 1 || !want.matches(errs[0]) {
		t.Errorf("errors = %v, want only %v", errs, want)
	}
}

// An attribute the element does not define is ignored (A.3.1 p.97).
func TestLoad_WarnsOnceAboutAnUndefinedAttributeAtItsPosition(t *testing.T) {
	doc := strings.Replace(minimalDoc, `src="video.mp4"`, `src="video.mp4" colour="red"`, 1)
	result, err := bundle.Load(bundle.Memory{"main.ncl": doc}, "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(result.Warnings) != 1 || result.Warnings[0].Code != diagnostic.UndefinedAttribute || result.Warnings[0].Source != "main.ncl:6:39" {
		t.Errorf("warnings = %v, want one undefined-attribute at main.ncl:6:39", result.Warnings)
	}
}

// A port's component, a media's descriptor and a descriptor's region name elements the document declares (A.3.12 p.138).
func TestLoad_FailsOnAPortOrDescriptorNamingNothingAtItsPosition(t *testing.T) {
	for name, c := range map[string]struct {
		from, to string
		want     wanted
	}{
		"port":       {`component="video"`, `component="nothing"`, wanted{diagnostic.PortComponent, "port.component", "main.ncl:5:22"}},
		"descriptor": {`src="video.mp4"`, `src="video.mp4" descriptor="nothing"`, wanted{diagnostic.UndefinedReference, "media.descriptor", "main.ncl:6:39"}},
		"region of a descriptor nothing uses": {`<head/>`, `<head><descriptorBase><descriptor id="d" region="nothing"/></descriptorBase></head>`,
			wanted{diagnostic.UndefinedReference, "descriptor.region", "main.ncl:3:44"}},
	} {
		t.Run(name, func(t *testing.T) {
			result, err := bundle.Load(bundle.Memory{"main.ncl": strings.Replace(minimalDoc, c.from, c.to, 1)}, "")
			errs := result.Warnings
			if c.want.code != diagnostic.PortComponent {
				errs = validationErrors(t, err)
			} else if err != nil {
				t.Fatal(err)
			}
			if !reports(errs, c.want) {
				t.Errorf("errors = %v, want %v", errs, c.want)
			}
		})
	}
}
