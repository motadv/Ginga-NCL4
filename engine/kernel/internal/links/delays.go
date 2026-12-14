package links

import (
	"slices"
	"strings"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

type delay struct {
	due       time.Time
	scheduled uint64
	action    boundary.LinkAction
}

type heldDelay struct {
	remaining time.Duration
	action    boundary.LinkAction
}

// delays is in run order: by due time, then by when it was scheduled.
type delays []delay

func (d delays) copy() delays { return slices.Clone(d) }

// insert never writes into d's array, which an earlier State may still hold.
func (d delays) insert(at delay) delays {
	i := len(d)
	for i > 0 && d[i-1].due.After(at.due) {
		i--
	}
	return slices.Insert(slices.Clip(d), i, at)
}

func (d delays) cancel(link ref) delays {
	return slices.DeleteFunc(d, func(x delay) bool { return x.action.Link == link })
}

type heldByContext map[string][]heldDelay

func (h heldByContext) copy() heldByContext {
	c := make(heldByContext, len(h))
	for k, v := range h {
		c[k] = slices.Clone(v)
	}
	return c
}

func (h heldByContext) cancel(link ref) {
	for k, v := range h {
		h[k] = slices.DeleteFunc(v, func(x heldDelay) bool { return x.action.Link == link })
	}
}

// Next is the first delay, for the composer to order it against the other modules' work.
func (s State) Next() (boundary.LinkDue, bool) {
	if len(s.delays) == 0 {
		return boundary.LinkDue{}, false
	}
	d := s.delays[0]
	link := d.action.Link
	return boundary.LinkDue{Due: d.due, Scheduled: d.scheduled, Link: strings.Trim(link.Owner+"/"+link.ID, "/")}, true
}

func (s State) schedule(v Reader, r boundary.LinkDelayed) State {
	s.delays = s.delays.insert(delay{due: v.Now().Add(r.Due.Duration()), scheduled: v.WorkScheduled(), action: r.Action})
	return s
}

func (s State) elapse(v Reader) (State, []boundary.Request) {
	if len(s.delays) == 0 {
		return s, nil
	}
	a := s.delays[0].action
	s.delays = slices.Clone(s.delays[1:])
	link, ok := resolve(v, a.Link)
	if !ok {
		return s, nil
	}
	return s, delayedAction(link, a.Place, a.Bind)
}

// hold takes out the delays Link by Link, so a release reschedules each Link's delays together, in document order.
func (s State) hold(v Reader, ctx *document.Node) State {
	if _, paused := s.held[ctx.Path]; paused {
		return s
	}
	var taken []heldDelay
	forEachComposite(ctx, func(k *document.Node) {
		for _, l := range k.Links {
			link := refOf(k, l)
			for _, d := range s.delays {
				if d.action.Link == link {
					taken = append(taken, heldDelay{remaining: d.due.Sub(v.Now()), action: d.action})
				}
			}
			s.delays = s.delays.cancel(link)
		}
	})
	s.held[ctx.Path] = taken
	return s
}

func (s State) release(v Reader, ctx *document.Node) State {
	taken, paused := s.held[ctx.Path]
	if !paused {
		return s
	}
	delete(s.held, ctx.Path)
	for _, h := range taken {
		s.delays = s.delays.insert(delay{due: v.Now().Add(h.remaining), scheduled: v.WorkScheduled(), action: h.action})
	}
	return s
}
