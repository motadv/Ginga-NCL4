package bundle

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser"
)

const MainDocument = "main.ncl"

var ErrOutsideBundle = errors.New("path leaves the App bundle")

type Location interface {
	read(name string) ([]byte, error)
	describe(name string) string
}

func At(location string) Location {
	if strings.HasPrefix(location, "http://") || strings.HasPrefix(location, "https://") {
		return httpBase(location)
	}
	return folder(location)
}

type Result struct {
	Graph    *parser.Graph
	Errors   parser.Errors
	Warnings []diagnostic.Diagnostic
	Scripts  map[string][]byte
	Info     boundary.LoadInfo
	bound    *document.Document
	// boundDocs holds every document of the graph, the main one included, bound as a document of its own.
	boundDocs map[string]*document.Document
	location  Location
}

// Bound binds afresh on every call, so each caller owns the bound document it gets.
func (r *Result) Bound() (*document.Document, error) {
	if r.Graph == nil {
		return nil, errors.New("the bundle has no document to bind")
	}
	bound, _ := parser.Bind(r.Graph)
	if bound == nil {
		return nil, errors.New("the bundle has no document to bind")
	}
	return bound, nil
}

// Diagnostics is nil-safe, as a bundle that cannot be read gives no Result.
func (r *Result) Diagnostics() []diagnostic.Diagnostic {
	if r == nil {
		return nil
	}
	return append(slices.Clone([]diagnostic.Diagnostic(r.Errors)), r.Warnings...)
}

// TakeLoaded transfers the validated document to one Kernel.
func (r *Result) TakeLoaded() boundary.Loaded {
	opening := boundary.Loaded{Document: r.bound, Syntax: r.Graph, Scripts: r.Scripts}
	if r.bound != nil {
		opening.Nested = r.nestedDocuments()
	}
	r.bound = nil
	return opening
}

// WireDocument is one document of the graph as the wire places it, with its first topic level.
type WireDocument struct {
	Body     string
	Document *document.Document
}

// WireDocuments lists the main document and every Nested document with the wire body its nodes sit under.
func (r *Result) WireDocuments() []WireDocument {
	if r.bound == nil || r.bound.Body == nil {
		return nil
	}
	body := r.bound.Body.ID
	if body == "" {
		body = r.bound.ID
	}
	docs := []WireDocument{{Body: body, Document: r.bound}}
	var add func([]boundary.NestedDocument, string)
	add = func(nested []boundary.NestedDocument, parentBody string) {
		for _, d := range nested {
			if d.Document == nil || d.Document.Body == nil {
				continue
			}
			childBody := d.WireBody(parentBody)
			docs = append(docs, WireDocument{Body: childBody, Document: d.Document})
			add(d.Children, childBody)
		}
	}
	add(r.nestedDocuments(), body)
	return docs
}

// Nested documents are part of the Document graph: parsed and checked at load, each bound as its own document.
func (r *Result) nestedDocuments() []boundary.NestedDocument {
	if r.Graph == nil || len(r.Graph.Documents) == 0 {
		return nil
	}
	main := r.Graph.Main()
	return r.nestedUnder(main.Path, r.boundDocs[main.Path], map[string]bool{main.Path: true})
}

func (r *Result) nestedUnder(docPath string, bound *document.Document, seen map[string]bool) []boundary.NestedDocument {
	if bound == nil || bound.Body == nil {
		return nil
	}
	var docs []boundary.NestedDocument
	var walk func(n *document.Node)
	walk = func(n *document.Node) {
		if n.Media != nil && isNestedMedia(n.Media) {
			childPath := r.nestedPath(docPath, n.Media.Src)
			child := r.boundDocs[childPath]
			if child == nil || seen[childPath] {
				return
			}
			next := make(map[string]bool, len(seen)+1)
			for path := range seen {
				next[path] = true
			}
			next[childPath] = true
			docs = append(docs, boundary.NestedDocument{MediaPath: n.Path, Document: child, Syntax: r.writtenGraph(childPath),
				Children: r.nestedUnder(childPath, child, next)})
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(bound.Body)
	return docs
}

// nestedPath reads a media's src against the document that writes it: imported documents rebase their srcs to the bundle.
func (r *Result) nestedPath(parentPath, src string) string {
	for _, name := range []string{src, path.Join(path.Dir(parentPath), src)} {
		if r.boundDocs[name] != nil {
			return name
		}
	}
	return ""
}

// writtenGraph names one document of the read graph as a graph of its own, so the Editing module keeps its tree.
func (r *Result) writtenGraph(name string) *parser.Graph {
	if r.Graph == nil {
		return nil
	}
	for _, d := range r.Graph.Documents {
		if d.Path == name {
			return &parser.Graph{Documents: []*parser.Document{d}}
		}
	}
	return nil
}

func isNestedMedia(m *document.Media) bool {
	t := m.MIME()
	return t == "application/x-ginga-NCL" || t == "application/x-ncl-NCL"
}

// PrepareEdit brings an added node's Lua code and Nested documents with the edit, so applying it needs no Kernel I/O.
func (r *Result) PrepareEdit(input boundary.InputBody) boundary.InputBody {
	switch in := input.(type) {
	case boundary.Received:
		in.Event = r.PrepareEdit(in.Event)
		return in
	case boundary.ScriptPosted:
		if in.CheckedEdit != nil {
			r.readEdit(*in.CheckedEdit)
		}
	case boundary.Edit:
		r.readEdit(in)
	}
	return input
}

func (r *Result) readEdit(edit boundary.Edit) {
	if edit.Command != boundary.CommandAddNode || edit.Checked == nil || edit.Checked.Err != nil {
		return
	}
	root, ok := edit.Checked.Tree.(*parser.Element)
	if !ok || root == nil {
		return
	}
	root.Walk(func(node, _ *parser.Element) {
		if node.Name != "media" || edit.Checked.Err != nil {
			return
		}
		media := document.Media{Type: node.Value("type"), Src: node.Value("src")}
		if media.Src != "" && isNestedMedia(&media) {
			edit.Checked.Err = r.readEditDocument(edit.Checked, node.Value("id"), media.Src)
			return
		}
		r.readEditScript(edit.Checked, media)
	})
}

func (r *Result) readEditScript(checked *boundary.CheckedFragment, media document.Media) {
	name, ok := media.ScriptPath()
	if !ok {
		return
	}
	if _, loaded := r.Scripts[name]; loaded {
		return
	}
	if code, err := r.Read(name); err == nil {
		addScripts(checked, map[string][]byte{name: code})
	}
}

// readEditDocument reads the document an added media embeds as a load would, so its errors refuse the edit (ADR nested-ncl-documents).
func (r *Result) readEditDocument(checked *boundary.CheckedFragment, media, src string) error {
	what := fmt.Sprintf("media %q embeds %q", media, src)
	if strings.Contains(src, "://") || path.IsAbs(src) {
		return fmt.Errorf("%s: %w", what, ErrOutsideBundle)
	}
	main := r.Graph.Main().Path
	embedded, err := Load(r.location, path.Join(path.Dir(main), src))
	if err != nil {
		return fmt.Errorf("%s: %s", what, strings.ReplaceAll(strings.TrimSpace(err.Error()), "\n", "; "))
	}
	for _, d := range embedded.Graph.Documents {
		if d.Path == main {
			return fmt.Errorf("%s, which embeds %q again", what, main)
		}
	}
	loaded := embedded.TakeLoaded()
	if checked.Nested == nil {
		checked.Nested = map[string]boundary.NestedDocument{}
	}
	checked.Nested[media] = boundary.NestedDocument{Document: loaded.Document, Syntax: loaded.Syntax, Children: loaded.Nested}
	addScripts(checked, loaded.Scripts)
	return nil
}

func addScripts(checked *boundary.CheckedFragment, scripts map[string][]byte) {
	if checked.Scripts == nil {
		checked.Scripts = make(map[string][]byte)
	}
	maps.Copy(checked.Scripts, scripts)
}

func (r *Result) Read(name string) ([]byte, error) { return Read(r.location, name) }

func LoadApp(location string, files map[string]string, main string) (*Result, error) {
	loc := At(location)
	if files != nil {
		loc = Memory(maps.Clone(files))
	}
	result, err := Load(loc, main)
	if err != nil {
		return result, fmt.Errorf("failed to load NCL document: %w", err)
	}
	return result, nil
}

func Load(loc Location, mainPath string) (*Result, error) {
	mainPath = cmp.Or(mainPath, MainDocument)
	name, err := insideBundle(mainPath)
	if err != nil {
		return nil, err
	}
	l := &loader{loc: loc, texts: map[string]readText{}}
	if _, err := l.text(name); err != nil {
		return nil, fmt.Errorf("reading %s: %w", loc.describe(name), err)
	}
	if err := l.fetch(name); err != nil {
		return nil, err
	}
	stamps := boundary.LoadInfo{Main: mainPath}
	stamps.FetchedAt = time.Now()
	g, ds, err := parser.Read(l.text, name)
	if err != nil {
		return nil, err
	}
	stamps.ParsedAt = time.Now()
	ds = append(ds, parser.Check(g)...)
	stamps.ValidatedAt = time.Now()
	bound, unbound := parser.BindEach(g)
	ds = append(ds, unbound...)
	stamps.BoundAt = time.Now()
	ds = append(ds, parser.CheckBound(bound, l.text)...)
	errs, warnings := bySeverity(ds)
	result := &Result{Graph: g, Errors: errs, Warnings: warnings, Scripts: l.scripts(bound), Info: stamps, location: loc}
	result.boundDocs = make(map[string]*document.Document, len(g.Documents))
	for i, d := range g.Documents {
		if i < len(bound) {
			result.boundDocs[d.Path] = bound[i]
		}
	}
	if len(errs) > 0 {
		return result, fmt.Errorf("invalid NCL document %s: %w", loc.describe(name), errs)
	}
	result.bound = bound[0]
	return result, nil
}

// fetch reads the Document graph and drops it, as imports and Nested documents are found only by reading each tree.
func (l *loader) fetch(name string) error {
	_, _, err := parser.Read(l.text, name)
	return err
}

// scripts keeps the code of every NCLua media of the graph the bundle holds, so the NCLua host never reads the bundle itself.
func (l *loader) scripts(bound []*document.Document) map[string][]byte {
	scripts := map[string][]byte{}
	for _, name := range parser.Scripts(bound) {
		if code, err := l.text(name); err == nil {
			scripts[name] = code
		}
	}
	return scripts
}

func bySeverity(ds []diagnostic.Diagnostic) (errs parser.Errors, warnings []diagnostic.Diagnostic) {
	for _, d := range ds {
		if d.Severity == diagnostic.Error {
			errs = append(errs, d)
		} else {
			warnings = append(warnings, d)
		}
	}
	return errs, warnings
}

type loader struct {
	loc   Location
	texts map[string]readText
}

type readText struct {
	data []byte
	err  error
}

// text reads each name once, so every stage rereads the fetched texts from memory.
func (l *loader) text(name string) ([]byte, error) {
	if prior, ok := l.texts[name]; ok {
		return prior.data, prior.err
	}
	data, err := l.loc.read(name)
	l.texts[name] = readText{data, err}
	return data, err
}

func insideBundle(name string) (string, error) {
	cleaned := path.Clean(name)
	if !fs.ValidPath(cleaned) || cleaned == "." {
		return "", fmt.Errorf("%q: %w", name, ErrOutsideBundle)
	}
	return cleaned, nil
}

type Memory map[string]string

func (m Memory) read(name string) ([]byte, error) {
	text, ok := m[name]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return []byte(text), nil
}

func (m Memory) describe(name string) string { return name }

type folder string

func (f folder) read(name string) ([]byte, error) { return os.ReadFile(f.describe(name)) }

func (f folder) describe(name string) string {
	return filepath.Join(string(f), filepath.FromSlash(name))
}

type httpBase string

var httpClient = &http.Client{Timeout: 15 * time.Second}

func (h httpBase) read(name string) ([]byte, error) {
	u, err := url.JoinPath(string(h), name)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return io.ReadAll(resp.Body)
	case http.StatusNotFound:
		return nil, fs.ErrNotExist
	default:
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
}

func (h httpBase) describe(name string) string {
	return strings.TrimRight(string(h), "/") + "/" + name
}

func Read(loc Location, name string) ([]byte, error) {
	cleaned, err := insideBundle(name)
	if err != nil {
		return nil, err
	}
	return loc.read(cleaned)
}

func LoadError(mainPath string, err error) error {
	var errs parser.Errors
	if errors.As(err, &errs) {
		return fmt.Errorf("invalid NCL document %s: %d error(s)", mainPath, len(errs))
	}
	return err
}
