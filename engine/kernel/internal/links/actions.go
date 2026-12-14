package links

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

type roleAction struct {
	action    document.Action
	eventType string
}

var actionRoles = map[string]roleAction{
	document.RoleStart:             {document.Start, document.EventTypePresentation},
	document.RoleStop:              {document.Stop, document.EventTypePresentation},
	document.RolePause:             {document.Pause, document.EventTypePresentation},
	document.RoleResume:            {document.Resume, document.EventTypePresentation},
	document.RoleAbort:             {document.Abort, document.EventTypePresentation},
	document.RoleSet:               {document.Start, document.EventTypeAttribution},
	document.RoleStartPreparation:  {document.Start, document.EventTypePreparation},
	document.RoleAbortPreparation:  {document.Abort, document.EventTypePreparation},
	document.RolePausePreparation:  {document.Pause, document.EventTypePreparation},
	document.RoleResumePreparation: {document.Resume, document.EventTypePreparation},
}

// actionsOf builds every action at once, as building one reads no runtime state.
func actionsOf(link preparedLink) []boundary.Request {
	w := &walk{link: link}
	cc := link.Connector
	if cc.SimpleAction.Role != "" {
		w.schedule(0, &cc.SimpleAction, nil)
	} else {
		w.compound(&cc.CompoundAction, 0, nil)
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
	w.request(sa, actionRoles[sa.Role], bind, mergeBindParams(link.Params, &link.Binds[bind]))
	return w.raised
}

// An empty place is the connector's own simpleAction, as it has no compoundAction to index.
func actionAt(cc *document.CausalConnector, at []int) *document.SimpleAction {
	if len(at) == 0 {
		return &cc.SimpleAction
	}
	ca := &cc.CompoundAction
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
	return seconds(substituteParams(s, w.link.Params))
}

func (w *walk) schedule(offset boundary.Seconds, sa *document.SimpleAction, at []int) {
	ra, ok := actionRoles[sa.Role]
	if !ok {
		return
	}
	for i := range w.link.Binds {
		b := &w.link.Binds[i]
		if b.Role != sa.Role {
			continue
		}
		p := mergeBindParams(w.link.Params, b)
		if due := offset + seconds(substituteParams(sa.Delay, p)); due > 0 {
			w.raised = append(w.raised, boundary.LinkDelayed{Action: boundary.LinkAction{Link: w.link.ref, Place: at, Bind: i}, Due: due})
		} else {
			w.request(sa, ra, i, p)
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

func (w *walk) request(sa *document.SimpleAction, ra roleAction, i int, p map[string]string) {
	if w.link.Binds[i].Void {
		return
	}
	req := boundary.ActionRequest{
		Address: boundary.Address{Path: w.link.bindPath(i), Interface: w.link.Binds[i].Interface},
		Action:  ra.action, EventType: ra.eventType,
	}
	if ra.action == document.Start && ra.eventType != document.EventTypePreparation {
		req.Repetitions, _ = parseRepeat(substituteParams(sa.Repeat, p))
		req.RepeatDelay = seconds(substituteParams(sa.RepeatDelay, p))
	}
	if ra.eventType == document.EventTypeAttribution {
		var named bool
		if req.Value, req.ValueFrom, named = w.assignedValue(sa.Value, p); !named {
			return
		}
	}
	w.raised = append(w.raised, req)
}

func (w *walk) assignedValue(v string, p map[string]string) (string, *boundary.ValueSource, bool) {
	name, ok := document.AnyNameRole(v)
	if _, param := p[name]; !ok || param {
		return substituteParams(v, p), nil, true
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
