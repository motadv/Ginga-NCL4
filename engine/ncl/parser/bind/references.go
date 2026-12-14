package bind

import (
	"fmt"
	"slices"
	"strings"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/parser/syntax"
)

// reference is one a pointer does not replace, so binding checks that it names something, A.3.12 p.138.
type reference struct {
	element, attribute, base, noun string
	list                           bool
	aliasedOnly                    bool
}

var references = []reference{
	{element: "bind", attribute: "descriptor", base: descriptorBase, noun: "descriptor"},
	{element: "bindRule", attribute: "rule", base: ruleBase, noun: "rule"},
	{element: "descriptor", attribute: "transIn", base: transitionBase, noun: "transition", list: true},
	{element: "descriptor", attribute: "transOut", base: transitionBase, noun: "transition", list: true},
	{element: "media", attribute: "user", base: userBase, noun: "userProfile", aliasedOnly: true},
}

// checkReferences reads only the document bound as main, as Each binds every other one as its own.
func (b *binder) checkReferences(d *Document) {
	s := b.scopeFor(d)
	d.Root.Walk(func(e, _ *syntax.Element) {
		for _, r := range references {
			attr, ok := e.Attr(r.attribute)
			if e.Name != r.element || !ok {
				continue
			}
			refs := []string{attr.Value}
			if r.list {
				refs = strings.Split(attr.Value, ";")
			}
			for _, ref := range refs {
				if ref = strings.TrimSpace(ref); ref != "" {
					s.checkReference(e, attr, r, ref)
				}
			}
		}
	})
}

func (s *scope) checkReference(e *syntax.Element, attr syntax.Attr, r reference, ref string) {
	alias, _, imported := splitAliasRef(ref)
	if r.aliasedOnly && !imported {
		return
	}
	owner := e.Name
	switch {
	case e.Value("id") != "":
		owner = fmt.Sprintf("%s %q", e.Name, e.Value("id"))
	case e.Name == "bind":
		owner = fmt.Sprintf("bind %q", e.Value("role"))
	}
	if declaring, id := s.declaring(ref, r.base); declaring != nil && declaring.doc.declares(r.base, id) {
		return
	}
	why, ok := s.undeclared(ref, r.base, r.noun)
	if !ok {
		return
	}
	if !slices.Contains(s.doc.aliases(), alias) && imported {
		why = fmt.Sprintf("no <importNCL> or <importBase> declares alias %q", alias)
	}
	s.b.report(attr.At, diagnostic.UndefinedReference, e.Name+"."+r.attribute, owner+": "+why)
}
