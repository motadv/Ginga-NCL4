package conformance_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/bundle"
)

const pastConnectors = `<causalConnector id="beginStart"><simpleCondition role="onBegin"/><simpleAction role="start" max="unbounded" qualifier="seq"/></causalConnector>
<causalConnector id="beginStop"><simpleCondition role="onBegin"/><simpleAction role="stop"/></causalConnector>
<causalConnector id="beginPause"><simpleCondition role="onBegin"/><simpleAction role="pause"/></causalConnector>
<causalConnector id="endStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
<causalConnector id="beginStartLater"><simpleCondition role="onBegin"/><simpleAction role="start" delay="8s"/></causalConnector>
<causalConnector id="key"><simpleCondition role="onSelection" key="BLUE"/><simpleAction role="start"/></causalConnector>`

// pastDoc starts clip and brief at 5s, later at 8s and photo at 20s; brief lasts 10s, and next follows it.
const pastDoc = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>
<descriptorBase><descriptor id="ten" explicitDur="10s"/><descriptor id="kept" explicitDur="10s" freeze="true"/></descriptorBase>
<connectorBase>` + pastConnectors + `</connectorBase></head>
<body id="main"><port id="p" component="title"/><port id="direct" component="photo"/>
<media id="title" src="t.png"><area id="a5" begin="5s"/><area id="a12" begin="12s"/><area id="a20" begin="20s"/></media>
<media id="photo" src="p.png"/><media id="clip" src="c.mp4"/><media id="brief" src="b.png" descriptor="ten"/><media id="next" src="n.png"/>
<media id="later" src="l.png"/><media id="bykey" src="k.png"/><media id="still" src="s.mp4" descriptor="kept"/><media id="halted" src="h.mp4"/>
<link xconnector="beginStart"><bind role="onBegin" component="title" interface="a5"/><bind role="start" component="clip"/><bind role="start" component="brief"/><bind role="start" component="still"/><bind role="start" component="halted"/></link>
<link xconnector="beginPause"><bind role="onBegin" component="title" interface="a12"/><bind role="pause" component="halted"/></link>
<link xconnector="beginStart"><bind role="onBegin" component="title" interface="a20"/><bind role="start" component="photo"/></link>
<link xconnector="endStart"><bind role="onEnd" component="brief"/><bind role="start" component="next"/></link>
<link xconnector="beginStartLater"><bind role="onBegin" component="title"/><bind role="start" component="later"/></link>
<link xconnector="key"><bind role="onSelection" component="title"/><bind role="start" component="bykey"/></link>
</body></ncl>`

func startTimeAt(seconds float64) boundary.Scalar {
	return boundary.Scalar(at(seconds).UTC().Format(time.RFC3339Nano))
}

// startedInThePast runs the document until 100s, stops it and starts it again from the past instant.
func startedInThePast(t *testing.T, doc string, player bool, startTime boundary.Scalar) *wire {
	t.Helper()
	w := onTheWire(t, doc)
	if player {
		w.withPlayer()
	}
	w.input(0, boundary.Run{})
	w.input(100, boundary.Edit{Command: boundary.CommandStopDocument})
	w.messages = nil
	w.input(100, boundary.Edit{Command: boundary.CommandStartDocument, StartTime: startTime})
	return w
}

func (w *wire) wantStates(want map[string]string) {
	w.t.Helper()
	runtime := w.s.Runtime()
	for path, state := range want {
		if got := runtime.StateOfEvent(path, kernel.Event{Type: "presentation"}); got != state {
			w.t.Errorf("%s is %s, want %s", path, got, state)
		}
	}
}

// presented lists what the Player is told of path's presentation, as action@from.
func (w *wire) presented(path string) []string {
	var told []string
	for _, m := range w.messages {
		a, ok := m.(boundary.PlayerAction)
		if !ok || a.At.Event != boundary.PresentationEvent || a.At.Path != onWire(path) {
			continue
		}
		action := a.Action
		if a.Freeze {
			action += "-freeze"
		}
		told = append(told, action+"@"+strconv.FormatFloat(a.From, 'f', -1, 64))
	}
	return told
}

func (w *wire) wantPresented(want map[string][]string) {
	w.t.Helper()
	for path, told := range want {
		if got := w.presented(path); !slices.Equal(got, told) {
			w.t.Errorf("the Player is told %v of %s, want %v", got, path, told)
		}
	}
}

func TestADocumentStartedInThePastStandsWhereItWouldBeNow(t *testing.T) {
	for _, player := range []bool{false, true} {
		t.Run("player "+strconv.FormatBool(player), func(t *testing.T) {
			w := startedInThePast(t, pastDoc, player, startTimeAt(70))
			w.wantStates(map[string]string{
				"title": "occurring", "clip": "occurring", "later": "occurring", "photo": "occurring", "next": "occurring",
				"brief": "sleeping", "still": "sleeping", "halted": "paused", "bykey": "sleeping",
			})
			w.wantPresented(map[string][]string{
				"title": {"start@0"}, "clip": {"start@25"}, "later": {"start@0"}, "photo": {"start@0"}, "next": {"start@0"},
				"brief": nil, "still": {"start@10", "stop-freeze@0"}, "halted": {"start@7", "pause@0"}, "bykey": nil,
			})
		})
	}
}

func TestAStartInThePastHoldsThePlayheadUntilThePlayerShowsIt(t *testing.T) {
	w := startedInThePast(t, pastDoc, true, startTimeAt(70))
	w.advance(100.5)
	if got := w.s.Runtime().Property("clip", "currentTime"); got != "25" {
		t.Fatalf("clip stands at %s before it is shown, want 25", got)
	}
	shown := 25.0
	w.input(100.5, boundary.DisplayTiming{
		Event:  boundary.AutonomousEvent{ComponentPath: "clip", EventClass: boundary.PresentationEvent},
		Report: boundary.DisplayReport{Report: boundary.DisplayBegan, Occurrence: 0, CurrentTime: &shown, ShownAt: at(100.5).UnixMilli()},
	})
	w.advance(102.5)
	if got := w.s.Runtime().Property("clip", "currentTime"); got != "27" {
		t.Fatalf("clip stands at %s 2s after it is shown, want 27", got)
	}
}

func TestAStartInThePastWaitsForAnExpectedPlayer(t *testing.T) {
	w := onTheWire(t, pastDoc)
	w.s = openContractBundleExpectingPlayer(t, pastDoc)
	w.input(100, boundary.Edit{Command: boundary.CommandStartDocument, StartTime: startTimeAt(70)})
	w.wantStates(map[string]string{"title": "sleeping"})
	w.now = 104
	w.withPlayer()
	w.wantPresented(map[string][]string{"title": {"start@0"}, "clip": {"start@29"}, "brief": nil})
}

func TestAStartInThePastBeginsAtItsInterface(t *testing.T) {
	w := onTheWire(t, pastDoc)
	w.input(0, boundary.Run{})
	w.input(100, boundary.Edit{Command: boundary.CommandStopDocument})
	w.input(100, boundary.Edit{Command: boundary.CommandStartDocument, InterfaceID: "direct", StartTime: startTimeAt(70)})
	w.wantStates(map[string]string{"photo": "occurring", "title": "sleeping", "clip": "sleeping"})
}

func TestAStartTimeOfZeroStartsFromTheInitialPoint(t *testing.T) {
	w := startedInThePast(t, pastDoc, false, "0")
	w.wantStates(map[string]string{"title": "occurring", "clip": "sleeping", "later": "sleeping"})
}

func TestAStartTimeAheadWaitsForItsInstant(t *testing.T) {
	w := startedInThePast(t, pastDoc, false, startTimeAt(110))
	w.wantStates(map[string]string{"title": "sleeping"})
	w.advance(116)
	w.wantStates(map[string]string{"title": "occurring", "clip": "occurring", "later": "sleeping"})
}

func TestAStartTimeThatIsNoInstantIsRefused(t *testing.T) {
	w := startedInThePast(t, pastDoc, false, "yesterday")
	w.wantStates(map[string]string{"title": "sleeping"})
	last, ok := w.messages[len(w.messages)-1].(boundary.EditResult)
	if !ok || last.Outcome != boundary.OutcomeIgnored || !strings.Contains(last.Reason, "startTime") {
		t.Fatalf("answered %+v, want startTime refused", w.messages)
	}
}

func TestANestedDocumentIsCaughtUpWithItsParent(t *testing.T) {
	files := map[string]string{
		"main.ncl": `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>` + pastConnectors + `</connectorBase></head>
<body id="main"><port id="p" component="title"/><media id="title" src="t.png"><area id="a5" begin="5s"/></media>
<media id="inner" src="inner.ncl"/>
<link xconnector="beginStart"><bind role="onBegin" component="title" interface="a5"/><bind role="start" component="inner"/></link></body></ncl>`,
		"inner.ncl": `<ncl id="in" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>` + pastConnectors + `</connectorBase></head>
<body id="inside"><port id="p" component="card"/><media id="card" src="c.png"><area id="a10" begin="10s"/></media><media id="clip" src="c.mp4"/>
<link xconnector="beginStart"><bind role="onBegin" component="card" interface="a10"/><bind role="start" component="clip"/></link></body></ncl>`,
	}
	for _, player := range []bool{false, true} {
		w := &wire{t: t, s: openFiles(t, files), retained: map[boundary.Projected]any{}}
		if player {
			w.withPlayer()
		}
		w.input(0, boundary.Run{})
		w.input(100, boundary.Edit{Command: boundary.CommandStopDocument})
		w.messages = nil
		w.input(100, boundary.Edit{Command: boundary.CommandStartDocument, StartTime: startTimeAt(70)})
		var clips []float64
		for _, m := range w.messages {
			a, ok := m.(boundary.PlayerAction)
			if ok && a.At.Event == boundary.PresentationEvent && a.Action == boundary.ActStart && strings.HasSuffix(a.At.Path, "/clip") {
				clips = append(clips, a.From)
			}
		}
		if !slices.Equal(clips, []float64{15}) {
			t.Errorf("player %v: the nested clip starts at %v, want once at 15", player, clips)
		}
	}
}

func openFiles(t *testing.T, files map[string]string) kernel.State {
	t.Helper()
	result, err := bundle.LoadApp("", files, "")
	if err != nil {
		t.Fatal(err)
	}
	loaded := result.TakeLoaded()
	loaded.Epoch = contractEpoch
	state, err := kernel.Open(loaded)
	if err != nil {
		t.Fatal(err)
	}
	return state
}
