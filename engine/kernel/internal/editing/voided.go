package editing

import (
	"fmt"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

type referrer string

const (
	linkReference             referrer = "link"
	portReference             referrer = "port"
	bindRuleReference         referrer = "bindRule"
	defaultComponentReference referrer = "defaultComponent"
	mappingReference          referrer = "mapping"
)

type referenceAt struct {
	key, label string
	referrer   referrer
	reaches    bool
}

// voided compares bound references, so the edit does not duplicate the binder's rules (ADR Void).
func voided(before, after *document.Document) *boundary.Voided {
	previous := map[string]bool{}
	for _, ref := range referencesOf(before) {
		previous[ref.key] = ref.reaches
	}
	result := &boundary.Voided{}
	for _, ref := range referencesOf(after) {
		if !previous[ref.key] || ref.reaches {
			continue
		}
		switch ref.referrer {
		case linkReference:
			result.Links = append(result.Links, ref.label)
		case portReference:
			result.Ports = append(result.Ports, ref.label)
		case bindRuleReference:
			result.BindRules = append(result.BindRules, ref.label)
		case defaultComponentReference:
			result.DefaultComponents = append(result.DefaultComponents, ref.label)
		case mappingReference:
			result.Mappings = append(result.Mappings, ref.label)
		}
	}
	if len(result.Links)+len(result.Ports)+len(result.BindRules)+len(result.DefaultComponents)+len(result.Mappings) == 0 {
		return nil
	}
	return result
}

func referencesOf(d *document.Document) []referenceAt {
	var refs []referenceAt
	if d == nil {
		return refs
	}
	addressing := document.NewAddressing(nil, func(*document.Node) []document.Property { return nil })
	reaches := func(n *document.Node, name string) bool { return len(addressing.Candidates(n, name)) > 0 }
	var walk func(*document.Node)
	walk = func(n *document.Node) {
		add := func(key string, referrer referrer, label string, reaches bool) {
			refs = append(refs, referenceAt{key: n.Path + "\x00" + key, referrer: referrer, label: childPath(n.Path, label), reaches: reaches})
		}
		unnamed := 0
		for i, l := range n.Links {
			key, label := "link/"+l.ID, l.ID
			if label == "" {
				label = fmt.Sprintf("link[%d]", i)
				key = fmt.Sprintf("unnamed[%d]", unnamed)
				unnamed++
			}
			for j, b := range l.Binds {
				add(fmt.Sprintf("%s/bind[%d]", key, j), linkReference, label, !b.Void && reaches(n.Component(b.Component), b.Interface))
			}
		}
		for _, p := range n.Ports {
			add("port/"+p.ID, portReference, p.ID, interfaceReaches(addressing, p.Target, p.Interface))
		}
		for i, br := range n.BindRules {
			label := fmt.Sprintf("bindRule[%d]", i)
			add(label, bindRuleReference, label, br.Constituent != nil)
		}
		add("defaultComponent", defaultComponentReference, "defaultComponent", n.DefaultComponent != nil)
		for _, sp := range n.SwitchPorts {
			for _, m := range sp.Mappings {
				label := fmt.Sprintf("%s/mapping[%d]", sp.ID, m.Index)
				add(label, mappingReference, label, interfaceReaches(addressing, m.Member, m.Interface))
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(d.Body)
	return refs
}

func interfaceName(i document.Interface) string {
	if i == nil {
		return ""
	}
	return i.InterfaceID()
}

func interfaceReaches(ad document.Addressing, n *document.Node, i document.Interface) bool {
	if _, unresolved := i.(document.UnresolvedInterface); unresolved {
		return false
	}
	return len(ad.Candidates(n, interfaceName(i))) > 0
}
