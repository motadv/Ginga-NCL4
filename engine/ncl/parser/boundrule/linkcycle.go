package boundrule

import (
	"fmt"
	"strings"
	"time"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// eventTransition names its node by pointer, as a Referrer's copy holds the same ids as its Referent.
type eventTransition struct {
	node                  *document.Node
	component, iface      string
	eventType, transition string
}

type actionEffect struct{ eventType, transition string }

var actionRoleEffects = map[string][]actionEffect{
	document.RoleStart:             {{document.EventTypePresentation, document.TransitionStarts}},
	document.RoleStop:              {{document.EventTypePresentation, document.TransitionStops}},
	document.RoleAbort:             {{document.EventTypePresentation, document.TransitionAborts}},
	document.RolePause:             {{document.EventTypePresentation, document.TransitionPauses}},
	document.RoleResume:            {{document.EventTypePresentation, document.TransitionResumes}},
	document.RoleSet:               {{document.EventTypeAttribution, document.TransitionStarts}, {document.EventTypeAttribution, document.TransitionStops}},
	document.RoleStartPreparation:  {{document.EventTypePreparation, document.TransitionStarts}},
	document.RoleAbortPreparation:  {{document.EventTypePreparation, document.TransitionAborts}},
	document.RolePausePreparation:  {{document.EventTypePreparation, document.TransitionPauses}},
	document.RoleResumePreparation: {{document.EventTypePreparation, document.TransitionResumes}},
}

type instantLink struct {
	link     *document.Link
	name     string
	triggers []eventTransition
	causes   []eventTransition
}

func linkCycle(d input, report reporter) {
	var links []instantLink
	eachLinkIn(d, func(owner *document.Node, l *document.Link) {
		links = append(links, newInstantLink(owner, l, len(links)+1))
	})
	for _, cycle := range linkCycles(links) {
		names := make([]string, len(cycle))
		for i, l := range cycle {
			names[i] = links[l].name
		}
		report(links[cycle[0]].link.Place.At, diagnostic.LinkCycle, "link", fmt.Sprintf(
			"links may cause each other forever within one instant: %s (reaction depth guard will cut it)", strings.Join(names, " → ")))
	}
}

func newInstantLink(owner *document.Node, l *document.Link, position int) instantLink {
	il := instantLink{link: l, name: l.ID}
	if il.name == "" {
		il.name = fmt.Sprintf("unnamed link #%d", position)
	}
	params := linkParamValues(l)
	linkLevelDelayed := func(delay string) bool { return positiveDuration(substituteParams(delay, params)) }
	event := func(b document.Bind, eventType, transition string) eventTransition {
		return eventTransition{owner.Component(b.Component), b.Component, b.Interface, eventType, transition}
	}

	addTriggers := func(sc document.SimpleCondition) {
		et, tr, ok := document.ResolveConditionEvent(sc.EventType, sc.Transition, sc.Role)
		if !ok || linkLevelDelayed(sc.Delay) {
			return
		}
		for _, b := range l.Binds {
			if b.Role == sc.Role {
				il.triggers = append(il.triggers, event(b, et, tr))
			}
		}
	}
	var walkCondition func(c *document.CompoundCondition)
	walkCondition = func(c *document.CompoundCondition) {
		if linkLevelDelayed(c.Delay) {
			return
		}
		for _, sc := range c.SimpleConditions {
			addTriggers(sc)
		}
		for i := range c.CompoundConditions {
			walkCondition(&c.CompoundConditions[i])
		}
	}

	addCauses := func(sa document.SimpleAction) {
		for _, b := range l.Binds {
			if b.Role != sa.Role || positiveDuration(substituteParams(sa.Delay, bindParamValues(params, b))) {
				continue
			}
			for _, e := range actionRoleEffects[sa.Role] {
				il.causes = append(il.causes, event(b, e.eventType, e.transition))
			}
		}
	}
	var walkAction func(a *document.CompoundAction)
	walkAction = func(a *document.CompoundAction) {
		later := false
		for _, sa := range a.SimpleActions {
			if !later {
				addCauses(sa)
			}
			later = later || linkLevelDelayed(sa.Delay)
		}
		for i := range a.CompoundActions {
			ca := &a.CompoundActions[i]
			later = later || linkLevelDelayed(ca.Delay)
			if !later {
				walkAction(ca)
			}
		}
	}

	c := l.Connector
	if c.SimpleCondition.Role != "" {
		addTriggers(c.SimpleCondition)
	} else {
		walkCondition(&c.CompoundCondition)
	}
	if c.SimpleAction.Role != "" {
		addCauses(c.SimpleAction)
	} else {
		walkAction(&c.CompoundAction)
	}
	return il
}

func linkParamValues(l *document.Link) map[string]string {
	params := make(map[string]string, len(l.LinkParams))
	for _, lp := range l.LinkParams {
		params[lp.Name] = lp.Value
	}
	return params
}

func bindParamValues(params map[string]string, b document.Bind) map[string]string {
	merged := make(map[string]string, len(params)+len(b.BindParams))
	for k, v := range params {
		merged[k] = v
	}
	for _, bp := range b.BindParams {
		merged[bp.Name] = bp.Value
	}
	return merged
}

func substituteParams(s string, params map[string]string) string {
	for k, v := range params {
		s = strings.ReplaceAll(s, "$"+k, v)
	}
	return s
}

func positiveDuration(s string) bool {
	d, err := time.ParseDuration(s)
	return err == nil && d > 0
}

// linkCycles reports one shortest cycle per group of links that reach each other, so one loop is one warning.
func linkCycles(links []instantLink) [][]int {
	triggeredBy := make(map[eventTransition][]int)
	for i, l := range links {
		for _, t := range l.triggers {
			triggeredBy[t] = append(triggeredBy[t], i)
		}
	}
	next := make([][]int, len(links))
	for i, l := range links {
		seen := make(map[int]bool)
		for _, c := range l.causes {
			for _, j := range triggeredBy[c] {
				if j == i && !l.leavesStateOf(c) {
					continue
				}
				if !seen[j] {
					seen[j] = true
					next[i] = append(next[i], j)
				}
			}
		}
	}

	reported := make([]bool, len(links))
	var cycles [][]int
	for start := range links {
		if reported[start] {
			continue
		}
		path := shortestCycle(start, next)
		if path == nil {
			continue
		}
		for _, l := range path {
			reported[l] = true
		}
		for other := start + 1; other < len(links); other++ {
			if !reported[other] && shortestPath(start, other, next) != nil && shortestPath(other, start, next) != nil {
				reported[other] = true
			}
		}
		cycles = append(cycles, path)
	}
	return cycles
}

// leavesStateOf tells a link that starts what is occurring, which changes nothing, from one that loops.
func (l instantLink) leavesStateOf(c eventTransition) bool {
	for _, o := range l.causes {
		if o.node == c.node && o.component == c.component && o.iface == c.iface && o.eventType == c.eventType && o.transition != c.transition {
			return true
		}
	}
	return false
}

func shortestCycle(start int, next [][]int) []int {
	for _, first := range next[start] {
		if first == start {
			return []int{start, start}
		}
	}
	var best []int
	for _, first := range next[start] {
		if back := shortestPath(first, start, next); back != nil && (best == nil || len(back) < len(best)) {
			best = back
		}
	}
	if best == nil {
		return nil
	}
	return append([]int{start}, best...)
}

func shortestPath(from, to int, next [][]int) []int {
	parent := map[int]int{from: -1}
	queue := []int{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == to {
			var path []int
			for n := cur; n != -1; n = parent[n] {
				path = append([]int{n}, path...)
			}
			return path
		}
		for _, n := range next[cur] {
			if _, ok := parent[n]; !ok {
				parent[n] = cur
				queue = append(queue, n)
			}
		}
	}
	return nil
}
