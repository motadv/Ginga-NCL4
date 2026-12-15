package presentation

import (
	"maps"
	"ncl4/engine/kernel/boundary"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

func (c *Control) selectedChildren(node *document.Node) []*document.Node {
	if node.Type == document.NodeSwitch {
		if sel := c.switches.Member(node.Path); sel != nil {
			return []*document.Node{sel}
		}
		return nil
	}
	return node.Children
}

type switchState struct {
	switchSel   map[string]*document.Node
	descrFrozen map[string]bool
}

func (s switchState) copy() switchState {
	return switchState{switchSel: maps.Clone(s.switchSel), descrFrozen: maps.Clone(s.descrFrozen)}
}

func (s switchState) member(path string) *document.Node { return s.switchSel[path] }

// The reader is the driver's, kept out of switchState so it copies.
type switchReads interface {
	evalRule(ruleID string) bool
	anyPresentationActive(path string) bool
}

type switchResolver struct {
	*switchState
	reads switchReads
}

func (c *Control) resolverOver(state *switchState) switchResolver {
	return switchResolver{switchState: state, reads: controlReads{c.readView}}
}

func emptySwitchState() switchState {
	return switchState{switchSel: make(map[string]*document.Node), descrFrozen: make(map[string]bool)}
}

// controlReads defers the control's read type until a choice needs it, and answers through it so calls and views share one answer.
type controlReads struct{ read func() *reading }

func (r controlReads) evalRule(id string) bool { return r.read().evalRule(id) }

func (r controlReads) anyPresentationActive(path string) bool {
	return r.read().anyPresentationActive(path)
}

func (s *switchResolver) SelectSwitch(node *document.Node) *document.Node {
	sel := s.WouldSelect(node)
	if sel != nil {
		s.switchSel[node.Path] = sel
	}
	return sel
}

func (s *switchResolver) Member(path string) *document.Node {
	return s.switchState.member(path)
}

type switchMembers struct{ *switchResolver }

func (s switchMembers) Member(sw *document.Node) *document.Node {
	return s.switchResolver.Member(sw.Path)
}

func (s switchMembers) Select(sw *document.Node) *document.Node { return s.SelectSwitch(sw) }

func (s *switchResolver) WouldSelect(node *document.Node) *document.Node {
	if sel, ok := s.switchSel[node.Path]; ok {
		return sel
	}
	return s.resolveMember(node)
}

func (s *switchResolver) FreezeDescriptor(node *document.Node) bool {
	if node == nil || node.Media == nil {
		return false
	}
	rm := node.Media
	if rm.DescriptorSwitch == nil || s.descrFrozen[node.Path] {
		return false
	}
	choice := s.selectDescriptor(rm.DescriptorSwitch)
	rm.Descriptor, rm.Region, rm.RegionAncestors, rm.Device = choice.Descriptor, choice.Region, choice.RegionAncestors, choice.Device
	s.descrFrozen[node.Path] = true
	return true
}

func (c *Control) freezeDescriptor(n *document.Node) {
	if c.switches.FreezeDescriptor(n) {
		c.runtimeGroupChanged(n)
	}
}

func (s *switchResolver) WouldSelectDescriptor(node *document.Node) *document.Descriptor {
	return s.wouldSelectChoice(node).Descriptor
}

func (s *switchResolver) wouldSelectChoice(node *document.Node) document.DescriptorChoice {
	rm := node.Media
	if rm.DescriptorSwitch == nil || s.descrFrozen[node.Path] {
		return rm.Choice()
	}
	return s.selectDescriptor(rm.DescriptorSwitch)
}

func (s *switchResolver) ReleaseIfIdle(path string) {
	if s.reads.anyPresentationActive(path) {
		return
	}
	delete(s.switchSel, path)
	delete(s.descrFrozen, path)
}

func (s *switchResolver) resolveMember(node *document.Node) *document.Node {
	for _, br := range node.BindRules {
		if br.Constituent != nil && s.reads.evalRule(br.RuleID) {
			return br.Constituent
		}
	}
	return node.DefaultComponent
}

func (s *switchResolver) selectDescriptor(ds *document.DescriptorSwitch) document.DescriptorChoice {
	for _, br := range ds.BindRules {
		if s.reads.evalRule(br.RuleID) {
			return br.Choice
		}
	}
	if ds.Default != nil {
		return *ds.Default
	}
	return document.DescriptorChoice{}
}

type propertyReader interface {
	getProperty(path, name string) string
}

func evaluateRule(id string, bound *document.Document, settingsPath string, reader propertyReader) bool {
	if bound == nil {
		return false
	}
	if r, ok := bound.Rules[id]; ok {
		return evalSimpleRule(r, settingsPath, reader)
	}
	if cr, ok := bound.CompositeRules[id]; ok {
		return evalComposite(cr, settingsPath, reader, map[string]bool{id: true})
	}
	return false
}

func evalSimpleRule(r *document.Rule, settingsPath string, reader propertyReader) bool {
	return document.Compare(reader.getProperty(settingsPath, r.Var), r.Value, r.Comparator)
}

func evalComposite(cr *document.CompositeRule, settingsPath string, reader propertyReader, visiting map[string]bool) bool {
	if len(cr.Rules) == 0 && len(cr.CompositeRules) == 0 {
		return false
	}
	or := cr.Operator == document.OperatorOr
	for i := range cr.Rules {
		if v := evalSimpleRule(&cr.Rules[i], settingsPath, reader); v == or {
			return v
		}
	}
	for i := range cr.CompositeRules {
		child := &cr.CompositeRules[i]
		v := !visiting[child.ID]
		if v {
			visiting[child.ID] = true
			v = evalComposite(child, settingsPath, reader, visiting)
			delete(visiting, child.ID)
		}
		if v == or {
			return v
		}
	}
	return !or
}

func (c *Control) startSwitch(facts boundary.ActionContext, node *document.Node) error {
	sel := c.switches.SelectSwitch(node)
	if sel == nil {
		c.raise(diagnostic.PathEndsNowhere.New(node.Path, "start ignored: the switch selected no member (A.3.10)"))
		return nil
	}
	start := func(a document.AddressedAnchor) error { return c.start(facts, a, 0, 0) }
	return c.acting(sel, string(document.LambdaAnchor), "start", start)
}
