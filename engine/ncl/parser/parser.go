package parser

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser/bind"
	"ncl4/engine/ncl/parser/boundrule"
	"ncl4/engine/ncl/parser/grammar"
	"ncl4/engine/ncl/parser/syntax"
	"ncl4/engine/ncl/parser/treerule"
)

// Source is the Parser's only input, so the Parser never opens files or URLs itself.
type Source func(name string) ([]byte, error)

// Element lets the Shell walk a syntax tree without reaching into the Parser's syntax stage.
type Element = syntax.Element

type Document struct {
	Path    string
	Root    *Element
	Imports map[string]*Document
}

func (d *Document) ID() string { return d.Root.Value("id") }

func (d *Document) Profile() string {
	profile, _ := grammar.ProfileOf(d.Root)
	return profile.Name
}

type Graph struct {
	Documents []*Document
}

func (g *Graph) Main() *Document { return g.Documents[0] }

// Copy copies only the main document's tree, as an edit never reaches the documents it imports.
func (g *Graph) Copy() *Graph {
	main := *g.Main()
	main.Root = main.Root.Copy()
	return &Graph{Documents: append([]*Document{&main}, g.Documents[1:]...)}
}

// Errors carries a failed load's error Diagnostics, so a caller reads them without parsing a message.
type Errors []diagnostic.Diagnostic

func (es Errors) Error() string {
	var b strings.Builder
	for _, d := range es {
		b.WriteString(d.String() + "\n")
	}
	return b.String()
}

func Parse(src Source, main string) ([]diagnostic.Diagnostic, error) {
	g, ds, err := Read(src, main)
	if err != nil {
		return nil, err
	}
	ds = append(ds, Check(g)...)
	bound, unbound := BindEach(g)
	return append(append(ds, unbound...), CheckBound(bound, src)...), nil
}

// Read takes in imports eagerly, so every document's errors are known before anything runs.
func Read(src Source, main string) (*Graph, []diagnostic.Diagnostic, error) {
	main = path.Clean(main)
	text, err := src(main)
	if err != nil {
		return nil, nil, fmt.Errorf("reading %s: %w", main, err)
	}
	r := &reader{src: src, byPath: map[string]*Document{}, graph: &Graph{}}
	r.document(main, text)
	return r.graph, r.ds, nil
}

func Check(g *Graph) []diagnostic.Diagnostic {
	var ds []diagnostic.Diagnostic
	for _, d := range g.Documents {
		ds = append(ds, grammar.Check(d.Root)...)
		ds = append(ds, treerule.Check(d.Root)...)
	}
	return ds
}

// Bind starts from the main document only, as the others are bound through the aliases that reach them.
func Bind(g *Graph) (*document.Document, []diagnostic.Diagnostic) {
	if len(g.Documents) == 0 {
		return nil, nil
	}
	return bind.Bind(bindable(g)[g.Main()])
}

// BindEach binds every document of the graph as a document of its own, as every error across it fails the load.
func BindEach(g *Graph) ([]*document.Document, []diagnostic.Diagnostic) {
	converted := bindable(g)
	docs := make([]*bind.Document, len(g.Documents))
	for i, d := range g.Documents {
		docs[i] = converted[d]
	}
	bound, ds := bind.Each(docs)
	return bound, once(ds)
}

// once keeps the first of Diagnostics with the same place and message, as a document reused by another is bound twice.
func once(ds []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	seen := map[string]bool{}
	return slices.DeleteFunc(ds, func(d diagnostic.Diagnostic) bool {
		key := d.Source + "\x00" + d.Message
		if seen[key] {
			return true
		}
		seen[key] = true
		return false
	})
}

func bindable(g *Graph) map[*Document]*bind.Document {
	converted := map[*Document]*bind.Document{}
	var convert func(d *Document) *bind.Document
	convert = func(d *Document) *bind.Document {
		if b, ok := converted[d]; ok {
			return b
		}
		b := &bind.Document{Path: d.Path, Root: d.Root, Imports: map[string]*bind.Document{}}
		converted[d] = b
		for alias, imported := range d.Imports {
			b.Imports[alias] = convert(imported)
		}
		return b
	}
	for _, d := range g.Documents {
		convert(d)
	}
	return converted
}

// CheckBound reads each NCLua script through src; a nil src leaves the scripts unread, as an edit brings none.
func CheckBound(bound []*document.Document, src Source) []diagnostic.Diagnostic {
	var ds []diagnostic.Diagnostic
	for _, d := range bound {
		ds = append(ds, boundrule.Check(d, boundrule.Script(src))...)
	}
	return once(ds)
}

// Scripts names the NCLua code the bound documents run, so the Bundle loader hands it on without reading it again.
func Scripts(bound []*document.Document) []string {
	var names []string
	for _, d := range bound {
		names = append(names, boundrule.Scripts(d)...)
	}
	return names
}

// Fragment is an edit's written element and the parameter it came in; a removal has none.
type Fragment struct {
	Param, Text string
}

func CheckFragment(f Fragment) (*Element, error) {
	if f.Param == "" {
		return nil, nil
	}
	root, ds := syntax.Read(f.Param, []byte(f.Text))
	if root == nil {
		return nil, fmt.Errorf("%s is no XML element: %w", f.Param, errorsIn(ds))
	}
	if err := errorsIn(grammar.CheckElement(grammar.MainDTV, root)); err != nil {
		return nil, fmt.Errorf("%s: %w", f.Param, err)
	}
	return root, nil
}

// EditTree changes a copy and checks the whole result, so a refused edit leaves g as it was (ADR editing).
func EditTree(g *Graph, fragment *Element, apply func(main, fragment *Element) error) (*Graph, *document.Document, error) {
	if fragment != nil {
		fragment = fragment.Copy()
	}
	edited := g.Copy()
	if err := apply(edited.Main().Root, fragment); err != nil {
		return nil, nil, err
	}
	ds := grammar.Check(edited.Main().Root)
	ds = append(ds, treerule.Check(edited.Main().Root)...)
	bound, unbound := Bind(edited)
	if err := errorsIn(append(append(ds, unbound...), CheckBound([]*document.Document{bound}, nil)...)); err != nil {
		return nil, nil, fmt.Errorf("the edited document is invalid: %w", err)
	}
	return edited, bound, nil
}

// errorsIn reads one line per error, as an edit result's reason is a single string and a warning never refuses.
func errorsIn(ds []diagnostic.Diagnostic) error {
	var errs []string
	for _, d := range ds {
		if d.Severity == diagnostic.Error {
			errs = append(errs, d.String())
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "; "))
}

type reader struct {
	src Source
	// byPath holds nil for a path that could not be read, so it is tried once.
	byPath  map[string]*Document
	reading []string
	graph   *Graph
	ds      []diagnostic.Diagnostic
}

func (r *reader) report(at syntax.Position, code diagnostic.Code, subject, message string) {
	r.ds = append(r.ds, at.Diagnostic(code, subject, message))
}

func (r *reader) document(name string, text []byte) *Document {
	r.byPath[name] = nil
	root, ds := syntax.Read(name, text)
	r.ds = append(r.ds, ds...)
	if root == nil {
		return nil
	}
	doc := &Document{Path: name, Root: root, Imports: map[string]*Document{}}
	r.byPath[name] = doc
	r.graph.Documents = append(r.graph.Documents, doc)
	r.reading = append(r.reading, name)
	defer func() { r.reading = r.reading[:len(r.reading)-1] }()
	profile, _ := grammar.ProfileOf(root)
	root.Walk(func(e, _ *syntax.Element) {
		if e.Name == "media" {
			r.nested(name, e)
			return
		}
		uri, ok := e.Attr("documentURI")
		if (e.Name != "importNCL" && e.Name != "importBase") || !ok {
			return
		}
		imported := r.follow(name, e, uri, fmt.Sprintf("alias %q imports %q", e.Value("alias"), uri.Value))
		if imported == nil {
			return
		}
		doc.Imports[e.Value("alias")] = imported
		if other, _ := grammar.ProfileOf(imported.Root); other.Name != profile.Name {
			r.report(uri.At, diagnostic.ImportProfileDiffers, e.Name+".documentURI", fmt.Sprintf(
				"alias %q imports %q, read with profile %s rather than %s", e.Value("alias"), uri.Value, other.Name, profile.Name))
		}
	})
	return doc
}

// nested reads a Nested document like an import, so its errors fail the load (ADR nested-ncl-documents).
func (r *reader) nested(from string, e *syntax.Element) {
	src, ok := e.Attr("src")
	if !ok || !nclMIME[document.MIME(e.Value("type"), src.Value)] {
		return
	}
	if _, inside := insideBundle(path.Dir(from), src.Value); inside {
		r.follow(from, e, src, fmt.Sprintf("media %q embeds %q", e.Value("id"), src.Value))
	}
}

var nclMIME = map[string]bool{"application/x-ginga-NCL": true, "application/x-ncl-NCL": true}

// follow reads each resolved path once, so a document imported twice is checked once.
func (r *reader) follow(from string, e *syntax.Element, uri syntax.Attr, what string) *Document {
	failed := func(code diagnostic.Code, why string) *Document {
		r.report(uri.At, code, e.Name+"."+uri.Name, what+": "+why)
		return nil
	}
	name, ok := insideBundle(path.Dir(from), uri.Value)
	if !ok {
		return failed(diagnostic.OutsideBundle, "the path leaves the App bundle")
	}
	if i := slices.Index(r.reading, name); i >= 0 {
		return failed(diagnostic.ImportFailed, "import cycle "+strings.Join(append(slices.Clone(r.reading[i:]), name), " → "))
	}
	if doc, read := r.byPath[name]; read {
		return doc
	}
	text, err := r.src(name)
	if err != nil {
		r.byPath[name] = nil
		return failed(diagnostic.ImportFailed, err.Error())
	}
	return r.document(name, text)
}

var scheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

func insideBundle(dir, uri string) (string, bool) {
	if uri == "" || scheme.MatchString(uri) || path.IsAbs(uri) {
		return "", false
	}
	name := path.Join(dir, uri)
	return name, name != ".." && !strings.HasPrefix(name, "../")
}
