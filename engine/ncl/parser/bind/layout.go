package bind

import (
	"fmt"
	"slices"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser/syntax"
)

type placed struct {
	region    *syntax.Element
	ancestors []*syntax.Element
	device    string
}

// placeRegions keeps the first region of an id, as a region nests inside its ancestors (A.3.4 p.104).
func placeRegions(parent *syntax.Element, ancestors []*syntax.Element, device string, into map[string]placed) {
	for _, r := range children(parent, "region") {
		if _, ok := into[r.Value("id")]; !ok {
			into[r.Value("id")] = placed{r, ancestors, device}
		}
		placeRegions(r, append(slices.Clip(ancestors), r), device, into)
	}
}

func ownLayout(d *Document) map[string]placed {
	layout := map[string]placed{}
	for _, rb := range children(d.head(), regionBase) {
		placeRegions(rb, nil, rb.Value("device"), layout)
	}
	return layout
}

func baseLayout(imports map[string]*Document, rb *syntax.Element, parent []*syntax.Element, device string, into map[string]placed) {
	placeRegions(rb, parent, device, into)
	for _, ib := range children(rb, "importBase") {
		keepPlaced(into, importedRegions(imports, rb, ib, parent, device))
	}
}

func keepPlaced(into, from map[string]placed) {
	for id, p := range from {
		if _, ok := into[id]; !ok {
			into[id] = p
		}
	}
}

// importedRegions grafts an imported regionBase under the importBase's host region, A.3.12 p.138.
func importedRegions(imports map[string]*Document, rb, ib *syntax.Element, parent []*syntax.Element, device string) map[string]placed {
	doc, ok := imports[ib.Value("alias")]
	if !ok {
		return nil
	}
	base := doc.regionBase(ib.Value("baseId"))
	if base == nil {
		return nil
	}
	graft := parent
	if region := ib.Value("region"); region != "" {
		own := map[string]placed{}
		placeRegions(rb, parent, device, own)
		host, ok := own[region]
		if !ok {
			return nil
		}
		graft = append(slices.Clip(host.ancestors), host.region)
	}
	layout := map[string]placed{}
	baseLayout(doc.Imports, base, graft, device, layout)
	return layout
}

// regionBase needs a baseId only when the document writes more than one regionBase, A.3.12 p.138.
func (d *Document) regionBase(baseID string) *syntax.Element {
	bases := children(d.head(), regionBase)
	if baseID == "" {
		if len(bases) == 1 {
			return bases[0]
		}
		return nil
	}
	for _, rb := range bases {
		if rb.Value("id") == baseID {
			return rb
		}
	}
	return nil
}

func (d *Document) aliasLayout() map[string]placed {
	layout := map[string]placed{}
	d.placeAliasLayout(layout, map[*Document]bool{})
	return layout
}

func (d *Document) placeAliasLayout(into map[string]placed, seen map[*Document]bool) {
	if seen[d] {
		return
	}
	seen[d] = true
	keepPlaced(into, ownLayout(d))
	for _, rb := range children(d.head(), regionBase) {
		for _, ib := range children(rb, "importBase") {
			keepPlaced(into, importedRegions(d.Imports, rb, ib, nil, rb.Value("device")))
		}
	}
	bases := d.importedBases()
	for _, alias := range d.aliasesReaching(regionBase) {
		if doc, ok := d.Imports[alias]; ok && bases[alias] != regionBase {
			doc.placeAliasLayout(into, seen)
		}
	}
}

func (s *scope) aliasLayout() map[string]placed {
	if s.aliasRegions == nil {
		s.aliasRegions = s.doc.aliasLayout()
	}
	return s.aliasRegions
}

// descriptorRegion gives ok false for a region naming nothing, so the descriptor's media is skipped.
func (s *scope) descriptorRegion(d *syntax.Element) (placed, bool) {
	attr, written := d.Attr("region")
	if !written || attr.Value == "" {
		return placed{}, true
	}
	alias, id, imported := splitAliasRef(attr.Value)
	var p placed
	var found bool
	if regions, grafted := s.regionImports[alias]; !imported {
		p, found = s.regions[id]
	} else if grafted {
		p, found = regions[id]
	} else if doc, ok := s.doc.Imports[alias]; ok {
		if _, mismatched := s.unreached(attr.Value, regionBase); !mismatched {
			p, found = s.b.scopeFor(doc).aliasLayout()[id]
		}
	}
	if why, ok := s.undeclared(attr.Value, regionBase, "region"); !found && ok {
		s.b.report(attr.At, diagnostic.UndefinedReference, "descriptor.region", fmt.Sprintf("descriptor %q: %s", d.Value("id"), why))
	}
	return p, found
}

func (s *scope) choice(d *syntax.Element) (document.DescriptorChoice, string, bool) {
	p, ok := s.descriptorRegion(d)
	c := document.DescriptorChoice{Descriptor: s.b.descriptor(d), Region: s.b.region(p.region), Device: p.device}
	for _, r := range p.ancestors {
		c.RegionAncestors = append(c.RegionAncestors, s.b.region(r))
	}
	return c, p.device, ok
}

// bindDescriptor gives ok false for a descriptor naming nothing, as a media with no layout cannot be presented.
func (s *scope) bindDescriptor(m *document.Media, e *syntax.Element) bool {
	attr, written := e.Attr("descriptor")
	if !written || attr.Value == "" {
		return true
	}
	declaring, id := s.declaring(attr.Value, descriptorBase)
	if declaring != nil {
		if ds, ok := declaring.descriptorSwitches[id]; ok {
			m.DescriptorSwitch = declaring.descriptorSwitch(ds)
			return true
		}
		if d, ok := declaring.descriptors[id]; ok {
			c, device, ok := declaring.choice(d)
			m.Descriptor, m.Region, m.RegionAncestors, m.Device = c.Descriptor, c.Region, c.RegionAncestors, device
			return ok
		}
	}
	if why, ok := s.undeclared(attr.Value, descriptorBase, "descriptor"); ok {
		s.b.report(attr.At, diagnostic.UndefinedReference, "media.descriptor", fmt.Sprintf("media %q: %s", e.Value("id"), why))
	}
	return false
}

// descriptorSwitch drops a bindRule or default whose descriptor names nothing, A.3.10 p.135.
func (s *scope) descriptorSwitch(ds *syntax.Element) *document.DescriptorSwitch {
	if bound, ok := s.b.descriptorSwitches[ds]; ok {
		return bound
	}
	choose := func(e *syntax.Element, attribute string) (document.DescriptorChoice, bool) {
		attr, _ := e.Attr(attribute)
		d, ok := s.descriptors[attr.Value]
		if !ok {
			s.b.report(attr.At, diagnostic.UndefinedReference, e.Name+"."+attribute,
				fmt.Sprintf("descriptorSwitch %q: no descriptor %q is declared", ds.Value("id"), attr.Value))
			return document.DescriptorChoice{}, false
		}
		c, _, ok := s.choice(d)
		return c, ok
	}
	bound := &document.DescriptorSwitch{ID: ds.Value("id")}
	for _, br := range children(ds, "bindRule") {
		if c, ok := choose(br, "constituent"); ok {
			bound.BindRules = append(bound.BindRules, document.DescriptorBind{RuleID: s.ruleID(br.Value("rule")), Choice: c})
		}
	}
	if dd := child(ds, "defaultDescriptor"); dd != nil {
		if c, ok := choose(dd, "descriptor"); ok {
			bound.Default = &c
		}
	}
	s.b.descriptorSwitches[ds] = bound
	return bound
}
