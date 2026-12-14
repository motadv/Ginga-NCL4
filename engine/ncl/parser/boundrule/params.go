package boundrule

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

type written struct{ name, value string }

func conditionAttrs(sc document.SimpleCondition) []written {
	return []written{{"delay", sc.Delay}, {"eventType", sc.EventType}, {"key", sc.Key}, {"user", sc.User},
		{"transition", sc.Transition}, {"min", sc.Min}, {"max", sc.Max}, {"qualifier", sc.Qualifier}}
}

func actionAttrs(sa document.SimpleAction) []written {
	return []written{{"delay", sa.Delay}, {"eventType", sa.EventType}, {"actionType", sa.ActionType}, {"value", sa.Value},
		{"min", sa.Min}, {"max", sa.Max}, {"qualifier", sa.Qualifier}, {"repeat", sa.Repeat},
		{"repeatDelay", sa.RepeatDelay}, {"duration", sa.Duration}, {"by", sa.By}}
}

type paramCheck struct {
	link     *document.Link
	declared []string
	report   reporter
}

func paramUnsupplied(d input, report reporter) {
	eachLink(d, func(l *document.Link) {
		pc := paramCheck{link: l, report: report}
		for _, p := range l.Connector.ConnectorParams {
			pc.declared = append(pc.declared, p.Name)
		}
		c := l.Connector
		if c.SimpleCondition.Role != "" {
			pc.bound(c.SimpleCondition.Role, "simpleCondition", conditionAttrs(c.SimpleCondition))
		} else {
			pc.compoundCondition(&c.CompoundCondition)
		}
		if c.SimpleAction.Role != "" {
			pc.bound(c.SimpleAction.Role, "simpleAction", actionAttrs(c.SimpleAction))
		} else {
			pc.compoundAction(&c.CompoundAction)
		}
	})
}

func (pc paramCheck) compoundCondition(c *document.CompoundCondition) {
	pc.unbound("compoundCondition", c.Delay)
	for _, sc := range c.SimpleConditions {
		pc.bound(sc.Role, "simpleCondition", conditionAttrs(sc))
	}
	for i := range c.CompoundConditions {
		pc.compoundCondition(&c.CompoundConditions[i])
	}
}

func (pc paramCheck) compoundAction(a *document.CompoundAction) {
	pc.unbound("compoundAction", a.Delay)
	for _, sa := range a.SimpleActions {
		pc.bound(sa.Role, "simpleAction", actionAttrs(sa))
	}
	for i := range a.CompoundActions {
		pc.compoundAction(&a.CompoundActions[i])
	}
}

func (pc paramCheck) linkParams() map[string]bool {
	params := map[string]bool{}
	for _, p := range pc.link.LinkParams {
		params[p.Name] = true
	}
	return params
}

// bound reads a bindParam over the linkParam of the same name, A.3.8 p.124.
func (pc paramCheck) bound(role, element string, attrs []written) {
	for _, b := range pc.link.Binds {
		if b.Role != role {
			continue
		}
		params := pc.linkParams()
		for _, p := range b.BindParams {
			params[p.Name] = true
		}
		for _, a := range attrs {
			if a.name == "value" && pc.bindsAnyName(a.value) {
				continue
			}
			for _, name := range pc.missing(a.value, params) {
				pc.report(pc.link.Place.At, diagnostic.ParamUnsupplied, "link", fmt.Sprintf(
					"%s: parameter $%s in %s of <%s role=%q> has no value for the bind of %q (no <bindParam> or <linkParam>); it acts as not written",
					label(pc.link), name, a.name, element, role, b.Component))
			}
		}
	}
}

func (pc paramCheck) unbound(element, delay string) {
	for _, name := range pc.missing(delay, pc.linkParams()) {
		pc.report(pc.link.Place.At, diagnostic.ParamUnsupplied, "link", fmt.Sprintf(
			"%s: parameter $%s in delay of <%s> has no value (no <linkParam>); it acts as not written", label(pc.link), name, element))
	}
}

func (pc paramCheck) bindsAnyName(value string) bool {
	name, ok := document.AnyNameRole(value)
	return ok && slices.ContainsFunc(pc.link.Binds, func(b document.Bind) bool { return b.Role == name })
}

var paramName = regexp.MustCompile(`^\w+`)

// missing reads the longest declared name after each $, as a parameter may be followed by text.
func (pc paramCheck) missing(s string, params map[string]bool) []string {
	var names []string
	for rest := s; ; {
		i := strings.Index(rest, "$")
		if i < 0 {
			return names
		}
		rest = rest[i+1:]
		name := paramName.FindString(rest)
		for _, d := range pc.declared {
			if len(d) > len(name) && strings.HasPrefix(rest, d) {
				name = d
			}
		}
		if name != "" && !params[name] && !slices.Contains(names, name) {
			names = append(names, name)
		}
		rest = rest[len(name):]
	}
}
