package bind

import (
	"fmt"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser/syntax"
)

// Document is one syntax tree of the Document graph, with the documents its aliases import.
type Document struct {
	Path    string
	Root    *syntax.Element
	Imports map[string]*Document
}

type binder struct {
	root       *Document
	main       *scope
	scopes     map[*Document]*scope
	scopeOrder []*scope
	srcs       map[*syntax.Element]string
	outside    map[*syntax.Element]bool

	composite map[*document.Node]*syntax.Element
	scopeOf   map[*document.Node]*scope
	copying   map[*syntax.Element]bool
	skipped   map[*document.Node]map[string]bool

	authored   map[*document.Node]*syntax.Element
	referentOf map[*document.Node]*syntax.Element

	connectors         map[*syntax.Element]*document.CausalConnector
	descriptors        map[*syntax.Element]*document.Descriptor
	regions            map[*syntax.Element]*document.Region
	descriptorSwitches map[*syntax.Element]*document.DescriptorSwitch
	referents          map[*syntax.Element]*document.Media

	namers        map[*syntax.Element][]document.Namer
	ds            []diagnostic.Diagnostic
	reported      map[string]bool
	voidReferrers map[*syntax.Element]bool
}

// Bind preserves node references that reach Void, so an edit can make them reachable again (ADR Void).
func Bind(main *Document) (*document.Document, []diagnostic.Diagnostic) {
	return newBinder(main, namersAcross(reachable(main))).bindDocument(false)
}

// reachable lists main and every document its aliases reach, as a descriptor follows each element naming it across them.
func reachable(main *Document) []*Document {
	docs := []*Document{main}
	seen := map[*Document]bool{main: true}
	for i := 0; i < len(docs); i++ {
		for _, alias := range docs[i].aliases() {
			if d, ok := docs[i].Imports[alias]; ok && !seen[d] {
				seen[d] = true
				docs = append(docs, d)
			}
		}
	}
	return docs
}

// Each binds every document of the graph as a document of its own, the first as the main one, as every error across it fails the load.
func Each(docs []*Document) ([]*document.Document, []diagnostic.Diagnostic) {
	namers := namersAcross(docs)
	var bound []*document.Document
	var ds []diagnostic.Diagnostic
	for i, d := range docs {
		b, unbound := newBinder(d, namers).bindDocument(i > 0)
		bound = append(bound, b)
		ds = append(ds, unbound...)
	}
	return bound, ds
}

func newBinder(main *Document, namers map[*syntax.Element][]document.Namer) *binder {
	return &binder{root: main, namers: namers, scopes: map[*Document]*scope{}, srcs: map[*syntax.Element]string{}, outside: map[*syntax.Element]bool{},
		composite: map[*document.Node]*syntax.Element{}, scopeOf: map[*document.Node]*scope{},
		copying: map[*syntax.Element]bool{}, skipped: map[*document.Node]map[string]bool{},
		authored: map[*document.Node]*syntax.Element{}, referentOf: map[*document.Node]*syntax.Element{},
		connectors: map[*syntax.Element]*document.CausalConnector{}, descriptors: map[*syntax.Element]*document.Descriptor{},
		regions: map[*syntax.Element]*document.Region{}, descriptorSwitches: map[*syntax.Element]*document.DescriptorSwitch{},
		referents: map[*syntax.Element]*document.Media{}, reported: map[string]bool{}, voidReferrers: map[*syntax.Element]bool{}}
}

// bind names an imported document's srcs by their path in the App bundle, as the main document's already are.
func (b *binder) bindDocument(imported bool) (*document.Document, []diagnostic.Diagnostic) {
	main := b.root
	if imported {
		b.rebase(main)
	}
	b.rebaseImported(main)
	b.main = b.scopeFor(main)
	body := child(main.Root, "body")
	root := document.NewBody("")
	bound := &document.Document{ID: main.Root.Value("id"), Body: root,
		Rules: map[string]*document.Rule{}, CompositeRules: map[string]*document.CompositeRule{}}
	if body != nil {
		root.ID, root.Path, root.Properties = body.Value("id"), body.Value("id"), properties(body)
		b.composite[root], b.scopeOf[root] = body, b.main
		b.addChildren(root, b.main, body, false)
		b.bindComposite(root)
		b.groupReuse(root)
		bound.Settings = root.SettingsNode()
	}
	bound.Fonts = b.fonts(main)
	bound.Regions, bound.Descriptors = b.declared(main)
	b.checkReferences(main)
	b.checkReuse(main)
	for _, s := range b.scopeOrder {
		name := func(id string) string { return id }
		if s.imported {
			name = func(id string) string { return ImportedRuleID(s.doc.Path, id) }
		}
		indexRules(bound, s.doc, name)
	}
	return bound, b.ds
}

// report places each Diagnostic once, as a Referrer's copy meets the same written fault again.
func (b *binder) report(at syntax.Position, code diagnostic.Code, subject, message string) {
	d := at.Diagnostic(code, subject, message)
	if key := d.Source + d.Message; !b.reported[key] {
		b.reported[key] = true
		b.ds = append(b.ds, d)
	}
}

func (b *binder) skip(parent *document.Node, e *syntax.Element) {
	if b.skipped[parent] == nil {
		b.skipped[parent] = map[string]bool{}
	}
	b.skipped[parent][e.Value("id")] = true
}

// addChildren keeps document order, so a copy of a Referrer's children follows its Referent's.
func (b *binder) addChildren(parent *document.Node, s *scope, composite *syntax.Element, inCopy bool) {
	for _, e := range composite.Children {
		var n *document.Node
		switch e.Name {
		case "media":
			n = b.media(parent, s, e, inCopy)
		case "effect":
			n = b.effect(parent, s, e, inCopy)
		case "context", "switch":
			n = b.compositeNode(parent, s, e, inCopy)
		default:
			continue
		}
		if n == nil {
			if !b.voidReferrers[e] {
				b.skip(parent, e)
			}
			continue
		}
		parent.Children = append(parent.Children, n)
	}
}

func (b *binder) media(parent *document.Node, s *scope, e *syntax.Element, inCopy bool) *document.Node {
	referent, rs, ok := b.referent(s, e)
	if !ok {
		return nil
	}
	written := e
	if referent != nil {
		written = referent
	}
	if b.outside[written] {
		return nil
	}
	m := media(written, b.src(written))
	if !rs.bindDescriptor(m, written) {
		return nil
	}
	n := &document.Node{ID: e.Value("id"), Path: parent.ChildPath(e.Value("id")), Type: document.NodeMedia, Parent: parent, Media: m}
	if referent != nil {
		inherit(m, e, referent)
		m.Referent = b.referentMedia(referent)
		b.referentOf[n] = referent
	} else if !inCopy {
		b.authored[n] = e
	}
	return n
}

// effect binds a sensory effect as a leaf node, so Links, ports and edits reach it like a media (A.3.19 p.150).
func (b *binder) effect(parent *document.Node, s *scope, e *syntax.Element, inCopy bool) *document.Node {
	if b.outside[e] {
		return nil
	}
	m := media(e, "")
	m.EffectType = e.Value("type")
	if !s.bindDescriptor(m, e) {
		return nil
	}
	n := &document.Node{ID: e.Value("id"), Path: parent.ChildPath(e.Value("id")), Type: document.NodeEffect, Parent: parent, Media: m}
	if !inCopy {
		b.authored[n] = e
	}
	return n
}

func (b *binder) referentMedia(e *syntax.Element) *document.Media {
	if m, ok := b.referents[e]; ok {
		return m
	}
	b.referents[e] = media(e, b.src(e))
	return b.referents[e]
}

// compositeNode copies a Referrer's children from its Referent, and reports a copy that would contain itself, A.3.12 p.139.
func (b *binder) compositeNode(parent *document.Node, s *scope, e *syntax.Element, inCopy bool) *document.Node {
	referent, rs, ok := b.referent(s, e)
	if !ok {
		return nil
	}
	written := e
	if referent != nil {
		written = referent
	}
	n := &document.Node{ID: e.Value("id"), Path: parent.ChildPath(e.Value("id")), Type: document.NodeSwitch, Parent: parent}
	if e.Name == "context" {
		n.Type, n.Properties = document.NodeContext, properties(written)
	}
	b.composite[n], b.scopeOf[n] = written, rs
	if referent == nil {
		b.addChildren(n, rs, written, inCopy)
		return n
	}
	if b.copying[referent] {
		refer, _ := e.Attr("refer")
		b.report(refer.At, diagnostic.ReuseRefer, e.Name+".refer",
			fmt.Sprintf("%s %q refers to %q, a composition that contains it", e.Name, n.Path, refer.Value))
		return nil
	}
	b.copying[referent] = true
	defer delete(b.copying, referent)
	b.addChildren(n, rs, written, true)
	return n
}

func (b *binder) bindComposite(n *document.Node) {
	e := b.composite[n]
	if n.Type == document.NodeSwitch {
		b.bindSwitch(n, e)
	} else {
		for _, p := range children(e, "port") {
			n.Ports = append(n.Ports, b.port(n, p))
		}
		for _, l := range children(e, "link") {
			if link, ok := b.link(n, l); ok {
				n.Links = append(n.Links, link)
			}
		}
	}
	for _, c := range n.Children {
		if c.IsComposite() {
			b.bindComposite(c)
		}
	}
}

// component stays silent on a skipped child, as its own fault is already reported.
func (b *binder) component(owner *document.Node, e *syntax.Element, attribute string, code diagnostic.Code, what string) *document.Node {
	attr, written := e.Attr(attribute)
	if !written {
		attr.At = e.At
	}
	if c := owner.Component(attr.Value); c != nil {
		return c
	}
	if !b.skipped[owner][attr.Value] {
		b.report(attr.At, code, e.Name+"."+attribute,
			fmt.Sprintf("%s: %s %q is no child of %s %q", what, attribute, attr.Value, owner.Type, owner.ID))
	}
	return nil
}

func (b *binder) port(owner *document.Node, e *syntax.Element) document.Port {
	p := document.Port{ID: e.Value("id"), Source: e.At.String()}
	if p.Target = b.component(owner, e, "component", diagnostic.PortComponent, fmt.Sprintf("port %q", p.ID)); p.Target == nil {
		return p
	}
	iface, _ := b.interfaceOf(p.Target, e, "port")
	p.Interface = iface
	return p
}

// interfaceOf reads the element's interface attribute as an interface of target, A.3.6.
func (b *binder) interfaceOf(target *document.Node, e *syntax.Element, element string) (document.Interface, bool) {
	attr, written := e.Attr("interface")
	if !written || attr.Value == "" {
		return nil, true
	}
	if iface := b.interfaceNamed(target, attr.Value); iface != nil {
		return iface, true
	}
	code := map[string]diagnostic.Code{"bind": diagnostic.BindInterface, "port": diagnostic.PortInterface, "mapping": diagnostic.MappingInterface}[element]
	b.report(attr.At, code, element+".interface",
		fmt.Sprintf("%s %q declares no interface %q", target.Type, target.ID, attr.Value))
	return document.UnresolvedInterface(attr.Value), false
}

func (b *binder) interfaceNamed(target *document.Node, id string) document.Interface {
	if target.Media != nil {
		for i := range target.Media.Areas {
			if target.Media.Areas[i].ID == id {
				return &target.Media.Areas[i]
			}
		}
		for i := range target.Media.Properties {
			if target.Media.Properties[i].Name == id {
				return &target.Media.Properties[i]
			}
		}
		return nil
	}
	written := b.composite[target]
	interfaces := "port"
	if target.Type == document.NodeSwitch {
		interfaces = "switchPort"
	}
	for _, p := range children(written, interfaces) {
		if p.Value("id") == id {
			if interfaces == "port" {
				return &document.Port{ID: id}
			}
			return &document.SwitchPort{ID: id}
		}
	}
	for i := range target.Properties {
		if target.Properties[i].Name == id {
			return &target.Properties[i]
		}
	}
	return nil
}

func (b *binder) link(owner *document.Node, e *syntax.Element) (*document.Link, bool) {
	l := &document.Link{ID: e.Value("id"), Place: place(e)}
	ok := true
	if xconnector, written := e.Attr("xconnector"); written {
		if l.Connector = b.scopeOf[owner].connector(xconnector.Value); l.Connector == nil {
			if why, ok := b.scopeOf[owner].undeclared(xconnector.Value, connectorBase, "causalConnector"); ok {
				b.report(xconnector.At, diagnostic.UndefinedReference, "link.xconnector", fmt.Sprintf("link %q: %s", l.ID, why))
			}
			ok = false
		}
	}
	for _, p := range children(e, "linkParam") {
		l.LinkParams = append(l.LinkParams, document.LinkParam{Name: p.Value("name"), Value: p.Value("value"), Place: place(p)})
	}
	for _, be := range children(e, "bind") {
		bound := b.bind(owner, be)
		l.Binds = append(l.Binds, bound)
	}
	return l, ok
}

func (b *binder) bind(owner *document.Node, e *syntax.Element) document.Bind {
	bound := document.Bind{Role: e.Value("role"), Component: e.Value("component"),
		Interface: e.Value("interface"), Descriptor: e.Value("descriptor"), Place: place(e)}
	for _, p := range children(e, "bindParam") {
		bound.BindParams = append(bound.BindParams, document.BindParam{Name: p.Value("name"), Value: p.Value("value"), Place: place(p)})
	}
	target := b.component(owner, e, "component", diagnostic.BindComponent, fmt.Sprintf("bind %q", bound.Role))
	if target == nil {
		bound.Void = true
		return bound
	}
	_, ok := b.interfaceOf(target, e, "bind")
	bound.Void = !ok
	return bound
}

// connector binds each causalConnector element once, so links naming it share one pointer.
func (s *scope) connector(ref string) *document.CausalConnector {
	declaring, id := s.declaring(ref, connectorBase)
	if declaring == nil {
		return nil
	}
	cc, ok := declaring.connectors[id]
	if !ok {
		return nil
	}
	if bound, ok := s.b.connectors[cc]; ok {
		return bound
	}
	s.b.connectors[cc] = connector(cc)
	return s.b.connectors[cc]
}

func (b *binder) descriptor(e *syntax.Element) *document.Descriptor {
	if d, ok := b.descriptors[e]; ok {
		return d
	}
	b.descriptors[e] = descriptor(e)
	b.descriptors[e].NamedBy = b.namers[e]
	return b.descriptors[e]
}

func (b *binder) region(e *syntax.Element) *document.Region {
	if e == nil {
		return nil
	}
	if r, ok := b.regions[e]; ok {
		return r
	}
	b.regions[e] = region(e)
	return b.regions[e]
}

// bindSwitch keeps every bindRule, the defaultComponent and every switchPort mapping, A.3.10 pp.134–135.
func (b *binder) bindSwitch(n *document.Node, e *syntax.Element) {
	member := func(e *syntax.Element, attribute string) *document.Node {
		attr, _ := e.Attr(attribute)
		if c := n.Component(attr.Value); c != nil && c != n {
			return c
		}
		if !b.skipped[n][attr.Value] {
			code := map[string]diagnostic.Code{"bindRule": diagnostic.BindRuleConstituent, "defaultComponent": diagnostic.DefaultComponent, "mapping": diagnostic.MappingComponent}[e.Name]
			b.report(attr.At, code, e.Name+"."+attribute,
				fmt.Sprintf("switch %q: %s %q is not a member of the switch", n.ID, attribute, attr.Value))
		}
		return nil
	}
	for _, br := range children(e, "bindRule") {
		c := member(br, "constituent")
		n.BindRules = append(n.BindRules, document.BindRule{RuleID: b.scopeOf[n].ruleID(br.Value("rule")), Constituent: c})
	}
	if dc := child(e, "defaultComponent"); dc != nil {
		n.DefaultComponent = member(dc, "component")
	}
	for _, sp := range children(e, "switchPort") {
		bound := document.SwitchPort{ID: sp.Value("id"), Source: sp.At.String()}
		mapped := map[string]bool{}
		for index, m := range children(sp, "mapping") {
			c := member(m, "component")
			var iface document.Interface
			usable := false
			if c != nil {
				iface, usable = b.interfaceOf(c, m, "mapping")
			}
			if usable && mapped[m.Value("component")] {
				attr, _ := m.Attr("component")
				b.report(attr.At, diagnostic.RepeatedMapping, "mapping.component", fmt.Sprintf(
					"switchPort %q maps component %q more than once; only its first mapping is used", bound.ID, m.Value("component")))
				continue
			}
			if usable {
				mapped[m.Value("component")] = true
			}
			bound.Mappings = append(bound.Mappings, document.Mapping{Index: index, Member: c, Interface: iface})
		}
		n.SwitchPorts = append(n.SwitchPorts, bound)
	}
}

func indexRules(d *document.Document, doc *Document, name func(id string) string) {
	var index func(rules []document.Rule, composites []document.CompositeRule)
	index = func(rules []document.Rule, composites []document.CompositeRule) {
		for i := range rules {
			d.Rules[name(rules[i].ID)] = &rules[i]
		}
		for i := range composites {
			cr := &composites[i]
			d.CompositeRules[name(cr.ID)] = cr
			index(cr.Rules, cr.CompositeRules)
		}
	}
	var rules []document.Rule
	for _, e := range doc.inBases(ruleBase, "rule") {
		rules = append(rules, rule(e))
	}
	var composites []document.CompositeRule
	for _, e := range doc.inBases(ruleBase, "compositeRule") {
		composites = append(composites, compositeRule(e))
	}
	index(rules, composites)
}

// declared binds through the same maps as references, so a used region is one pointer wherever it is read.
func (b *binder) declared(d *Document) ([]*document.Region, []*document.Descriptor) {
	var regions []*document.Region
	var nest func(parent *syntax.Element)
	nest = func(parent *syntax.Element) {
		for _, r := range children(parent, "region") {
			regions = append(regions, b.region(r))
			nest(r)
		}
	}
	for _, rb := range children(d.head(), regionBase) {
		nest(rb)
	}
	var descriptors []*document.Descriptor
	add := func(e *syntax.Element) {
		descriptors = append(descriptors, b.descriptor(e))
		b.main.descriptorRegion(e)
	}
	for _, db := range children(d.head(), descriptorBase) {
		for _, e := range db.Children {
			switch e.Name {
			case "descriptor":
				add(e)
			case "descriptorSwitch":
				for _, inner := range children(e, "descriptor") {
					add(inner)
				}
			}
		}
	}
	return regions, descriptors
}

// namersAcross keeps one namer per kind of element for each descriptor, as only the element decides which rule applies.
func namersAcross(docs []*Document) map[*syntax.Element][]document.Namer {
	namers := map[*syntax.Element][]document.Namer{}
	add := func(e *syntax.Element, n document.Namer) {
		for _, prior := range namers[e] {
			if prior.Element == n.Element {
				return
			}
		}
		namers[e] = append(namers[e], n)
	}
	for _, d := range docs {
		body := child(d.Root, "body")
		if body == nil {
			continue
		}
		s := newBinder(d, nil).scopeFor(d)
		name := func(ref string, n document.Namer) {
			declaring, id := s.declaring(ref, descriptorBase)
			if declaring == nil {
				return
			}
			if ds, ok := declaring.descriptorSwitches[id]; ok {
				for _, inner := range children(ds, "descriptor") {
					add(inner, n)
				}
			} else if e, ok := declaring.descriptors[id]; ok {
				add(e, n)
			}
		}
		elementOf := map[string]string{}
		body.Walk(func(e, _ *syntax.Element) {
			if e.Name == "media" || e.Name == "effect" {
				elementOf[e.Value("id")] = e.Name
				name(e.Value("descriptor"), document.Namer{Element: e.Name, ID: e.Value("id"), Document: d.Path})
			}
		})
		body.Walk(func(e, _ *syntax.Element) {
			if element, ok := elementOf[e.Value("component")]; ok && e.Name == "bind" {
				name(e.Value("descriptor"), document.Namer{Element: element, ID: e.Value("component"), Document: d.Path, ThroughBind: true})
			}
		})
	}
	return namers
}
