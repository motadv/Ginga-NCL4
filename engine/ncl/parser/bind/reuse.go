package bind

import (
	"fmt"
	"slices"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser/syntax"
)

// A Referrer at Void has no bound node, while its authored refer remains available to later edits (ADR Void).
func (b *binder) referent(s *scope, e *syntax.Element) (*syntax.Element, *scope, bool) {
	refer, written := e.Attr("refer")
	if !written || refer.Value == "" {
		return nil, s, true
	}
	if alias, _, imported := splitAliasRef(refer.Value); imported && s.doc.importedBases()[alias] != "" {
		b.report(refer.At, diagnostic.ReuseRefer, e.Name+".refer", fmt.Sprintf("%s %q refers to %q, but alias %q imports only a <%s>; reuse needs an <importNCL>",
			e.Name, e.Value("id"), refer.Value, alias, s.doc.importedBases()[alias]))
		return nil, nil, false
	}
	code := diagnostic.VoidRefer
	if rs, id := s.named(refer.Value); rs != nil {
		if found := rs.elements[e.Name][id]; found != nil {
			return found, rs, true
		}
		code = diagnostic.VoidRefer
		for _, elements := range rs.elements {
			if elements[id] != nil {
				code = diagnostic.ReuseRefer
			}
		}
	} else if s.failedImport(refer.Value) {
		return nil, nil, false
	}
	if code == diagnostic.VoidRefer {
		b.voidReferrers[e] = true
	}
	b.report(refer.At, code, e.Name+".refer",
		fmt.Sprintf("%s %q refers to %q, which no <%s> defines", e.Name, e.Value("id"), refer.Value, e.Name))
	return nil, nil, false
}

const focusIndexProperty = "focusIndex"

// inherit drops the Referent's focusIndex (A.3.13 p.140), as a Referrer is "the same node" in all else (A.3.12 p.139).
func inherit(m *document.Media, referrer, referent *syntax.Element) {
	m.ID, m.Refer, m.Instance = referrer.Value("id"), referrer.Value("refer"), referrer.Value("instance")
	inherited := children(referent, "area")
	for _, a := range children(referrer, "area") {
		if !slices.ContainsFunc(inherited, func(own *syntax.Element) bool { return own.Value("id") == a.Value("id") }) {
			m.Areas = append(m.Areas, area(a))
		}
	}
	written := properties(referent)
	m.Properties = inheritedProperties(written)
	for _, p := range properties(referrer) {
		if !slices.ContainsFunc(written, func(own document.Property) bool { return own.Name == p.Name }) {
			m.Properties = append(m.Properties, p)
		}
	}
}

func inheritedProperties(written []document.Property) []document.Property {
	return slices.DeleteFunc(slices.Clone(written), func(p document.Property) bool { return p.Name == focusIndexProperty })
}

// groupReuse gathers the instSame and gradSame Referrers of one Referent into a Reuse group, A.3.12 p.139.
func (b *binder) groupReuse(root *document.Node) {
	medias := treeMedias(root)
	referents := map[*syntax.Element]*document.Node{}
	for _, n := range medias {
		if written, ok := b.authored[n]; ok {
			referents[written] = n
		}
	}
	groups := map[*syntax.Element]*document.ReuseGroup{}
	for _, n := range medias {
		referent := b.referentOf[n]
		if referent == nil || (n.Media.Instance != document.InstanceInstSame && n.Media.Instance != document.InstanceGradSame) {
			continue
		}
		g := groups[referent]
		if g == nil {
			g = &document.ReuseGroup{Referent: referents[referent], Inherited: inheritedProperties(properties(referent))}
			groups[referent] = g
			if g.Referent != nil {
				g.Referent.Group = g
			}
		}
		n.Group = g
	}
	for _, n := range medias {
		if g := n.Group; g != nil {
			g.Members = append(g.Members, n)
		}
	}
}

func treeMedias(n *document.Node) []*document.Node {
	if n.Media != nil {
		return []*document.Node{n}
	}
	var medias []*document.Node
	for _, c := range n.Children {
		medias = append(medias, treeMedias(c)...)
	}
	return medias
}

var nclMIME = map[string]bool{"application/x-ginga-NCL": true, "application/x-ncl-NCL": true}

// checkReuse reads only the document bound as main, as Each binds every other one as its own.
func (b *binder) checkReuse(d *Document) {
	body := child(d.Root, "body")
	if body == nil {
		return
	}
	s := b.scopeFor(d)
	parents := map[*syntax.Element]*syntax.Element{}
	body.Walk(func(e, parent *syntax.Element) { parents[e] = parent })
	type inComposition struct{ referent, composition *syntax.Element }
	first := map[inComposition]string{}
	body.Walk(func(e, parent *syntax.Element) {
		if e.Name == "media" && nclMIME[document.MIME(e.Value("type"), e.Value("src"))] {
			b.checkNCLMedia(e)
			return
		}
		refer, written := e.Attr("refer")
		if !written || refer.Value == "" {
			return
		}
		id := e.Value("id")
		fault := func(why string) {
			b.report(refer.At, diagnostic.ReuseRefer, e.Name+".refer", fmt.Sprintf("%s %q refers to %q, %s", e.Name, id, refer.Value, why))
		}
		if refer.Value == id {
			b.report(refer.At, diagnostic.ReuseRefer, e.Name+".refer", fmt.Sprintf("%s %q refers to itself", e.Name, id))
			return
		}
		referent := s.referentElement(e, refer.Value)
		if referent == nil {
			return
		}
		if chained := referent.Value("refer"); chained != "" {
			fault(fmt.Sprintf("which itself refers to %q; a referrer cannot be reused", chained))
		}
		if parents[referent] == parent {
			fault("declared in the same composition; reuse it from another composition")
		}
		key := inComposition{referent, parent}
		if earlier, ok := first[key]; ok {
			fault(fmt.Sprintf("like %q declared in the same composition; reuse it from another composition", earlier))
		} else {
			first[key] = id
		}
		b.warnIgnored(e, refer.Value, referent)
	})
}

// referentElement gives nil where referent already reported the refer, or a failed import stands in for it.
func (s *scope) referentElement(e *syntax.Element, ref string) *syntax.Element {
	if alias, _, imported := splitAliasRef(ref); imported && s.doc.importedBases()[alias] != "" {
		return nil
	}
	if rs, id := s.named(ref); rs != nil {
		return rs.elements[e.Name][id]
	}
	return nil
}

// checkNCLMedia follows A.3.5 p.117, as a Nested document is presented as a document of its own.
func (b *binder) checkNCLMedia(e *syntax.Element) {
	for _, name := range []string{"refer", "instance"} {
		if a, ok := e.Attr(name); ok {
			b.report(a.At, diagnostic.ReuseRefer, "media."+name, fmt.Sprintf(
				"media %q is an NCL document; it cannot have %s %q (A.3.5 p.117)", e.Value("id"), name, a.Value))
		}
	}
}

// ignoredByReuse are what a Referrer may declare but its reuse ignores, as it inherits all else, A.3.12 p.139.
var ignoredByReuse = map[string]struct{ attributes, children []string }{
	"media":   {attributes: []string{"src", "type", "descriptor", "user"}},
	"context": {children: []string{"port", "property", "media", "effect", "context", "link", "switch", "meta", "metadata"}},
	"switch":  {children: []string{"defaultComponent", "switchPort", "bindRule", "media", "context", "switch"}},
}

func (b *binder) warnIgnored(e *syntax.Element, ref string, referent *syntax.Element) {
	warn := func(at syntax.Position, what string) {
		b.report(at, diagnostic.ReuseIgnores, e.Name+".refer",
			fmt.Sprintf("%s %q refers to %q; %s", e.Name, e.Value("id"), ref, what))
	}
	ignored := ignoredByReuse[e.Name]
	for _, name := range ignored.attributes {
		a, ok := e.Attr(name)
		if !ok || a.Value == "" {
			continue
		}
		what := fmt.Sprintf("its %s %q is ignored (A.3.12)", name, a.Value)
		if name == "descriptor" {
			what += "; give the descriptor on the <bind> that starts it instead (A.4.2.1)"
		}
		warn(a.At, what)
	}
	for _, c := range e.Children {
		if !slices.Contains(ignored.children, c.Name) {
			continue
		}
		what := "its <" + c.Name + ">"
		if n := childName(c); n != "" {
			what += fmt.Sprintf(" %q", n)
		}
		warn(c.At, what+" is ignored (A.3.12)")
	}
	if e.Name != "media" {
		return
	}
	repeated := fmt.Sprintf("is ignored (A.3.12); %q already declares one", referent.Value("id"))
	for _, c := range e.Children {
		key := map[string]string{"area": "id", "property": "name"}[c.Name]
		if key == "" {
			continue
		}
		if slices.ContainsFunc(children(referent, c.Name), func(own *syntax.Element) bool { return own.Value(key) == c.Value(key) }) {
			warn(c.At, fmt.Sprintf("its <%s> %q %s", c.Name, c.Value(key), repeated))
		}
	}
}

func childName(e *syntax.Element) string {
	switch e.Name {
	case "property", "meta":
		return e.Value("name")
	case "defaultComponent":
		return e.Value("component")
	case "bindRule":
		return e.Value("constituent")
	}
	return e.Value("id")
}
