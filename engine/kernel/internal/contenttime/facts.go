package contenttime

import (
	"math"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

const explicitDurProperty = "explicitDur"

type area struct {
	anchor     document.Anchor
	begin, end float64
	hasEnd     bool
	code       bool
}

// facts are a member's content time as its presentation starts: its Main event, explicitDur and areas (A.3.6 pp.117–118).
type facts struct {
	main        document.Anchor
	explicitDur float64
	bounded     bool
	areas       []area
}

func readMemberFacts(v view.Presentation, path string) facts {
	n := v.Node(path)
	var desc *document.Descriptor
	if n != nil && n.Media != nil {
		desc = n.Media.Descriptor
	}
	return buildFacts(n, v.MainEvent(path), v.Property(path, explicitDurProperty), desc)
}

func readFacts(v view.Presentation, f boundary.ContentFacts) facts {
	return buildFacts(v.Node(f.Path), f.Main, f.ExplicitDur, f.Descriptor)
}

func buildFacts(n *document.Node, main document.Anchor, explicitDur string, desc *document.Descriptor) facts {
	out := facts{main: main}
	out.explicitDur, out.bounded = readExplicitDur(explicitDur, desc)
	if n == nil || n.Media == nil {
		return out
	}
	for _, a := range n.Media.Areas {
		begin, _ := document.ParseTime(a.Begin)
		end, hasEnd := document.ParseTime(a.End)
		out.areas = append(out.areas, area{anchor: a.Anchor(), begin: begin, end: end, hasEnd: hasEnd, code: n.Media.Imperative()})
	}
	return out
}

// readExplicitDur reads the property before the Descriptor's parameter and attribute, as a set overrides what the Descriptor gave (A.3.6).
func readExplicitDur(explicitDur string, desc *document.Descriptor) (float64, bool) {
	if d, ok := document.ParseTime(explicitDur); ok {
		return d, true
	}
	if desc == nil {
		return 0, false
	}
	for _, p := range desc.DescriptorParams {
		if p.Name != explicitDurProperty {
			continue
		}
		if d, ok := document.ParseTime(p.Value); ok {
			return d, true
		}
	}
	return document.ParseTime(desc.ExplicitDur)
}

func (f facts) mainBegin() float64 {
	for _, a := range f.areas {
		if a.anchor == f.main {
			return a.begin
		}
	}
	return 0
}

func (f facts) lambdaEnd() float64 {
	if f.bounded {
		return f.explicitDur
	}
	return math.Inf(1)
}

func (f facts) mainEnd() float64 {
	for _, a := range f.areas {
		if a.anchor == f.main {
			return f.areaEnd(a)
		}
	}
	return f.lambdaEnd()
}

func (f facts) areaEnd(a area) float64 {
	if a.hasEnd {
		return a.end
	}
	return f.lambdaEnd()
}

// closes says whether ending the Main event at mainEnd stops a, rather than leaving it to sleep unnotified (A.4.2.9).
func (f facts) closes(a area, action document.Action, mainEnd float64) bool {
	return action == document.Abort || a.code || f.areaEnd(a) <= mainEnd
}

func anchorKey(anchor document.Anchor) document.EventKey {
	return document.EventKey{Anchor: anchor, EventType: document.EventTypePresentation}
}

var lambdaEvent = document.EventKey{EventType: document.EventTypePresentation}
