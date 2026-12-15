package boundrule

import (
	"fmt"
	"strings"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/propertyrule"
)

// instantAttribution warns where the document alone shows a set with duration cannot change gradually (A.3.14 p.141).
func instantAttribution(d input, report reporter) {
	eachSetWithDuration(d, func(l *document.Link, b document.Bind, sa document.SimpleAction, n *document.Node, duration string) {
		if reason := notGradual(n, b.Interface); reason != "" {
			report(b.Place.Of("interface"), diagnostic.InstantAttribution, n.Path+"."+b.Interface,
				fmt.Sprintf("set over %s of %q is assigned at once: %s", duration, b.Interface, reason))
		}
	})
}

// stepUnits warns where the document alone shows a by in a unit its value is not, which runs linearly (#307).
func stepUnits(d input, report reporter) {
	eachSetWithDuration(d, func(l *document.Link, b document.Bind, sa document.SimpleAction, n *document.Node, _ string) {
		if notGradual(n, b.Interface) == "" {
			stepUnit(l, b, sa, n, report)
		}
	})
}

func eachSetWithDuration(d input, visit func(l *document.Link, b document.Bind, sa document.SimpleAction, n *document.Node, duration string)) {
	eachLinkIn(d, func(owner *document.Node, l *document.Link) {
		for _, sa := range actions(l.Connector) {
			for _, b := range l.Binds {
				n := bound(owner, b)
				if b.Role != sa.Role || b.Void || n == nil || n.Media == nil || b.Interface == "" {
					continue
				}
				if eventType, action, ok := resolvedAction(l, b, sa); !ok || eventType != document.EventTypeAttribution || action != document.Start {
					continue
				}
				duration := supplied(l, b, sa.Duration)
				if seconds, ok := document.ParseTime(duration); ok && seconds > 0 {
					visit(l, b, sa, n, duration)
				}
			}
		}
	})
}

func bound(owner *document.Node, b document.Bind) *document.Node {
	if owner.ID == b.Component {
		return owner
	}
	for _, c := range owner.Children {
		if c.ID == b.Component {
			return c
		}
	}
	return nil
}

func notGradual(n *document.Node, property string) string {
	switch {
	case property == string(document.CurrentTimeAnchor):
		return "currentTime moves the content, not a value"
	case n.Type == document.NodeEffect:
		return "only a media's presentation properties change gradually"
	case n.IsSettings():
		return "a settings node's properties change at once"
	case n.Media.Imperative():
		return "an imperative object's script owns its properties"
	case !propertyrule.Gradual(propertyrule.Media, property):
		return "its rule reads no number, length or colour"
	}
	return ""
}

func stepUnit(l *document.Link, b document.Bind, sa document.SimpleAction, n *document.Node, report reporter) {
	value, by := supplied(l, b, sa.Value), supplied(l, b, sa.By)
	if strings.Contains(value, "$") || strings.Contains(by, "$") {
		return
	}
	members := []propertyrule.Member{{Name: b.Interface, Value: value}}
	if propertyrule.Members(b.Interface) != nil {
		var err error
		if members, err = propertyrule.SplitList(b.Interface, value); err != nil {
			return
		}
	}
	for _, m := range members {
		if _, err := propertyrule.Step(by, m.Value); err != nil {
			report(b.Place.At, diagnostic.StepUnit, n.Path+"."+b.Interface,
				fmt.Sprintf("set of %q to %q by %q changes linearly: %v", b.Interface, value, by, err))
			return
		}
	}
}

// resolvedAction reads a simpleAction for one bind, taking a parameter nothing supplies as an attribute not written (A.3.8 p.124).
func resolvedAction(l *document.Link, b document.Bind, sa document.SimpleAction) (string, document.Action, bool) {
	written := func(s string) string {
		if s = supplied(l, b, s); strings.HasPrefix(s, "$") {
			return ""
		}
		return s
	}
	return document.ResolveActionEvent(written(sa.EventType), written(sa.ActionType), sa.Role)
}

// supplied reads an attribute a $name parameter stands for from the bind's bindParam, else the link's linkParam (A.3.9 p.134).
func supplied(l *document.Link, b document.Bind, written string) string {
	name, ok := strings.CutPrefix(strings.TrimSpace(written), "$")
	if !ok {
		return written
	}
	for _, p := range b.BindParams {
		if p.Name == name {
			return p.Value
		}
	}
	for _, p := range l.LinkParams {
		if p.Name == name {
			return p.Value
		}
	}
	return written
}
