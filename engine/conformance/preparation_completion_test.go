package conformance_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
)

var preparationRoles = []string{"startPreparation", "abortPreparation", "pausePreparation", "resumePreparation"}

// completionWire presents clip, whose preparation one trigger media per role acts on as it begins, and whose Links start afterPrep, afterBegin and onAbort.
func completionWire(t *testing.T) *wire {
	connectors := onEndPreparationConnectors + `<causalConnector id="onBegin"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>`
	triggers := ""
	for _, role := range preparationRoles {
		connectors += `<causalConnector id="` + role + `"><simpleCondition role="onBegin"/><simpleAction role="` + role + `"/></causalConnector>`
		triggers += `<media id="` + role + `-clip" src="trigger.png"/><link xconnector="` + role + `"><bind role="onBegin" component="` + role +
			`-clip"/><bind role="` + role + `" component="clip"/></link>`
	}
	body := `<media id="clip" src="clip.mp4"/><media id="afterPrep" src="afterPrep.png"/><media id="afterBegin" src="afterBegin.png"/><media id="onAbort" src="onAbort.png"/>
<link xconnector="onEndPreparation"><bind role="onEndPreparation" component="clip"/><bind role="start" component="afterPrep"/></link>
<link xconnector="onBegin"><bind role="onBegin" component="clip"/><bind role="start" component="afterBegin"/></link>
<link xconnector="onAbortPreparation"><bind role="onAbortPreparation" component="clip"/><bind role="start" component="onAbort"/></link>`
	return onTheWire(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>`+connectors+
		`</connectorBase></head><body id="main">`+body+triggers+`</body></ncl>`)
}

// act shows the trigger when a Player is there, as its start otherwise waits for its display and never acts.
func (w *wire) act(role string, player bool) *wire {
	w.t.Helper()
	path := role + "-clip"
	w.start(path, "")
	if player {
		w.shown(path, 0)
	}
	return w
}

func (w *wire) advance(seconds float64) boundary.Output {
	w.t.Helper()
	var out boundary.Output
	w.now = seconds
	w.s, out = kernel.AdvanceTo(w.s, at(seconds))
	w.take(out)
	return out
}

func (w *wire) startOrder() []string {
	var order []string
	for _, m := range w.messages {
		if a, ok := m.(boundary.PlayerAction); ok && a.At.Event == boundary.PresentationEvent && a.Action == boundary.ActStart {
			if path := strings.TrimPrefix(a.At.Path, onWire("")); !slices.Contains(order, path) {
				order = append(order, path)
			}
		}
	}
	return order
}

// 05-building-blocks §How modules meet: with no Player, a preparation completes as a follow-up at the end of the Reaction that started it.
func TestKernelWithNoPlayerAPreparationCompletesInTheSameReaction(t *testing.T) {
	w := completionWire(t)
	out := w.inputOut(0, boundary.Act{Action: boundary.Start, Path: "startPreparation-clip"})

	w.wantPreparation("clip", "", "sleeping")
	w.wantPrepared("clip", "", true)
	w.wantStarts("afterPrep", 1)
	if !out.NextDue.IsZero() {
		t.Fatalf("work left due at %v, want none", out.NextDue)
	}
}

// 05-building-blocks §How modules meet: the composer holds the follow-up until the Reaction's own work is done, so its transitions stay in that Reaction's one batch.
func TestKernelARunReactionRunsItsNoPlayerFollowUpBeforeEnding(t *testing.T) {
	w := onTheWire(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>`+onEndPreparationConnectors+
		`</connectorBase></head><body id="main"><port id="p" component="clip"/><media id="clip" src="clip.mp4"/><media id="afterPrep" src="afterPrep.png"/>
<link xconnector="onEndPreparation"><bind role="onEndPreparation" component="clip"/><bind role="start" component="afterPrep"/></link></body></ncl>`)
	var out boundary.Output
	w.s, out = kernel.Handle(w.s, boundary.Input{At: at(0), Body: boundary.Run{}})
	w.take(out)

	w.wantPrepared("clip", "", true)
	w.wantStarts("afterPrep", 1)
	reactions := 0
	for _, b := range out.Batches {
		if b.Reaction != nil {
			reactions++
		}
	}
	if reactions != 1 {
		t.Fatalf("Run gave %d Reactions, want the follow-up kept in the one it started", reactions)
	}
}

// 05-building-blocks §How modules meet: a follow-up raised while another runs still runs before the Reaction ends, so a chain of no-Player preparations stays in one batch.
func TestKernelAFollowUpRaisedByAFollowUpRunsInTheSameReaction(t *testing.T) {
	chain := []string{"clip", "n1", "n2", "n3"}
	var media, links strings.Builder
	for i, id := range chain {
		fmt.Fprintf(&media, `<media id="%s" src="%s.mp4"/>`, id, id)
		if i+1 < len(chain) {
			fmt.Fprintf(&links, `<link xconnector="onEndPreparationPrepare"><bind role="onEndPreparation" component="%s"/><bind role="startPreparation" component="%s"/></link>`, id, chain[i+1])
		}
	}
	w := onTheWire(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>`+onEndPreparationConnectors+
		`<causalConnector id="onEndPreparationPrepare"><simpleCondition role="onEndPreparation"/><simpleAction role="startPreparation"/></causalConnector>
</connectorBase></head><body id="main"><port id="p" component="clip"/>`+media.String()+`<media id="afterPrep" src="afterPrep.png"/>`+links.String()+
		`<link xconnector="onEndPreparation"><bind role="onEndPreparation" component="n3"/><bind role="start" component="afterPrep"/></link></body></ncl>`)
	var out boundary.Output
	w.s, out = kernel.Handle(w.s, boundary.Input{At: at(0), Body: boundary.Run{}})
	w.take(out)

	w.wantPreparation("n3", "", "sleeping")
	w.wantPrepared("n3", "", true)
	w.wantStarts("afterPrep", 1)
	reactions := 0
	for _, b := range out.Batches {
		if b.Reaction != nil {
			reactions++
		}
	}
	if reactions != 1 {
		t.Fatalf("Run gave %d Reactions, want the chained follow-ups kept in the one it started", reactions)
	}
}

// main-player-timing: with a Player, a preparation waits for its report, and its backstop completes it on the Engine's clock, explained to the author.
func TestKernelThePreparationBackstopCompletesItAfterFiveSeconds(t *testing.T) {
	w := completionWire(t).withPlayer().act("startPreparation", true)
	w.advance(4.9)
	w.wantPreparation("clip", "", "occurring")
	w.wantStarts("afterPrep", 0)

	out := w.advance(5)
	wantTimingDiagnostic(t, out, "preparation-backstop", diagnostic.Warn, "clip")
	w.wantPrepared("clip", "", true)
	w.wantStarts("afterPrep", 1)
	w.wantDiscards("clip", 0)
}

// A.3.9 p.127: a paused preparation holds its backstop, which runs its full five seconds again from the resume.
func TestKernelAResumedPreparationRunsItsBackstopAgain(t *testing.T) {
	w := completionWire(t).withPlayer().act("startPreparation", true)
	w.advance(2)
	w.act("pausePreparation", true)
	w.advance(12)
	w.wantPreparation("clip", "", "paused")

	w.act("resumePreparation", true)
	w.advance(16.9)
	w.wantPreparation("clip", "", "occurring")
	w.advance(17)
	w.wantPrepared("clip", "", true)
}

// main-player-timing: once the Player leaves, nothing would report the load, so a waiting preparation completes.
func TestKernelThePlayerLeavingCompletesAWaitingPreparation(t *testing.T) {
	w := completionWire(t).withPlayer().act("startPreparation", true)
	w.input(1, boundary.DisplayLeft{ID: "player-1"})

	w.wantPrepared("clip", "", true)
	w.wantStarts("afterPrep", 1)
}

// A.3.9 p.127: the Player leaving leaves a paused preparation paused; its resume, with no Player, completes it in the same Reaction.
func TestKernelThePlayerLeavingLeavesAPausedPreparationToItsResume(t *testing.T) {
	w := completionWire(t).withPlayer().act("startPreparation", true).act("pausePreparation", true)
	w.input(1, boundary.DisplayLeft{ID: "player-1"})
	w.advance(10)
	w.wantPreparation("clip", "", "paused")

	w.inputOut(11, boundary.Act{Action: boundary.Start, Path: "resumePreparation-clip"})
	w.wantPrepared("clip", "", true)
}

// A.4.2.10 p.184: a start of a paused preparation changes nothing, and sends no new PREPARE.
func TestKernelAStartOfAPausedPreparationChangesNothing(t *testing.T) {
	w := completionWire(t).withPlayer().act("startPreparation", true).act("pausePreparation", true)
	w.input(1, boundary.Act{Action: boundary.Stop, Path: "startPreparation-clip"})
	w.start("startPreparation-clip", "").shown("startPreparation-clip", 1)
	w.advance(11)

	w.wantPreparation("clip", "", "paused")
	w.wantPrepares("clip", "")
}

// A.4.2.10 p.184: the displayBegan of a start completes its preparation first, a paused one included, so onEndPreparation goes before onBegin.
func TestKernelDisplayBeganCompletesAPausedPreparationFirst(t *testing.T) {
	w := completionWire(t).withPlayer().act("startPreparation", true).act("pausePreparation", true)
	w.start("clip", "").shown("clip", 0)

	w.wantPrepared("clip", "", true)
	wantPresentation(t, w.s, "clip", "occurring")
	if got := w.startOrder(); !slices.Equal(got[len(got)-3:], []string{"clip", "afterPrep", "afterBegin"}) {
		t.Fatalf("STARTs = %v, want clip, afterPrep then afterBegin last", got)
	}
}

// A.4.2.10 p.184: a displayBegan before the Player's stops applies the missing stops first, so onEndPreparation goes before onBegin.
func TestKernelDisplayBeganAppliesAMissingStopsFirst(t *testing.T) {
	w := completionWire(t).withPlayer().start("clip", "")
	w.wantPreparation("clip", "", "occurring")
	w.shown("clip", 0)

	w.wantPrepared("clip", "", true)
	wantPresentation(t, w.s, "clip", "occurring")
	if got := w.startOrder(); !slices.Equal(got, []string{"clip", "afterPrep", "afterBegin"}) {
		t.Fatalf("STARTs = %v, want clip, afterPrep, afterBegin", got)
	}
	w.prepared("clip")
	w.wantStarts("afterPrep", 1)
}

// A.3.9 p.126: a load the Player cannot make unprepares a prepared start, with no aborts, so its next start prepares it again.
func TestKernelAFailedLoadOfAPreparedStartUnpreparesIt(t *testing.T) {
	w := completionWire(t).withPlayer().act("startPreparation", true).prepared("clip")
	w.start("clip", "")
	w.input(0, boundary.PlayerReport{
		Event:  boundary.AutonomousEvent{ComponentPath: "clip", EventClass: boundary.PreparationEvent},
		Report: boundary.Report{State: boundary.StateSleeping, Transition: boundary.TransitionAborts},
	})

	w.wantPrepared("clip", "", false)
	w.wantStarts("onAbort", 0)
	wantPresentation(t, w.s, "clip", "sleeping")
	w.start("clip", "")
	w.wantPrepares("clip", "", "")
}

// A.4.2.10 p.184: with no Player, an abortPreparation in the Reaction that started it aborts it before it completes, and discards its buffer.
func TestKernelAnAbortBeforeTheFollowUpDiscardsThePreparation(t *testing.T) {
	connectors := onEndPreparationConnectors + `<causalConnector id="both"><simpleCondition role="onBegin"/><compoundAction operator="seq">` +
		`<simpleAction role="startPreparation"/><simpleAction role="abortPreparation"/></compoundAction></causalConnector>`
	w := onTheWire(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>`+connectors+
		`</connectorBase></head><body id="main"><media id="clip" src="clip.mp4"/><media id="go" src="go.png"/><media id="onAbort" src="onAbort.png"/>
<link xconnector="both"><bind role="onBegin" component="go"/><bind role="startPreparation" component="clip"/><bind role="abortPreparation" component="clip"/></link>
<link xconnector="onAbortPreparation"><bind role="onAbortPreparation" component="clip"/><bind role="start" component="onAbort"/></link></body></ncl>`)
	w.inputOut(0, boundary.Act{Action: boundary.Start, Path: "go"})

	w.wantStarts("onAbort", 1)
	w.wantPrepared("clip", "", false)
	w.wantDiscards("clip", 1)
	if n := w.s.Occurrences("clip", kernel.Event{Type: "preparation"}); n != 0 {
		t.Fatalf("clip's preparation occurred %d times, want 0", n)
	}
}
