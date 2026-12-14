package bind

import (
	"fmt"
	"slices"
	"strings"

	"ncl4/engine/ncl/parser/syntax"
)

const (
	ruleBase       = "ruleBase"
	transitionBase = "transitionBase"
	connectorBase  = "connectorBase"
	userBase       = "userBase"
	descriptorBase = "descriptorBase"
	regionBase     = "regionBase"
	fontBase       = "fontBase"
)

// baseOrder keeps the order the first alias declaring an id is found in, A.3.12 p.138.
var baseOrder = []string{regionBase, descriptorBase, ruleBase, transitionBase, connectorBase, userBase, fontBase}

// broughtAlong holds what a base imports with it besides itself, A.3.12 p.138.
var broughtAlong = map[string][]string{descriptorBase: {regionBase, transitionBase, ruleBase}}

func reaches(importing, base string) bool {
	return importing == base || slices.Contains(broughtAlong[importing], base)
}

func splitAliasRef(ref string) (alias, id string, ok bool) {
	if strings.Index(ref, "#") <= 0 {
		return "", ref, false
	}
	return strings.Cut(ref, "#")
}

// ImportedRuleID names a rule of an imported document, so it never clashes with the main document's ids.
func ImportedRuleID(path, id string) string { return path + "#" + id }

func (d *Document) head() *syntax.Element { return child(d.Root, "head") }

// inBases merges the children of every base element of that name, as a document may write a base more than once.
func (d *Document) inBases(base, name string) []*syntax.Element {
	var named []*syntax.Element
	for _, b := range children(d.head(), base) {
		named = append(named, children(b, name)...)
	}
	return named
}

type baseImport struct {
	base string
	e    *syntax.Element
}

func (d *Document) baseImports() []baseImport {
	var imports []baseImport
	for _, base := range baseOrder {
		for _, ib := range d.inBases(base, "importBase") {
			imports = append(imports, baseImport{base, ib})
		}
	}
	return imports
}

func (d *Document) importNCLs() []*syntax.Element {
	return children(child(d.head(), "importedDocumentBase"), "importNCL")
}

func (d *Document) aliases() []string {
	var aliases []string
	for _, in := range d.importNCLs() {
		aliases = append(aliases, in.Value("alias"))
	}
	for _, bi := range d.baseImports() {
		aliases = append(aliases, bi.e.Value("alias"))
	}
	return aliases
}

func (d *Document) importedBases() map[string]string {
	bases := map[string]string{}
	for _, bi := range d.baseImports() {
		bases[bi.e.Value("alias")] = bi.base
	}
	return bases
}

func (d *Document) aliasesReaching(base string) []string {
	var own, along, documents []string
	for _, bi := range d.baseImports() {
		switch {
		case bi.base == base:
			own = append(own, bi.e.Value("alias"))
		case reaches(bi.base, base):
			along = append(along, bi.e.Value("alias"))
		}
	}
	for _, in := range d.importNCLs() {
		documents = append(documents, in.Value("alias"))
	}
	return slices.Concat(own, along, documents)
}

// declaring looks in the document, then in what its aliases bring along, each document once.
func (d *Document) declaring(base, id string, seen map[*Document]bool) *Document {
	if seen[d] {
		return nil
	}
	seen[d] = true
	if d.declares(base, id) {
		return d
	}
	for _, alias := range d.aliasesReaching(base) {
		if doc, ok := d.Imports[alias]; ok {
			if found := doc.declaring(base, id, seen); found != nil {
				return found
			}
		}
	}
	return nil
}

func (d *Document) declares(base, id string) bool {
	hasID := func(e *syntax.Element) bool { return e.Value("id") == id }
	switch base {
	case connectorBase:
		return slices.ContainsFunc(d.inBases(base, "causalConnector"), hasID)
	case descriptorBase:
		return slices.ContainsFunc(d.inBases(base, "descriptor"), hasID) ||
			slices.ContainsFunc(d.inBases(base, "descriptorSwitch"), func(ds *syntax.Element) bool {
				return hasID(ds) || slices.ContainsFunc(children(ds, "descriptor"), hasID)
			})
	case ruleBase:
		return declaresRule(d.inBases(base, "rule"), d.inBases(base, "compositeRule"), id)
	case transitionBase:
		return slices.ContainsFunc(d.inBases(base, "transition"), hasID)
	case userBase:
		return slices.ContainsFunc(d.inBases(base, "userProfile"), hasID)
	}
	return false
}

func declaresRule(rules, composites []*syntax.Element, id string) bool {
	if slices.ContainsFunc(rules, func(r *syntax.Element) bool { return r.Value("id") == id }) {
		return true
	}
	return slices.ContainsFunc(composites, func(cr *syntax.Element) bool {
		return cr.Value("id") == id || declaresRule(children(cr, "rule"), children(cr, "compositeRule"), id)
	})
}

// scope is what one document of the graph declares, read once per document.
type scope struct {
	b                  *binder
	doc                *Document
	imported           bool
	descriptors        map[string]*syntax.Element
	descriptorSwitches map[string]*syntax.Element
	connectors         map[string]*syntax.Element
	regions            map[string]placed
	regionImports      map[string]map[string]placed
	aliasRegions       map[string]placed
	elements           map[string]map[string]*syntax.Element
}

func (b *binder) scopeFor(d *Document) *scope {
	if s, ok := b.scopes[d]; ok {
		return s
	}
	s := &scope{b: b, doc: d, imported: d != b.root,
		descriptors: map[string]*syntax.Element{}, descriptorSwitches: map[string]*syntax.Element{},
		connectors: map[string]*syntax.Element{}, regions: ownLayout(d), regionImports: map[string]map[string]placed{},
		elements: map[string]map[string]*syntax.Element{"media": {}, "context": {}, "switch": {}}}
	for _, cc := range d.inBases(connectorBase, "causalConnector") {
		s.connectors[cc.Value("id")] = cc
	}
	for _, rb := range children(d.head(), regionBase) {
		for _, ib := range children(rb, "importBase") {
			s.regionImports[ib.Value("alias")] = importedRegions(d.Imports, rb, ib, nil, rb.Value("device"))
		}
	}
	for _, e := range d.inBases(descriptorBase, "descriptor") {
		s.descriptors[e.Value("id")] = e
	}
	for _, ds := range d.inBases(descriptorBase, "descriptorSwitch") {
		s.descriptorSwitches[ds.Value("id")] = ds
		for _, e := range children(ds, "descriptor") {
			s.descriptors[e.Value("id")] = e
		}
	}
	if body := child(d.Root, "body"); body != nil {
		body.Walk(func(e, _ *syntax.Element) {
			if byID, ok := s.elements[e.Name]; ok {
				byID[e.Value("id")] = e
			}
		})
		if id := body.Value("id"); id != "" {
			s.elements["context"][id] = body
		}
	}
	b.scopes[d] = s
	b.scopeOrder = append(b.scopeOrder, s)
	return s
}

// named looks only in the aliased document itself, as a refer needs an importNCL, A.3.12 p.139.
func (s *scope) named(ref string) (*scope, string) {
	alias, id, imported := splitAliasRef(ref)
	if !imported {
		return s, id
	}
	doc, ok := s.doc.Imports[alias]
	if !ok {
		return nil, id
	}
	return s.b.scopeFor(doc), id
}

// declaring finds the document whose base declares the id an alias reference names, A.3.12 p.138.
func (s *scope) declaring(ref, base string) (*scope, string) {
	alias, id, imported := splitAliasRef(ref)
	if !imported {
		return s, id
	}
	doc, ok := s.doc.Imports[alias]
	if _, mismatched := s.unreached(ref, base); !ok || mismatched {
		return nil, id
	}
	if found := doc.declaring(base, id, map[*Document]bool{}); found != nil {
		return s.b.scopeFor(found), id
	}
	return nil, id
}

// unreached tells a reference through an importBase alias whose base does not bring the one it names (A.3.12 p.137).
func (s *scope) unreached(ref, base string) (string, bool) {
	alias, _, imported := splitAliasRef(ref)
	importing, ok := s.doc.importedBases()[alias]
	switch {
	case !imported || !ok || reaches(importing, base):
		return "", false
	case len(broughtAlong[importing]) > 0:
		return fmt.Sprintf("alias %q imports a <%s>, which brings no <%s>", alias, importing, base), true
	}
	return fmt.Sprintf("alias %q imports only a <%s>", alias, importing), true
}

// undeclared reports a mismatched alias even when its import failed, as fixing the document does not fix it.
func (s *scope) undeclared(ref, base, noun string) (string, bool) {
	if why, mismatched := s.unreached(ref, base); mismatched {
		return fmt.Sprintf("%s %q: %s", noun, ref, why), true
	}
	if s.failedImport(ref) {
		return "", false
	}
	return fmt.Sprintf("no %s %q is declared", noun, ref), true
}

// failedImport tells a reference through an alias whose import the reader already reported.
func (s *scope) failedImport(ref string) bool {
	alias, _, imported := splitAliasRef(ref)
	if !imported {
		return false
	}
	_, read := s.doc.Imports[alias]
	return !read && slices.Contains(s.doc.aliases(), alias)
}

func (s *scope) ruleID(ref string) string {
	rs, id := s.declaring(ref, ruleBase)
	switch {
	case rs == nil:
		return ref
	case rs.imported:
		return ImportedRuleID(rs.doc.Path, id)
	}
	return id
}
