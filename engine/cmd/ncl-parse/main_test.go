package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func bundleWith(t *testing.T, main string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.ncl"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "main.ncl")
}

func TestValidate_PrintsEachErrorAsADiagnosticLine(t *testing.T) {
	path := bundleWith(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/><body>
<media id="v" src="a.png"/><media id="v" src="b.png"/></body></ncl>`)
	var out bytes.Buffer
	if validate(&out, path) {
		t.Errorf("validate = true for a duplicate id")
	}
	want := path + `:2:35: error: duplicate-id: media.id: id "v" is already used at line 2 (A.3.12 p.138) [see docs/ncl-rules.md#duplicate-id]` + "\n"
	if !strings.Contains(out.String(), want) {
		t.Errorf("output:\n%s\nwant the line\n%s", out.String(), want)
	}
}

func TestValidate_PrintsEachWarningAsADiagnosticLine(t *testing.T) {
	path := bundleWith(t, `<ncl id="app" xmlns="http://example.org/other"><head/><body/></ncl>`)
	var out bytes.Buffer
	if !validate(&out, path) {
		t.Errorf("validate = false for a document with only a warning")
	}
	want := path + `:1:15: warn: unknown-namespace: ncl.xmlns: xmlns "http://example.org/other" names no NCL 4.0 profile, so the document is read as MainDTVProfile (A.3.3 p.107) [see docs/ncl-rules.md#code-unknown-namespace]` + "\n"
	if !strings.Contains(out.String(), want) {
		t.Errorf("output:\n%s\nwant the line\n%s", out.String(), want)
	}
}

func TestValidate_PlacesMalformedXML(t *testing.T) {
	path := bundleWith(t, "<ncl id=\"app\">\n<head/>\n  <body></head>\n</ncl>")
	var out bytes.Buffer
	validate(&out, path)
	if want := path + ":3:16: error: xml-malformed: "; !strings.Contains(out.String(), want) {
		t.Errorf("output:\n%s\nwant a line starting %s", out.String(), want)
	}
}
