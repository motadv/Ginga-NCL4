package shell_test

import (
	"strings"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/bundle"
)

const (
	docTopics        = "aop/svc/app/doc"
	reactionKeyTopic = docTopics + "/keyEvent/eventNotification"
	editTopic        = docTopics + "/edit"
)

const reactionFocusDocument = `<ncl id="menuApp" xmlns="http://www.ncl.org.br/NCL4.0/EDTVProfile">
<head>
  <regionBase><region id="r" width="10%" height="10%"/></regionBase>
  <descriptorBase>
    <descriptor id="d1" region="r" focusIndex="1" moveDown="2"/>
    <descriptor id="d2" region="r" focusIndex="2" moveUp="1"/>
  </descriptorBase>
</head>
<body>
  <port id="p1" component="first"/>
  <port id="p2" component="second"/>
  <media id="first" src="a.png" descriptor="d1"><property name="left" value="0%"/></media>
  <media id="second" src="b.png" descriptor="d2"/>
</body>
</ncl>`

const delayInContext = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
  <causalConnector id="onBeginStartDelayed"><simpleCondition role="onBegin"/><simpleAction role="start" delay="2s"/></causalConnector>
</connectorBase></head><body>
<port id="p" component="menu"/>
<context id="menu">
  <port id="pa" component="a"/>
  <media id="a" src="a.png"/>
  <media id="b" src="b.png"/>
  <link id="l3" xconnector="onBeginStartDelayed"><bind role="onBegin" component="a"/><bind role="start" component="b"/></link>
</context>
</body></ncl>`

func opened(t *testing.T, doc string, expectPlayer bool) kernel.State {
	t.Helper()
	result, err := bundle.Load(bundle.Memory{"main.ncl": doc}, "")
	if err != nil {
		t.Fatal(err)
	}
	app := result.TakeLoaded()
	app.App, app.Epoch, app.ExpectPlayer = boundary.AppID{Service: "svc", ID: "app"}, epoch, expectPlayer
	s, err := kernel.Open(app)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Clear{}}) })
	return s
}

func running(t *testing.T, doc string) kernel.State {
	t.Helper()
	s := opened(t, doc, false)
	s, out := kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	return s
}

func received(at time.Time, ref string, event boundary.InputBody) boundary.Input {
	return boundary.Input{At: at, Body: boundary.Received{
		App: boundary.AppID{Service: "svc", ID: "app"}, Ref: ref, Event: event,
	}}
}

func editLeft() boundary.Edit {
	return boundary.Edit{ID: "e1", Command: boundary.CommandSetPropertyValue, NodeID: "first", PropertyID: "left", Value: "5%"}
}

func playerPresent() boundary.DisplayPresent {
	return boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}}
}

func onlyReaction(t *testing.T, out boundary.Output) boundary.Batch {
	t.Helper()
	batches := reactions(out)
	if len(batches) != 1 {
		t.Fatalf("gave %d Reactions, want 1: %+v", len(batches), out.Batches)
	}
	return batches[0]
}

func TestRunsReactionIsAtItsInputsStamp(t *testing.T) {
	s := opened(t, onBeginStartAfter, false)
	at := epoch.Add(700 * time.Millisecond)
	_, out := kernel.Handle(s, boundary.Input{At: at, Body: boundary.Run{}})
	if now := onlyReaction(t, out).Reaction.Now; !now.Equal(at) {
		t.Errorf("Run's Reaction is at %v, want its input's stamp %v", now, at)
	}
}

func TestAnEditIsAnsweredAtItsInputsStamp(t *testing.T) {
	s := running(t, reactionFocusDocument)
	at := epoch.Add(500 * time.Millisecond)
	_, out := kernel.Handle(s, received(at, editTopic, editLeft()))
	for _, p := range onlyReaction(t, out).Messages {
		if result, ok := p.(boundary.EditResult); ok {
			if result.Outcome != "applied" || result.At != at.UnixMilli() {
				t.Errorf("edit result %+v, want applied at %d", result, at.UnixMilli())
			}
			return
		}
	}
	t.Errorf("the edit sent no result: %+v", out.Batches)
}

func TestAKeysReactionIsCausedByTheKey(t *testing.T) {
	s := running(t, reactionFocusDocument)
	_, out := kernel.Handle(s, received(epoch, reactionKeyTopic, boundary.KeyReport{Key: "CURSOR_DOWN"}))
	b := onlyReaction(t, out)
	if b.Reaction.Cause.Input != "CURSOR_DOWN" || len(b.Messages) == 0 {
		t.Errorf("the key's Reaction = %+v with %d messages, want caused by CURSOR_DOWN, with messages", *b.Reaction, len(b.Messages))
	}
}

func TestEveryOtherInputIsCausedByItsTopic(t *testing.T) {
	s := running(t, reactionFocusDocument)
	inputs := []boundary.Input{
		received(epoch, editTopic, editLeft()),
		received(epoch, "aop/svc/display/player-1", playerPresent()),
		received(epoch, reactionKeyTopic, nil),
	}
	for _, in := range inputs {
		var out boundary.Output
		s, out = kernel.Handle(s, in)
		topic := in.Body.(boundary.Received).Ref
		if cause := onlyReaction(t, out).Reaction.Cause; cause.Input != topic || cause.Timer != nil {
			t.Errorf("the Reaction to %s is caused by %+v, want its topic", topic, cause)
		}
	}
}

func TestADueTimersReactionCountsItsOwnWork(t *testing.T) {
	s := opened(t, delayInContext, false)
	s, out := kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	start := onlyReaction(t, out).Reaction
	if want := (boundary.Work{LinksChecked: 1, LinksFired: 1, Transitions: 4, FollowUps: 1}); start.Work != want {
		t.Errorf("the start's work = %+v, want %+v", start.Work, want)
	}

	due := epoch.Add(2 * time.Second)
	_, out = kernel.AdvanceTo(s, epoch.Add(3*time.Second))
	b := onlyReaction(t, out)
	timer := b.Reaction
	if timer.Cause.Timer == nil || *timer.Cause.Timer != (boundary.TimerRef{Timer: "link-delay", Owner: "menu/l3"}) {
		t.Errorf("the timer's cause = %+v, want l3's link-delay", timer.Cause)
	}
	if !timer.Now.Equal(due) {
		t.Errorf("the timer's Reaction is at %v, want its due time %v", timer.Now, due)
	}
	if want := (boundary.Work{Transitions: 3}); timer.Work != want || len(b.Messages) == 0 {
		t.Errorf("the timer's work = %+v with %d messages, want %+v with messages", timer.Work, len(b.Messages), want)
	}
}

func startOf(t *testing.T, out boundary.Output, path string) boundary.PlayerAction {
	t.Helper()
	for _, b := range out.Batches {
		for _, p := range b.Messages {
			if a, ok := p.(boundary.PlayerAction); ok && strings.HasSuffix(a.At.Path, "/"+path) && a.At.Event == boundary.PresentationEvent && a.Action == boundary.ActStart {
				return a
			}
		}
	}
	t.Fatalf("%s was never started: %+v", path, out.Batches)
	return boundary.PlayerAction{}
}

func TestADisplayReportsReactionIsCausedByItsMedia(t *testing.T) {
	s := opened(t, oneVideo, true)
	s, _ = kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	s, out := kernel.Handle(s, received(epoch, "aop/svc/display/player-1", playerPresent()))
	start := startOf(t, out, "video")

	at := epoch.Add(40 * time.Millisecond)
	report := boundary.DisplayTiming{
		Event:  boundary.AutonomousEvent{ComponentPath: "video", EventClass: boundary.PresentationEvent},
		Report: boundary.DisplayReport{Report: boundary.DisplayBegan, ShownAt: at.UnixMilli() - 30, SentAt: at.UnixMilli() - 10},
	}
	_, out = kernel.Handle(s, received(at, docTopics+"/"+start.At.Path+"/presentationEvent/displayNotification", report))

	if b := onlyReaction(t, out); b.Reaction.Cause.Input != "video" {
		t.Fatalf("the report's Reaction = %+v, want caused by video", *b.Reaction)
	}
}

const backLinkDocument = `<ncl id="backApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>
<regionBase><region id="r" width="10%" height="10%"/></regionBase>
<descriptorBase><descriptor id="d" region="r"/></descriptorBase>
<connectorBase><causalConnector id="onKeySelectionStop"><connectorParam name="k"/>
  <simpleCondition role="onSelection" key="$k"/><simpleAction role="stop"/></causalConnector></connectorBase>
</head><body>
  <port id="pa" component="a"/><port id="pb" component="b"/>
  <media id="a" src="a.png" descriptor="d"/><media id="b" src="b.png" descriptor="d"/>
  <link xconnector="onKeySelectionStop"><bind role="onSelection" component="a"><bindParam name="k" value="BACK"/></bind>
    <bind role="stop" component="b"/></link>
</body></ncl>`

func TestABackThatFiresNoLinkIsLeftToThePlatform(t *testing.T) {
	cases := []struct {
		name, doc, key string
		want           bool
	}{
		{"BACK without a link", reactionFocusDocument, "BACK", true},
		{"BACK that fires a link", backLinkDocument, "BACK", false},
		{"another key", reactionFocusDocument, "CURSOR_DOWN", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := running(t, c.doc)
			_, out := kernel.Handle(s, received(epoch, reactionKeyTopic, boundary.KeyReport{Key: c.key, Type: boundary.KeyPress}))
			if got := onlyReaction(t, out).BackUnhandled; got != c.want {
				t.Errorf("BackUnhandled = %v, want %v", got, c.want)
			}
		})
	}
}
