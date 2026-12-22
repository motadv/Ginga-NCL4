package kernel

import (
	"context"
	"errors"
	"maps"
	"runtime/trace"
	"slices"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/contenttime"
	"ncl4/engine/kernel/internal/contextmanager"
	"ncl4/engine/kernel/internal/displayhold"
	"ncl4/engine/kernel/internal/editing"
	"ncl4/engine/kernel/internal/gradualattributions"
	"ncl4/engine/kernel/internal/interaction"
	"ncl4/engine/kernel/internal/links"
	"ncl4/engine/kernel/internal/nclua"
	"ncl4/engine/kernel/internal/nesteddocuments"
	"ncl4/engine/kernel/internal/output"
	"ncl4/engine/kernel/internal/preparation"
	"ncl4/engine/kernel/internal/presentation"
	"ncl4/engine/kernel/internal/remotedevices"
	"ncl4/engine/kernel/internal/settings"
	"ncl4/engine/kernel/view"
)

// State holds each module's own state as a value; a call returns a new State and leaves the one it was given as it was.
type State struct {
	open         bool
	app          boundary.AppID
	port         boundary.Assessment
	presentation presentation.State
	links        links.State
	content      contenttime.State
	gradual      gradualattributions.State
	preparation  preparation.State
	display      displayhold.State
	interaction  interaction.State
	settings     settings.State
	editing      editing.State
	output       output.State
	nclua        nclua.State
	nested       nesteddocuments.State
	remote       remotedevices.State
	context      contextmanager.State
	// children holds one Nested Kernel state per embedding media, keyed by its Composition path in this document.
	children map[string]State
	// body is this document's wire body, the first topic level every Nested node sits under.
	body string
}

func Open(loaded boundary.Loaded) (State, error) {
	return open(loaded, displayhold.Open(loaded.ExpectPlayer))
}

func open(loaded boundary.Loaded, display displayhold.State) (State, error) {
	nested := nesteddocuments.Open(loaded.Document, loaded.Nested)
	own, err := presentation.OpenState(loaded)
	if err != nil {
		return State{}, err
	}
	documents := editing.Empty()
	// A Bundle carries the written graph of every document; a Loaded built by hand may carry none.
	if loaded.Syntax != nil {
		documents, err = editing.Open(loaded.Syntax)
		if err != nil {
			return State{}, err
		}
	}
	linkView := links.New(own.View(view.EmptyKernel{}), nil)
	s := State{open: true, app: loaded.App, port: loaded.Assessment, presentation: own,
		links: links.Open(linkView), content: contenttime.Open(), gradual: gradualattributions.Open(), preparation: preparation.Open(), display: display, interaction: interaction.Open(),
		settings: settings.Open(), editing: documents, output: output.Open(loaded.App), nclua: nclua.Open(loaded.Scripts), nested: nested,
		remote: remotedevices.Open(), context: contextmanager.Open(),
		children: map[string]State{}, body: nested.Body()}
	for _, d := range nested.Documents() {
		if err := s.openChild(d, loaded.Epoch, loaded.Scripts); err != nil {
			return State{}, err
		}
	}
	return s, nil
}

// openChild opens the Kernel state of a Nested document, which starts on the displays its parent has.
func (s *State) openChild(d nesteddocuments.Doc, epoch time.Time, scripts map[string][]byte) error {
	body := d.Body()
	prefix := d.Wire()
	assessment := composeAssessment(s.port, func(path string) string { return underBody(prefix, body, path) })
	child, err := open(boundary.Loaded{App: s.app, Document: d.Document, Nested: d.Children, Syntax: d.Syntax, Epoch: epoch,
		Assessment: assessment, Scripts: scripts}, s.display.Fresh())
	if err != nil {
		return err
	}
	s.children[d.MediaPath] = child
	return nil
}

// composeAssessment names a child's script as the parent publishes it, so a Link's assessment reaches the launched instance.
func composeAssessment(a boundary.Assessment, compose func(string) string) boundary.Assessment {
	if a == nil {
		return nil
	}
	return func(q boundary.ScriptAssessment) (string, bool) {
		q.Launch.Instance.Path = compose(q.Launch.Instance.Path)
		return a(q)
	}
}

// Handle steps a copy the Kernel owns for the call, so its modules step it in place and the State given is never changed.
func Handle(s State, in boundary.Input) (State, boundary.Output) {
	call := openSession(s)
	out := call.handle(in)
	return call.commit(), out
}

// owned copies the bound document too, as Presentation control changes it in place.
func (s State) owned() State {
	if !s.open {
		// A closed State has no modules to step, so the call can use it as it is.
		return s
	}
	return s.Snapshot()
}

// handle ignores inputs while no App is loaded, as dynamic mode's Shell runs before the first currentApp.
func (call *session) handle(in boundary.Input) boundary.Output {
	switch loaded := in.Body.(type) {
	case boundary.Loaded:
		next, err := Open(loaded)
		if err != nil {
			if !call.state.open {
				return boundary.Output{Err: err}
			}
			return boundary.Output{NextDue: call.state.NextDue(), Err: err}
		}
		var out boundary.Output
		if call.state.open {
			out = call.react(boundary.Advance{To: in.At}, boundary.Clear{})
			out = call.clearChildren(in.At, out)
		}
		out.NextDue = next.NextDue()
		call.replace(next)
		return out
	case boundary.Clear:
		if !call.state.open {
			return boundary.Output{}
		}
		out := call.react(boundary.Advance{To: in.At}, boundary.Clear{})
		out = call.clearChildren(in.At, out)
		call.replace(State{})
		return out
	}
	return call.deliverInput(in)
}

// deliverInput sends a path inside a Nested document to its Kernel state in this Reaction, and a display change to every document.
func (call *session) deliverInput(in boundary.Input) boundary.Output {
	if heardByEveryDocument(in.Body) {
		return call.broadcastGlobal(in)
	}
	if call.state.open && len(call.state.children) > 0 {
		if r, ok := in.Body.(boundary.Received); ok {
			// A display change the broker wraps reaches every document, as each has its own presented scene.
			if inner, ok := displayChange(r.Event); ok {
				return call.broadcastDisplay(in, boundary.Input{At: in.At, Body: inner})
			}
		} else if _, ok := displayChange(in.Body); ok {
			return call.broadcastDisplay(in, in)
		}

		if media, path, ok := call.state.nested.Route(inputPath(in.Body)); ok {
			if _, found := call.state.children[media]; found {
				return call.react(boundary.Advance{To: in.At}, boundary.NestedInput{MediaPath: media,
					Input: boundary.Input{At: in.At, Body: withInputPath(in.Body, path)}})
			}
		}
	}
	return call.react(boundary.Advance{To: in.At}, boundary.Deliver{Input: in})
}

// broadcastDisplay gives the parent the display change and passes the same change to every Nested document.
func (call *session) broadcastDisplay(in, childIn boundary.Input) boundary.Output {
	out := call.react(boundary.Advance{To: in.At}, boundary.Deliver{Input: in})
	out = call.deliverToChildren(childIn, out)
	out.Fold()
	return out
}

func displayChange(body boundary.InputBody) (boundary.InputBody, bool) {
	switch body.(type) {
	case boundary.DisplayPresent, boundary.DisplayLeft:
		return body, true
	}
	return nil, false
}

// heardByEveryDocument is an input every Nested document hears: its own device list and users, like its own scene.
func heardByEveryDocument(body boundary.InputBody) bool {
	switch body.(type) {
	case boundary.DevicesChanged, boundary.UsersChanged:
		return true
	}
	return false
}

func (call *session) broadcastGlobal(in boundary.Input) boundary.Output {
	req := in.Body.(boundary.Request)
	out := call.react(boundary.Advance{To: in.At}, req)
	out = call.deliverToChildren(in, out)
	out.Fold()
	return out
}

func (call *session) deliverToChildren(in boundary.Input, out boundary.Output) boundary.Output {
	for _, path := range slices.Sorted(maps.Keys(call.state.children)) {
		child := call.child(path)
		childOut := child.handle(in)
		call.finish(path, child)
		out = call.state.absorbChild(out, &child.state, path, childOut, true)
	}
	return out
}

// absorbChild takes a Nested document's batches, leaving the parent's combined node list to carry its nodes,
// and names each Reaction's cause and every path as the parent publishes them under the media.
func (s *State) absorbChild(out boundary.Output, child *State, media string, childOut boundary.Output, causeIsPath bool) boundary.Output {
	prefix := s.nested.WireUnder(media, child.nested.Body())
	for _, batch := range childOut.Batches {
		messages := batch.Messages[:0]
		for _, m := range batch.Messages {
			if r, ok := m.(boundary.Retained); ok && (r.At.Leaf == boundary.LeafNodes || r.At.Leaf == boundary.LeafHead) {
				continue
			}
			messages = append(messages, composeMessage(child, prefix, m))
		}
		batch.Messages = messages
		under := func(path *string) { *path = underBody(prefix, child.nested.Body(), *path) }
		for i := range batch.Effects {
			under(&batch.Effects[i].Path)
		}
		for i := range batch.PersistentMedia {
			under(&batch.PersistentMedia[i].Path)
		}
		for i, instruction := range batch.Scripts {
			batch.Scripts[i] = child.composeScript(media, instruction)
		}
		if batch.Reaction != nil {
			reaction := *batch.Reaction
			reaction.Cause = child.composeCause(media, causeIsPath, reaction.Cause)
			batch.Reaction = &reaction
		}
		out.Folded = append(out.Folded, batch)
	}
	out.Err = errors.Join(out.Err, childOut.Err)
	if out.NextDue.IsZero() || (!childOut.NextDue.IsZero() && childOut.NextDue.Before(out.NextDue)) {
		out.NextDue = childOut.NextDue
	}
	return out
}

// composeMessage names a message's paths as the parent publishes them under the media.
func composeMessage(child *State, prefix string, m boundary.Message) boundary.Message {
	relative := func(path string) string {
		return underBody(prefix, child.nested.Body(), path)
	}
	switch m := m.(type) {
	case boundary.Retained:
		m.At.Path = relative(m.At.Path)
		return m
	case boundary.PlayerAction:
		m.At.Path = relative(m.At.Path)
		return m
	}
	return m
}

// composeCause names a child's path-bearing cause as the parent places the child under media.
func (s *State) composeCause(media string, causeIsPath bool, c boundary.Cause) boundary.Cause {
	if causeIsPath {
		c.Input = s.composePath(media, c.Input)
	}
	if c.Timer != nil {
		timer := *c.Timer
		timer.Owner = s.composePath(media, timer.Owner)
		c.Timer = &timer
	}
	return c
}

func inputPath(body boundary.InputBody) string {
	switch e := body.(type) {
	case boundary.Received:
		return inputPath(e.Event)
	case boundary.PlayerReport:
		return e.Event.ComponentPath
	case boundary.DisplayTiming:
		return e.Event.ComponentPath
	case boundary.CanvasAnswered:
		return e.Path
	case boundary.ScriptPosted:
		return e.Instance.Path
	case boundary.Act:
		return e.Path
	}
	return ""
}

func withInputPath(body boundary.InputBody, path string) boundary.InputBody {
	switch e := body.(type) {
	case boundary.Received:
		e.Event = withInputPath(e.Event, path)
		// The child names the routed input, not the broker topic the parent heard it on.
		e.Ref = path
		return e
	case boundary.PlayerReport:
		e.Event.ComponentPath = path
		return e
	case boundary.DisplayTiming:
		e.Event.ComponentPath = path
		return e
	case boundary.CanvasAnswered:
		e.Path = path
		return e
	case boundary.ScriptPosted:
		e.Instance.Path = path
		return e
	case boundary.Act:
		e.Path = path
		return e
	}
	return body
}

// clearChildren withdraws each Nested document's projection with its parent's.
func (call *session) clearChildren(at time.Time, out boundary.Output) boundary.Output {
	for _, path := range slices.Sorted(maps.Keys(call.state.children)) {
		childOut := call.child(path).handle(boundary.Input{At: at, Body: boundary.Clear{}})
		mergeOutput(&out, childOut)
	}
	return out
}

func mergeOutput(out *boundary.Output, other boundary.Output) {
	out.Batches = append(out.Batches, other.Batches...)
	out.Err = errors.Join(out.Err, other.Err)
	if out.NextDue.IsZero() || (!other.NextDue.IsZero() && other.NextDue.Before(out.NextDue)) {
		out.NextDue = other.NextDue
	}
}

func ExpireNext(s State) (State, boundary.Output) {
	call := openSession(s)
	out := call.react(boundary.Expire{})
	return call.commit(), out
}

func AdvanceTo(s State, at time.Time) (State, boundary.Output) {
	call := openSession(s)
	out := call.react(boundary.Advance{To: at})
	return call.commit(), out
}

func (s State) NextDue() time.Time {
	if !s.open {
		return time.Time{}
	}
	due, _, _ := s.nextTimer()
	return due
}

// scheduledWork ranks a delay after an edge noting the same count, as content time reserves its token before it schedules.
type scheduledWork struct {
	due   time.Time
	count uint64
	rank  int
	req   boundary.Request
}

func (w scheduledWork) before(o scheduledWork) bool {
	if !w.due.Equal(o.due) {
		return w.due.Before(o.due)
	}
	if w.count != o.count {
		return w.count < o.count
	}
	return w.rank < o.rank
}

// nextTimer is the work due first among content time's edges, the Links module's delays, display and preparation backstops, delayed edits and the ends of Gradual attributions.
func (s State) nextTimer() (time.Time, boundary.Request, bool) {
	var work []scheduledWork
	if due, ok := s.content.Next(); ok {
		work = append(work, scheduledWork{due.Due, due.Scheduled, 1, due})
	}
	if due, ok := s.links.Next(); ok {
		work = append(work, scheduledWork{due.Due, due.Scheduled, 2, due})
	}
	if due, ok := s.display.Next(); ok {
		work = append(work, scheduledWork{due.Due, due.Scheduled, 3, due})
	}
	if due, ok := s.preparation.Next(); ok {
		work = append(work, scheduledWork{due.Due, due.Scheduled, 4, due})
	}
	if due, ok := s.editing.Next(); ok {
		work = append(work, scheduledWork{due.Due, due.Scheduled, 5, due})
	}
	if due, ok := s.gradual.Next(); ok {
		work = append(work, scheduledWork{due.Due, due.Scheduled, 6, due})
	}
	for _, path := range slices.Sorted(maps.Keys(s.children)) {
		if due := s.children[path].NextDue(); !due.IsZero() {
			work = append(work, scheduledWork{due, 0, 7, boundary.NestedDue{MediaPath: path, To: due}})
		}
	}
	if len(work) == 0 {
		return time.Time{}, nil, false
	}
	first := work[0]
	for _, w := range work[1:] {
		if w.before(first) {
			first = w
		}
	}
	return first.due, first.req, true
}

// react queues what each module raises behind its own work, runs the follow-ups it holds, and ends each Reaction it opens.
func (call *session) react(first ...boundary.Request) boundary.Output {
	var out boundary.Output
	if !call.state.open {
		return out
	}
	// The composer's before writes into this Reaction's output, so it stays the same until the Reaction ends.
	call.out = &out
	ctx, task := trace.NewTask(context.Background(), "reaction")
	defer task.End()
	queue := first
	for len(queue) > 0 {
		req := queue[0]
		queue = queue[1:]
		if carry(&out, req) {
			continue
		}
		switch r := req.(type) {
		case boundary.Advance:
			// Each timer runs on its own and Advance comes back after it, as one may schedule work due before the next.
			if due, next, ok := call.state.nextTimer(); ok && !due.After(r.To) {
				queue = slices.Concat([]boundary.Request{next, r}, queue)
				continue
			}
			call.drain(ctx, []boundary.Request{req}, true)
			continue
		case boundary.Expire:
			if _, next, ok := call.state.nextTimer(); ok {
				queue = slices.Concat([]boundary.Request{next}, queue)
			}
			continue
		}
		call.reaction(ctx, req)
	}
	out.NextDue = call.state.NextDue()
	return out
}

// reaction runs one input or due timer with everything it raises, then the follow-ups it asked for, then its end, so the batch goes out once.
func (call *session) reaction(ctx context.Context, req boundary.Request) {
	if r, ok := req.(boundary.Deliver); ok {
		if received, ok := r.Input.Body.(boundary.Received); ok && received.App != call.state.app {
			return
		}
	}
	var cause boundary.Cause
	var before []boundary.Request
	req, cause, call.current.quiet, before = call.openRequest(req)
	call.drain(ctx, before, true)
	call.current.record = &boundary.Batch{App: call.state.app, Reaction: &boundary.Reaction{Now: call.reads().presentation.Now(), Cause: cause}}
	call.work(ctx, req)
	call.catchUp(ctx)
	call.current.record.BackUnhandled = call.current.backOffered && call.current.record.Reaction.Work.LinksFired == 0
	call.current.backOffered = false
	call.drain(ctx, []boundary.Request{boundary.Sealed{Batch: *call.current.record, Quiet: call.current.quiet, Cause: call.current.record.Reaction.Cause.Input}}, true)
	call.current.record = nil
	if call.current.publishNodes {
		call.current.publishNodes = false
		call.drain(ctx, []boundary.Request{boundary.NodesPublished{}}, true)
	}
	if call.current.withdraw {
		call.current.withdraw = false
		call.drain(ctx, []boundary.Request{boundary.Withdraw{}}, true)
	}

	call.out.Fold()
}

// work runs one request with everything it raises, then the follow-ups it asked for.
func (call *session) work(ctx context.Context, req boundary.Request) {
	followUps := call.drain(ctx, []boundary.Request{req}, false)
	// One step answers every follow-up held, as Preparation completes every waiting preparation in one call.
	for len(followUps) > 0 {
		followUps = call.drain(ctx, []boundary.Request{boundary.FollowUpDue{}}, false)
	}
}

// catchUp starts the body at the past instant asked for and runs every timer due since, so the batch carries only the state it reached.
func (call *session) catchUp(ctx context.Context) {
	asked := call.current.catchUp
	if asked == nil {
		return
	}
	call.current.catchUp = nil
	now := call.reads().presentation.Now()
	call.work(ctx, boundary.CatchUpBegan{From: asked.From})
	call.work(ctx, boundary.BodyStartReleased{Interface: asked.Interface})
	for {
		due, next, ok := call.state.nextTimer()
		if !ok || due.After(now) {
			break
		}
		req, _, _, before := call.openRequest(next)
		call.drain(ctx, before, true)
		call.work(ctx, req)
	}
	call.drain(ctx, []boundary.Request{boundary.Advance{To: now}}, true)
	call.work(ctx, boundary.CatchUpEnded{At: now})
}

// waitsForComposer reports a follow-up, which the composer holds until the Reaction's other work is done.
func waitsForComposer(req boundary.Request) bool {
	_, followUp := req.(boundary.FollowUp)
	return followUp
}

// drain holds each FollowUp for its caller, so a follow-up's step sees the Reaction's other work done.
// The composer is built once, so it reads what differs between drains from the session.
func (call *session) drain(ctx context.Context, pending []boundary.Request, runFollowUps bool) []boundary.Request {
	call.followUps, call.runFollowUps = nil, runFollowUps
	call.composer.deliver(ctx, pending)
	return call.followUps
}

// composerRequest runs the rows the table gives the composer itself: it steps a Nested document's Kernel state, or holds a follow-up until the Reaction's other work is done.
func (call *session) composerRequest(ctx context.Context, req boundary.Request) []boundary.Request {
	switch r := req.(type) {
	case boundary.CauseReached:
		if call.current.record != nil {
			call.current.record.Reaction.Cause.Input = r.Object
		}
		return nil
	case boundary.Diagnosed:
		if call.current.record != nil {
			call.current.record.Reaction.Diagnostics = append(call.current.record.Reaction.Diagnostics, r.Diagnostic)
		}
		return nil
	case boundary.LinkWork:
		if call.current.record != nil {
			call.current.record.Reaction.Work.LinksChecked += r.Checked
			call.current.record.Reaction.Work.LinksFired += r.Fired
		}
		return nil
	case boundary.TransitionRecorded:
		if call.current.record != nil {
			call.current.record.Transitions = append(call.current.record.Transitions, r.Transition.Logged())
		}
		return nil
	case boundary.Applied:
		if call.current.record != nil {
			call.current.record.Reaction.Work.Transitions++
			if call.current.depth > 0 {
				call.current.record.Reaction.Work.FollowUps++
			}
			call.current.depth++
		}
		return nil
	case boundary.TransitionDone:
		if call.current.depth > 0 {
			call.current.depth--
		}
		return nil
	case boundary.Clear:
		call.current.withdraw = true
		return nil
	case boundary.RunCatchUp:
		call.current.catchUp = &r
		return nil
	case boundary.CatchUpBegan:
		return call.everyNested(r)
	case boundary.CatchUpEnded:
		return call.everyNested(boundary.Advance{To: r.At}, r)
	case boundary.NestedAdded:
		return call.openAdded(r)
	case boundary.KeySelected:
		call.current.backOffered = r.Key == boundary.BackKey
		return nil
	}
	if waitsForComposer(req) {
		if !call.runFollowUps {
			call.followUps = append(call.followUps, req)
			return nil
		}
		return []boundary.Request{boundary.FollowUpDue{}}
	}
	var raised []boundary.Request
	switch r := req.(type) {
	case boundary.FollowUpDue:
		return []boundary.Request{boundary.PreparationFollowUp{}}
	case boundary.NestedStep:
		trace.WithRegion(ctx, "nesteddocuments", func() { raised = call.stepNested(r, call.out) })
	case boundary.NestedKeyStep:
		trace.WithRegion(ctx, "nesteddocuments", func() { raised = call.keyNested(r, call.out) })
	case boundary.NestedInput:
		trace.WithRegion(ctx, "nesteddocuments", func() { raised = call.inputNested(r, call.out) })
	case boundary.SetNestedProperty:
		trace.WithRegion(ctx, "nesteddocuments", func() { raised = call.setNested(r, call.out) })
	case boundary.NestedDue:
		trace.WithRegion(ctx, "nesteddocuments", func() { raised = call.dueNested(r, call.out) })
	default:
		return nil
	}
	return raised
}

// carry takes a batch or a failure out of the queue and reports whether it did.
func carry(out *boundary.Output, req boundary.Request) bool {
	switch r := req.(type) {
	case boundary.Emit:
		out.Batches = append(out.Batches, r.Batch)
	case boundary.Failed:
		out.Err = errors.Join(out.Err, r.Err)
	default:
		return false
	}
	return true
}

// Copy shares the bound document tree, its path index and the scripts with s; Snapshot copies those too.
func (s State) Copy() State {
	s.presentation, s.links, s.content, s.preparation = s.presentation.Copy(), s.links.Copy(), s.content.Copy(), s.preparation.Copy()
	s.gradual = s.gradual.Copy()
	s.display, s.interaction, s.output = s.display.Copy(), s.interaction.Copy(), s.output.Copy()
	s.settings, s.editing = s.settings.Copy(), s.editing.Copy()
	s.nclua = s.nclua.Copy()
	s.remote, s.context = s.remote.Copy(), s.context.Copy()
	s.nested, s.children = s.nested.Copy(), copyChildren(s.children, func(c State) State { return c.Copy() })
	return s
}

// Snapshot copies the State all the way down, the bound documents included, so a later change to s shows against it.
func (s State) Snapshot() State {
	s.presentation = s.presentation.Clone()
	s.links = s.links.Copy()
	s.content = s.content.Copy()
	s.gradual = s.gradual.Copy()
	s.preparation = s.preparation.Copy()
	s.display = s.display.Copy()
	s.interaction = s.interaction.Copy()
	s.settings = s.settings.Copy()
	s.editing = s.editing.Copy()
	s.output = s.output.Copy()
	s.nclua = s.nclua.Copy()
	s.remote, s.context = s.remote.Copy(), s.context.Copy()
	s.nested, s.children = s.nested.Copy(), copyChildren(s.children, func(c State) State { return c.Snapshot() })
	return s
}

func copyChildren(children map[string]State, copy func(State) State) map[string]State {
	if children == nil {
		return nil
	}
	next := make(map[string]State, len(children))
	for path, child := range children {
		next[path] = copy(child)
	}
	return next
}

// Same reports whether two States hold equal module states.
func (s State) Same(o State) bool { return s.same(o) }

func (s State) same(o State) bool {
	return s.open == o.open && s.app == o.app && equal(s.presentation, o.presentation) && equal(s.links, o.links) && equal(s.content, o.content) && equal(s.gradual, o.gradual) && equal(s.preparation, o.preparation) && equal(s.display, o.display) && equal(s.interaction, o.interaction) && equal(s.settings, o.settings) && equal(s.editing, o.editing) && equal(s.output, o.output) && equal(s.nclua, o.nclua) && equal(s.nested, o.nested) && equal(s.remote, o.remote) && equal(s.context, o.context) && sameChildren(s.children, o.children)
}

// sameChildren leaves the assessment port out, as it is a function the State never changes and only the Shell owns.
func sameChildren(a, b map[string]State) bool {
	if len(a) != len(b) {
		return false
	}
	for path, child := range a {
		other, ok := b[path]
		if !ok {
			return false
		}
		child.port, other.port = nil, nil
		if !child.same(other) {
			return false
		}
	}
	return true
}

// Assessment is the port a Link's read of a script's property goes through.
func (s State) Assessment() boundary.Assessment { return s.port }

func (s State) WithAssessment(a boundary.Assessment) State {
	s.port = a
	return s
}

type Event = view.Event

func (s State) EventState(path string, e Event) string {
	return s.Runtime().StateOfEvent(path, e)
}

func (s State) Occurrences(path string, e Event) int {
	return s.Runtime().OccurrencesOfEvent(path, e)
}

func (s State) Property(path, name string) string {
	return s.Runtime().Property(path, name)
}

// Diff names the first place two States differ, or "" when they are the same.
func (s State) Diff(o State) string {
	return where(s.presentation, o.presentation) + where(s.links, o.links) + where(s.content, o.content) + where(s.gradual, o.gradual) + where(s.preparation, o.preparation) + where(s.display, o.display) + where(s.interaction, o.interaction) + where(s.settings, o.settings) + where(s.editing, o.editing) + where(s.output, o.output) + where(s.nclua, o.nclua) + where(s.nested, o.nested) + where(s.remote, o.remote) + where(s.context, o.context) + diffChildren(s.children, o.children)
}

func diffChildren(a, b map[string]State) string {
	for _, path := range slices.Sorted(maps.Keys(a)) {
		other, ok := b[path]
		if !ok {
			return "[" + path + "] missing"
		}
		child, sibling := a[path], other
		child.port, sibling.port = nil, nil
		if diff := child.Diff(sibling); diff != "" {
			return "[" + path + "]." + diff
		}
	}
	for path := range b {
		if _, ok := a[path]; !ok {
			return "[" + path + "] missing"
		}
	}
	return ""
}
