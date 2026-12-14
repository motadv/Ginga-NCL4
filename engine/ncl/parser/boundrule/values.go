package boundrule

import (
	"fmt"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/propertyrule"
)

func regionValues(d input, report reporter) {
	for _, r := range d.Regions {
		for _, name := range propertyrule.GeometryNames() {
			if v, ok := r.Geometry()[name]; ok {
				breaksRule(report, propertyrule.Region, r.Place.Of(name), "region", name, name, v)
			}
		}
		if r.ZIndex != nil {
			breaksRule(report, propertyrule.Region, r.Place.Of("zIndex"), "region", "zIndex", "zIndex", *r.ZIndex)
		}
		if r.Location != nil {
			breaksRule(report, propertyrule.Region, r.Place.Of("location"), "region", "location", "location", *r.Location)
		}
	}
}

// descriptorValues reads a descriptor nothing names by the media rule, as only a media takes most descriptorParams (#593).
func descriptorValues(d input, report reporter) {
	for _, desc := range d.Descriptors {
		if v := desc.FocusBorderTransparency; v != "" {
			breaksRule(report, propertyrule.Media, desc.Place.Of("focusBorderTransparency"), "descriptor",
				"focusBorderTransparency", "focusBorderTransparency", v)
		}
		namers := desc.NamedBy
		if len(namers) == 0 {
			namers = []document.Namer{{Element: "media"}}
		}
		for _, p := range desc.DescriptorParams {
			if p.Value == "" {
				continue
			}
			for _, n := range namers {
				element := propertyrule.Media
				if n.Element == "effect" {
					element = propertyrule.Effect
				}
				if _, err := propertyrule.Parse(element, p.Name, p.Value); err != nil {
					report(p.Place.Of("value"), diagnostic.ValueBreaksRule, "descriptorParam.value",
						fmt.Sprintf("%s of <descriptorParam> breaks the %s rule%s: %v", p.Name, element, naming(n), err))
				}
			}
		}
	}
}

func naming(n document.Namer) string {
	if n.ID == "" {
		return ""
	}
	name := fmt.Sprintf("<%s> %q in %s", n.Element, n.ID, n.Document)
	if n.ThroughBind {
		name = "<bind> to " + name
	}
	return ", as " + name + " names it"
}

func propertyValues(d input, report reporter) {
	eachMedia(d, func(m *document.Media) {
		for _, p := range m.Properties {
			if p.Value != "" {
				breaksRule(report, propertyrule.Media, p.Place.Of("value"), "property", "value", p.Name, p.Value)
			}
		}
	})
}

func breaksRule(report reporter, ruleOf propertyrule.Element, at, element, attribute, name, value string) {
	if _, err := propertyrule.Parse(ruleOf, name, value); err != nil {
		report(at, diagnostic.ValueBreaksRule, element+"."+attribute, fmt.Sprintf("%s of <%s> breaks its rule: %v", name, element, err))
	}
}
