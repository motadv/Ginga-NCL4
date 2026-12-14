package conformance_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
)

// wire steps a Kernel and keeps what it published, as a Player and the broker would see it.
type wire struct {
	t        *testing.T
	s        kernel.State
	retained map[boundary.Projected]any
	messages []boundary.Message
	now      float64
}

func onTheWire(t *testing.T, doc string) *wire {
	return &wire{t: t, s: openContractBundle(t, doc), retained: map[boundary.Projected]any{}}
}

func (w *wire) fork() *wire {
	return &wire{t: w.t, s: w.s.Copy(), retained: maps.Clone(w.retained), messages: slices.Clone(w.messages), now: w.now}
}

func (w *wire) take(out boundary.Output) {
	w.t.Helper()
	if out.Err != nil {
		w.t.Fatal(out.Err)
	}
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			w.messages = append(w.messages, m)
			if r, ok := m.(boundary.Retained); ok {
				w.retained[r.At] = r.Value
			}
		}
	}
}

// input hands in and runs the work it leaves due at the same instant, as a preparation with no Player completes then.
func (w *wire) input(seconds float64, in boundary.InputBody) *wire {
	w.t.Helper()
	w.inputOut(seconds, in)
	var out boundary.Output
	w.s, out = kernel.AdvanceTo(w.s, at(seconds))
	w.take(out)
	return w
}

// inputOut hands in alone and returns what its Reaction published.
func (w *wire) inputOut(seconds float64, in boundary.InputBody) boundary.Output {
	w.t.Helper()
	var out boundary.Output
	w.now = seconds
	w.s, out = kernel.Handle(w.s, boundary.Input{At: at(seconds), Body: in})
	w.take(out)
	return out
}

func (w *wire) start(path, anchor string) *wire {
	w.t.Helper()
	return w.input(w.now, boundary.Act{Action: boundary.Start, Path: path, Interface: anchor})
}

func (w *wire) withPlayer() *wire {
	w.t.Helper()
	return w.input(w.now, boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}})
}

func (w *wire) shown(path string, occurrence int) *wire {
	w.t.Helper()
	return w.input(w.now, boundary.DisplayTiming{
		Event:  boundary.AutonomousEvent{ComponentPath: path, EventClass: boundary.PresentationEvent},
		Report: boundary.DisplayReport{Report: boundary.DisplayBegan, Occurrence: occurrence},
	})
}

// prepared is the Player's prepared report for path's object, which completes its preparation.
func (w *wire) prepared(path string) *wire {
	w.t.Helper()
	return w.input(w.now, boundary.PlayerReport{
		Event:  boundary.AutonomousEvent{ComponentPath: path, EventClass: boundary.PreparationEvent},
		Report: boundary.Report{State: boundary.StateSleeping},
	})
}

func onWire(path string) string { return "main/" + path }

func (w *wire) actions(path, event, action string) []boundary.PlayerAction {
	var found []boundary.PlayerAction
	for _, m := range w.messages {
		if a, ok := m.(boundary.PlayerAction); ok && a.At.Path == onWire(path) && a.At.Event == event && a.Action == action {
			found = append(found, a)
		}
	}
	return found
}

func (w *wire) prepares(path string) []string {
	var anchors []string
	for _, a := range w.actions(path, boundary.PreparationEvent, boundary.ActStart) {
		anchors = append(anchors, a.At.Interface)
	}
	return anchors
}

func (w *wire) starts(path string) int {
	return len(w.actions(path, boundary.PresentationEvent, boundary.ActStart))
}

func preparedLeaf(path, anchor string) boundary.Projected {
	return boundary.Projected{Leaf: boundary.LeafPrepared, Path: onWire(path), Interface: anchor, Event: boundary.PreparationEvent}
}

// discards counts the prepared leaf of path's whole content set false, which a DISCARD_PREPARATION reaches the Player as.
func (w *wire) discards(path string) int {
	n := 0
	for _, m := range w.messages {
		if r, ok := m.(boundary.Retained); ok && r.At == preparedLeaf(path, "") && r.Value == false {
			n++
		}
	}
	return n
}

func (w *wire) isPrepared(path, anchor string) bool {
	return w.retained[preparedLeaf(path, anchor)] == true
}

func (w *wire) preparation(path, anchor string) string {
	return w.s.EventState(path, kernel.Event{Interface: anchor, Type: "preparation"})
}

func (w *wire) wantPrepares(path string, want ...string) {
	w.t.Helper()
	if got := w.prepares(path); !slices.Equal(got, want) {
		w.t.Fatalf("PREPAREs of %s name %q, want %q", path, got, want)
	}
}

func (w *wire) wantDiscards(path string, want int) {
	w.t.Helper()
	if got := w.discards(path); got != want {
		w.t.Fatalf("DISCARD_PREPARATIONs of %s = %d, want %d", path, got, want)
	}
}

func (w *wire) wantStarts(path string, want int) {
	w.t.Helper()
	if got := w.starts(path); got != want {
		w.t.Fatalf("STARTs of %s = %d, want %d", path, got, want)
	}
}

func (w *wire) wantPreparation(path, anchor, want string) {
	w.t.Helper()
	if got := w.preparation(path, anchor); got != want {
		w.t.Fatalf("preparation of %s %q is %s, want %s", path, anchor, got, want)
	}
}

func (w *wire) wantPrepared(path, anchor string, want bool) {
	w.t.Helper()
	if got := w.isPrepared(path, anchor); got != want {
		w.t.Fatalf("%s %q prepared = %v, want %v", path, anchor, got, want)
	}
}

// actionLinks has each trigger media, once it begins, act on a preparation of a sibling: "<role>-<id>" for the whole media, "<role>-<id>-<anchor>" for an area.
func actionLinks(targets ...string) (connectors, media string) {
	roles := []string{"startPreparation", "abortPreparation"}
	for _, role := range roles {
		connectors += `<causalConnector id="` + role + `"><simpleCondition role="onBegin"/><simpleAction role="` + role + `"/></causalConnector>`
	}
	for _, target := range targets {
		component, anchor, _ := strings.Cut(target, "#")
		for _, role := range roles {
			id := role + "-" + component
			bind := `<bind role="` + role + `" component="` + component + `"`
			if anchor != "" {
				id += "-" + anchor
				bind += ` interface="` + anchor + `"`
			}
			media += `<media id="` + id + `" src="trigger.png"/><link xconnector="` + role + `"><bind role="onBegin" component="` + id + `"/>` + bind + `/></link>`
		}
	}
	return connectors, media
}

// trigger is the path of the media that acts with role on member's preparation.
func trigger(role, member string) string {
	if dir, id, nested := strings.Cut(member, "/"); nested {
		return dir + "/" + role + "-" + id
	}
	return role + "-" + member
}

const anchorPreparationBody = `<media id="clip" src="clip.mp4"><area id="a1" begin="2s" end="5s"/><area id="a2" begin="6s" end="9s"/></media>
<media id="afterA1" src="afterA1.png"/><media id="afterClip" src="afterClip.png"/><media id="abortedA1" src="abortedA1.png"/>
<link xconnector="onEndPreparation"><bind role="onEndPreparation" component="clip" interface="a1"/><bind role="start" component="afterA1"/></link>
<link xconnector="onEndPreparation"><bind role="onEndPreparation" component="clip"/><bind role="start" component="afterClip"/></link>
<link xconnector="onAbortPreparation"><bind role="onAbortPreparation" component="clip" interface="a1"/><bind role="start" component="abortedA1"/></link>`

const onEndPreparationConnectors = `<causalConnector id="onEndPreparation"><simpleCondition role="onEndPreparation"/><simpleAction role="start"/></causalConnector>
<causalConnector id="onAbortPreparation"><simpleCondition role="onAbortPreparation"/><simpleAction role="start"/></causalConnector>`

func anchorPreparationDoc() string {
	connectors, triggers := actionLinks("clip", "clip#a1", "clip#a2")
	return `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>` + onEndPreparationConnectors + connectors +
		`</connectorBase></head><body id="main">` + anchorPreparationBody + triggers + `</body></ncl>`
}

// A.4.2.10 p.183: starting an area's preparation prepares only that area, and its PREPARE loads from the area's begin.
func TestKernelPreparingAnAreaPreparesOnlyThatArea(t *testing.T) {
	w := onTheWire(t, anchorPreparationDoc()).start("startPreparation-clip-a1", "")

	w.wantPrepares("clip", "a1")
	w.wantPrepared("clip", "a1", true)
	w.wantPrepared("clip", "", false)
	w.wantStarts("afterA1", 1)
	w.wantStarts("afterClip", 0)
}

// A.4.2.10 p.184: a start on another anchor aborts an occurring preparation, with no discard sent.
func TestKernelAnotherAnchorAbortsAnOccurringPreparation(t *testing.T) {
	w := onTheWire(t, anchorPreparationDoc()).withPlayer().start("startPreparation-clip-a1", "")
	w.shown("startPreparation-clip-a1", 0)
	w.wantPreparation("clip", "a1", "occurring")
	w.start("startPreparation-clip-a2", "").shown("startPreparation-clip-a2", 0)

	w.wantPreparation("clip", "a1", "sleeping")
	w.wantPreparation("clip", "a2", "occurring")
	w.wantStarts("abortedA1", 1)
	w.wantPrepares("clip", "a1", "a2")
	w.wantDiscards("clip", 0)

	w.prepared("clip")
	w.wantPrepared("clip", "a2", true)
	w.wantPrepared("clip", "a1", false)
	w.wantStarts("afterA1", 0)
}

// A.4.2.10 p.184: a start on another anchor unprepares a completed preparation, with no aborts from sleeping.
func TestKernelAnotherAnchorUnpreparesACompletedPreparation(t *testing.T) {
	w := onTheWire(t, anchorPreparationDoc()).start("startPreparation-clip-a1", "").start("startPreparation-clip", "")

	w.wantPrepared("clip", "a1", false)
	w.wantPrepared("clip", "", true)
	w.wantStarts("abortedA1", 0)
	w.wantPrepares("clip", "a1", "")
	w.wantDiscards("clip", 0)
}

// A.4.2.10 p.184: a start of a preparation under way is ignored.
func TestKernelAStartOfAnAnchorBeingPreparedIsIgnored(t *testing.T) {
	w := onTheWire(t, anchorPreparationDoc()).withPlayer().start("afterClip", "").shown("afterClip", 0)
	w.start("startPreparation-clip-a1", "").shown("startPreparation-clip-a1", 0)
	w.input(1, boundary.Act{Action: boundary.Stop, Path: "startPreparation-clip-a1"})
	w.start("startPreparation-clip-a1", "").shown("startPreparation-clip-a1", 1)

	w.wantPrepares("clip", "a1")
	w.wantStarts("abortedA1", 0)
}

// A.4.2.10 p.184: a presentation start of another anchor invalidates the prepared one and prepares its own.
func TestKernelAPresentationStartOfAnotherAnchorInvalidatesIt(t *testing.T) {
	w := onTheWire(t, anchorPreparationDoc()).start("startPreparation-clip-a1", "").start("clip", "a2")

	w.wantPrepared("clip", "a1", false)
	w.wantPrepares("clip", "a1", "a2")
	starts := w.actions("clip", boundary.PresentationEvent, boundary.ActStart)
	if len(starts) != 1 || starts[0].At.Interface != "a2" || starts[0].From != 6 {
		t.Fatalf("STARTs of clip = %+v, want one of a2 from 6", starts)
	}
}

// A.4.2.10 p.183: a presentation start of the prepared anchor takes effect with no new preparation.
func TestKernelAPresentationStartOfThePreparedAnchorReusesIt(t *testing.T) {
	w := onTheWire(t, anchorPreparationDoc()).start("startPreparation-clip-a1", "").start("clip", "a1")

	w.wantPrepares("clip", "a1")
	w.wantPrepared("clip", "a1", true)
}

// A copy keeps its preparations, so invalidating one in the copy leaves the other prepared.
func TestKernelPreparationStaysOnItsSideOfACopy(t *testing.T) {
	w := onTheWire(t, anchorPreparationDoc()).start("startPreparation-clip-a1", "")
	c := w.fork().start("startPreparation-clip-a2", "")
	c.wantPrepared("clip", "a1", false)

	w.start("clip", "a1")
	w.wantPrepares("clip", "a1")
	w = w.fork().start("startPreparation-clip-a2", "")
	if c.s.Same(w.s) {
		t.Fatal("a presented clip and a sleeping one compare the same")
	}
	c.start("clip", "a1")
	c.wantPrepares("clip", "a1", "a2", "a1")
}

const releaseDoc = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>%s</connectorBase></head>
<body id="main"><port id="pCtx" component="ctx"/><port id="pBodyImg" component="bodyImg"/>
<media id="bodyImg" src="bodyImg.png"/>
<context id="ctx"><port id="pImg" component="img"/><port id="pClip" component="clip"/><port id="pInner" component="inner"/>
<media id="img" src="img.png"/><media id="clip" src="clip.mp4"/><media id="other" src="other.mp4"/>
<context id="inner"><port id="pInnerImg" component="innerImg"/><media id="innerImg" src="innerImg.png"/></context>%s</context>
<context id="idle"><media id="later" src="later.mp4"/>%s</context>%s
</body></ncl>`

func releaseWire(t *testing.T) *wire {
	connectors, inCtx := actionLinks("other")
	_, inIdle := actionLinks("later")
	doc := strings.Replace(releaseDoc, "%s", connectors, 1)
	doc = strings.Replace(doc, "%s", inCtx, 1)
	doc = strings.Replace(doc, "%s", inIdle, 1)
	doc = strings.Replace(doc, "%s", "", 1)
	return onTheWire(t, doc)
}

// releasedWithPlayer runs the release document with every start shown, so a preparation completes only on the Player's report.
func releasedWithPlayer(t *testing.T) *wire {
	w := releaseWire(t).withPlayer().input(0, boundary.Run{})
	for _, path := range []string{"bodyImg", "ctx/img", "ctx/clip", "ctx/inner/innerImg"} {
		w.shown(path, 0)
	}
	return w
}

// A.4.2.10 p.183: the buffer stays after the preparation, so a restart in a running context is not prepared again.
func TestKernelARestartInARunningContextIsNotPreparedAgain(t *testing.T) {
	w := releaseWire(t).input(0, boundary.Run{})
	w.input(1, boundary.Act{Action: boundary.Stop, Path: "ctx/clip"}).start("ctx/clip", "")

	w.wantPrepares("ctx/clip", "")
	w.wantStarts("ctx/clip", 2)
	wantPresentation(t, w.s, "ctx/clip", "occurring")
}

// A.3.9 p.126: a context's end releases its media's buffers and aborts a preparation under way; one outside it stays.
func TestKernelAContextsStopReleasesItsMedia(t *testing.T) {
	w := releasedWithPlayer(t).start("ctx/startPreparation-other", "").shown("ctx/startPreparation-other", 0)
	w.wantPreparation("ctx/other", "", "occurring")
	w.input(1, boundary.Act{Action: boundary.Stop, Path: "ctx"})

	for _, path := range []string{"ctx/inner/innerImg", "ctx/img", "ctx/clip", "ctx/other"} {
		w.wantDiscards(path, 1)
	}
	w.wantDiscards("bodyImg", 0)
	w.wantPreparation("ctx/other", "", "sleeping")
	if n := w.s.Occurrences("ctx/other", kernel.Event{Type: "preparation"}); n != 0 {
		t.Fatalf("other's preparation occurred %d times, want 0 (it aborts)", n)
	}
	w.wantPrepared("bodyImg", "", true)
}

// A.3.9 p.126, A.3.12 p.139: aborting the context stops a start that waits for its display, so nothing holds its buffer.
func TestKernelAContextsAbortReleasesAWaitingStartsPreparation(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).withPlayer()
	w.start("gradA/ga", "")
	w.input(w.now, boundary.Act{Action: boundary.Abort, Path: "gradA"})

	w.wantPrepared("show", "", false)
	w.wantDiscards("show", 1)
}

// A.4.2.10 p.183: buffered content stays after the preparation, so stopping a start that waits keeps it for the next start.
func TestKernelAStoppedWaitingStartKeepsItsPreparation(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).withPlayer()
	w.start("gradA/ga", "")
	w.prepared("show")
	w.input(w.now, boundary.Act{Action: boundary.Stop, Path: "gradA/ga"})

	w.wantPrepared("gradA/ga", "", true)
	w.wantDiscards("show", 0)
	w.start("inA/a", "")
	w.wantPrepares("show", "")
}

// A.3.9 p.126: a preparation made while its parent is idle lasts until the body ends.
func TestKernelAPreparationMadeWhileItsParentIsIdleLastsUntilTheBodyEnds(t *testing.T) {
	w := releasedWithPlayer(t).start("idle/startPreparation-later", "").shown("idle/startPreparation-later", 0)
	w.prepared("idle/later").start("idle/later", "").shown("idle/later", 0)

	w.input(1, boundary.Act{Action: boundary.Stop, Path: "idle"})
	w.wantPrepared("idle/later", "", true)
	w.input(2, boundary.Act{Action: boundary.Stop, Path: "main"})
	w.wantPrepared("idle/later", "", false)
	w.wantDiscards("idle/later", 1)
}

// A.3.9 p.126: clearing the App releases every preparation.
func TestKernelClearingReleasesEveryPreparation(t *testing.T) {
	w := releasedWithPlayer(t).start("idle/startPreparation-later", "").shown("idle/startPreparation-later", 0).prepared("idle/later")
	w.input(1, boundary.Clear{})

	for _, path := range []string{"bodyImg", "ctx/img", "ctx/clip", "ctx/inner/innerImg", "idle/later"} {
		w.wantDiscards(path, 1)
	}
}

// A.3.9 p.126: a context's abort aborts its media and releases their buffers.
func TestKernelAContextsAbortReleasesItsMedia(t *testing.T) {
	w := releasedWithPlayer(t).input(1, boundary.Act{Action: boundary.Abort, Path: "ctx"})

	for _, path := range []string{"ctx/img", "ctx/clip", "ctx/inner/innerImg"} {
		if len(w.actions(path, boundary.PresentationEvent, boundary.ActAbort)) != 1 {
			t.Fatalf("%s was not aborted", path)
		}
		w.wantDiscards(path, 1)
	}
}

func reusePreparationDoc() string {
	connectors, triggers := actionLinks("show")
	_, inA := actionLinks("a")
	_, inGradA := actionLinks("ga")
	_, inGradB := actionLinks("gb")
	card := func(id string) string {
		return `<media id="` + id + `Ready" src="card.png"/><link xconnector="onEndPreparation"><bind role="onEndPreparation" component="` + id +
			`"/><bind role="start" component="` + id + `Ready"/></link>`
	}
	return `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>` + onEndPreparationConnectors + connectors +
		`</connectorBase></head><body id="main"><media id="show" src="show.mp4"/>` + card("show") +
		`<context id="inA"><media id="a" refer="show" instance="instSame"/>` + card("a") + inA + `</context>` +
		`<context id="gradA"><media id="ga" refer="show" instance="gradSame"/>` + card("ga") + inGradA + `</context>` +
		`<context id="gradB"><media id="gb" refer="show" instance="gradSame"/>` + card("gb") + inGradB + `</context>` + triggers + `</body></ncl>`
}

func (w *wire) wantCards(ready ...string) {
	w.t.Helper()
	for _, card := range []string{"showReady", "inA/aReady", "gradA/gaReady", "gradB/gbReady"} {
		if got, want := w.starts(card), slices.Contains(ready, card); (got == 1) != want {
			w.t.Fatalf("%s started %d times, want ready %v", card, got, want)
		}
	}
}

func (w *wire) prepare(member string) *wire {
	w.t.Helper()
	return w.start(trigger("startPreparation", member), "")
}

func (w *wire) abortPreparation(member string) *wire {
	w.t.Helper()
	return w.start(trigger("abortPreparation", member), "")
}

// prepareShown prepares member with a Player, showing the trigger that asks for it.
func (w *wire) prepareShown(member string) *wire {
	w.t.Helper()
	path := trigger("startPreparation", member)
	return w.start(path, "").shown(path, 0)
}

func (w *wire) abortShown(member string) *wire {
	w.t.Helper()
	path := trigger("abortPreparation", member)
	return w.start(path, "").shown(path, 0)
}

// A.3.12 p.139: the shared instance is prepared once, and every member starting with it ends its preparation.
func TestKernelReuseImplicitPreparationNotifiesEveryStartingMember(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).start("gradA/ga", "")

	w.wantPrepares("show", "")
	w.wantCards("showReady", "inA/aReady", "gradA/gaReady")
}

// A.3.12 p.139: an explicit preparation fills the buffer the whole group shares.
func TestKernelReuseExplicitPrepareFillsTheSharedBuffer(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).prepare("gradA/ga")
	w.wantPrepares("show", "")
	w.wantCards("gradA/gaReady")

	w.start("inA/a", "")
	w.wantPrepares("show", "")
	w.wantStarts("show", 1)
	w.wantCards("gradA/gaReady")
}

// A.3.12 p.139: a second member's preparation finds the buffer loaded and sends no PREPARE.
func TestKernelReuseSecondPrepareSendsNoPrepare(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).prepare("gradA/ga").prepare("gradB/gb")

	w.wantPrepares("show", "")
	w.wantCards("gradA/gaReady", "gradB/gbReady")
}

// A.3.12 p.139: a member joining a presented instance has no preparation.
func TestKernelReuseLateJoinHasNoPreparation(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).start("inA/a", "").start("gradB/gb", "")

	w.wantPrepares("show", "")
	w.wantCards("showReady", "inA/aReady")
}

// A.3.12 p.139: aborting an unprepared member's preparation keeps the buffer another holds.
func TestKernelReuseAbortPreparationOnAnUnpreparedMemberKeepsTheBuffer(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).prepare("gradA/ga").abortPreparation("gradB/gb")

	w.wantDiscards("show", 0)
	w.start("gradB/gb", "")
	w.wantPrepares("show", "")
	w.wantCards("gradA/gaReady")
}

// A.3.12 p.139: once the buffer is discarded, a start prepares it again.
func TestKernelReuseAStartAfterADiscardPreparesAgain(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).prepare("gradA/ga").abortPreparation("gradA/ga")

	w.wantDiscards("show", 1)
	w.start("gradB/gb", "")
	w.wantPrepares("show", "", "")
	w.wantCards("gradA/gaReady", "showReady", "inA/aReady", "gradB/gbReady")
}

// A.3.12 p.139: the buffer of a presented instance stays, whichever member's preparation is aborted.
func TestKernelReuseAbortPreparationWhilePresentedChangesNothing(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).start("inA/a", "").abortPreparation("inA/a").abortPreparation("gradB/gb")

	w.wantDiscards("show", 0)
	w.wantPrepared("inA/a", "", true)
}

// A.3.12 p.139: the buffer goes only with the last member holding it.
func TestKernelReuseTheLastReleaseDiscardsTheBuffer(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).prepare("gradA/ga").prepare("gradB/gb").abortPreparation("gradA/ga")

	w.wantDiscards("show", 0)
	w.wantPrepared("gradB/gb", "", true)
	w.abortPreparation("gradB/gb")
	w.wantDiscards("show", 1)
}

// A.3.12 p.139: a Player's report after the buffer was discarded leaves it empty.
func TestKernelReuseAStopsAfterADiscardLeavesTheBufferEmpty(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).withPlayer().prepareShown("gradA/ga").abortShown("gradA/ga").prepared("show")

	w.wantDiscards("show", 1)
	w.wantCards()
	w.start("inA/a", "")
	w.wantPrepares("show", "", "")
}

// A.3.12 p.139: one report of the shared object completes every member preparing it.
func TestKernelReuseAStopsReportCompletesEveryPreparingMember(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).withPlayer().prepareShown("show").prepareShown("gradA/ga").prepareShown("gradB/gb")
	w.wantCards()

	w.prepared("show")
	w.wantCards("showReady", "gradA/gaReady", "gradB/gbReady")
}

// A.3.12 p.139: a report completes only the members preparing.
func TestKernelReuseAStopsReportLeavesAMemberNotPreparing(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).withPlayer().prepareShown("gradA/ga").prepared("show")

	w.wantCards("gradA/gaReady")
	w.wantPreparation("gradB/gb", "", "sleeping")
}

// A.3.12 p.139: a member still preparing holds the buffer another's abort would discard.
func TestKernelReuseAPreparingMemberHoldsTheBuffer(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).withPlayer().prepareShown("gradA/ga").prepareShown("gradB/gb").abortShown("gradB/gb")
	w.wantDiscards("show", 0)

	w.prepared("show")
	w.wantCards("gradA/gaReady")
	w.abortShown("gradA/ga")
	w.wantDiscards("show", 1)
}

// A.3.9 p.132: a preparation action names a media; one naming a composition is ignored and explained to the author.
func TestKernelAPreparationOfACompositionIsDiagnosed(t *testing.T) {
	connectors, triggers := actionLinks("ctx")
	doc := `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>` + connectors +
		`</connectorBase></head><body id="main"><context id="ctx"><media id="m" src="m.png"/></context>` + triggers + `</body></ncl>`
	w := onTheWire(t, doc)
	out := w.inputOut(0, boundary.Act{Action: boundary.Start, Path: "startPreparation-ctx"})

	wantTimingDiagnostic(t, out, "preparation-not-media", diagnostic.Warn, "ctx")
	w.wantPreparation("ctx", "", "sleeping")
}

// A.3.12 p.139, A.4.2.10 p.184, main-player-timing: a start waiting for its display keeps the buffer it will present from, though the document starts again and drops the preparations.
func TestKernelAWaitingStartKeepsItsBuffer(t *testing.T) {
	w := onTheWire(t, reusePreparationDoc()).withPlayer().start("gradA/ga", "")
	w.input(w.now, boundary.Edit{Command: boundary.CommandStartDocument})

	w.wantDiscards("show", 0)
}

// A.4.2.10 p.184: an abortPreparation leaves the buffer a presentation uses, and says so at Debug.
func TestKernelAnAbortPreparationOfAPresentedMediaIsDiagnosed(t *testing.T) {
	w := onTheWire(t, anchorPreparationDoc()).start("clip", "")
	out := w.inputOut(1, boundary.Act{Action: boundary.Start, Path: "abortPreparation-clip"})

	wantTimingDiagnostic(t, out, "transition-ignored", diagnostic.Debug, "clip")
	w.wantDiscards("clip", 0)
	w.wantPrepared("clip", "", true)
}
