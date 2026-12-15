package links

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

// actionsOf builds every action at once, as building one reads no runtime state.
func actionsOf(link preparedLink) []boundary.Request {
	w := &walk{link: link}
	connector := link.Connector
	if connector.SimpleAction.Role != "" {
		w.schedule(0, &connector.SimpleAction, nil)
	} else {
		w.compound(&connector.CompoundAction, 0, nil)
	}
	return w.raised
}

// delayedAction builds a delayed action when it runs, so its parameters and Addresses are read then (kernel-and-shell).
func delayedAction(link preparedLink, place []int, bind int) []boundary.Request {
	sa := actionAt(link.Connector, place)
	if sa == nil || bind >= len(link.Binds) || link.Binds[bind].Role != sa.Role {
		return nil
	}
	w := &walk{link: link}
	w.request(sa, bind, link.bindParams(bind))
	return w.raised
}

// An empty place is the connector's own simpleAction, as it has no compoundAction to index.
func actionAt(connector *document.CausalConnector, at []int) *document.SimpleAction {
	if len(at) == 0 {
		return &connector.SimpleAction
	}
	ca := &connector.CompoundAction
	for _, i := range at[:len(at)-1] {
		if i >= len(ca.CompoundActions) {
			return nil
		}
		ca = &ca.CompoundActions[i]
	}
	if last := at[len(at)-1]; last < len(ca.SimpleActions) {
		return &ca.SimpleActions[last]
	}
	return nil
}

type walk struct {
	link   preparedLink
	raised []boundary.Request
}

func (w *walk) linkLevelDelay(s string) boundary.Seconds {
	return seconds(w.link.Params.substitute(s))
}

func (w *walk) schedule(offset boundary.Seconds, sa *document.SimpleAction, at []int) {
	for i := range w.link.Binds {
		if w.link.Binds[i].Role != sa.Role {
			continue
		}
		p := w.link.bindParams(i)
		if due := offset + seconds(p.substitute(sa.Delay)); due > 0 {
			w.raised = append(w.raised, boundary.LinkDelayed{Action: boundary.LinkAction{Link: w.link.ref, Place: at, Bind: i}, Due: due})
		} else {
			w.request(sa, i, p)
		}
	}
}

// A.3.9 p.133 allows only "seq", so every compound action runs in sequence.
func (w *walk) compound(ca *document.CompoundAction, offset boundary.Seconds, at []int) {
	cur := offset
	for i := range ca.SimpleActions {
		sa := &ca.SimpleActions[i]
		w.schedule(cur, sa, append(slices.Clip(at), i))
		cur += w.linkLevelDelay(sa.Delay)
	}
	for i := range ca.CompoundActions {
		nested := &ca.CompoundActions[i]
		cur += w.linkLevelDelay(nested.Delay)
		w.compound(nested, cur, append(slices.Clip(at), i))
	}
}

func (w *walk) request(sa *document.SimpleAction, i int, p paramValues) {
	eventType, action, ok := document.ResolveActionEvent(p.substituteWritten(sa.EventType), p.substituteWritten(sa.ActionType), sa.Role)
	if !ok || w.link.Binds[i].Void {
		return
	}
	req := boundary.ActionRequest{
		Address: boundary.Address{Path: w.link.bindPath(i), Interface: w.link.Binds[i].Interface},
		Action:  action, EventType: eventType,
	}
	if action == document.Start && eventType != document.EventTypePreparation {
		req.Repetitions, _ = parseRepeat(p.substitute(sa.Repeat))
		req.RepeatDelay = seconds(p.substitute(sa.RepeatDelay))
	}
	if eventType == document.EventTypeAttribution {
		var named bool
		if req.Value, req.ValueFrom, named = w.assignedValue(sa.Value, p); !named {
			return
		}
		req.Duration = seconds(p.substitute(sa.Duration))
		req.By = p.substitute(sa.By)
	}
	w.raised = append(w.raised, req)
}

func (w *walk) assignedValue(v string, p paramValues) (string, *boundary.ValueSource, bool) {
	name, ok := document.AnyNameRole(v)
	if !ok || p.has(name) {
		return p.substitute(v), nil, true
	}
	for i := range w.link.Binds {
		if w.link.Binds[i].Role == name {
			if w.link.Binds[i].Void {
				return "", nil, false
			}
			return "", &boundary.ValueSource{Role: name, Address: boundary.Address{Path: w.link.bindPath(i), Interface: w.link.Binds[i].Interface}}, true
		}
	}
	return "", nil, false
}

func seconds(s string) boundary.Seconds {
	if s == "" {
		return 0
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0
	}
	return boundary.Seconds(d.Seconds())
}

// step reads by as a number in the target's unit; "indefinite", or anything else no step can be read from, changes linearly (A.3.14 p.141).

func parseRepeat(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if s == "indefinite" {
		return document.RepeatIndefinite, true
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}
