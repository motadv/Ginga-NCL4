package conformance_test

import (
	"reflect"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/bundle"
)

// These Kernel tests load documents, which the Kernel test row has no loader for, so they live with the Conformance helpers.

// sessionContract embeds a Nested document behind a delayed Link, so a call copies a State a child deep.
const sessionContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="later"><connectorParam name="d"/><simpleCondition role="onBegin"/><simpleAction role="start" delay="$d" max="unbounded" qualifier="seq"/></causalConnector>
</connectorBase></head><body id="main"><port id="p" component="go"/><media id="go" src="go.mp4"/><media id="document" src="child.ncl"/>
<link id="l" xconnector="later"><bind role="onBegin" component="go"/><bind role="start" component="document"><bindParam name="d" value="2s"/></bind></link>
</body></ncl>`

const sessionChild = `<ncl id="child" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="childBody">
<port id="p" component="video"/>
<media id="video" src="video.png"/>
</body></ncl>`

func openSessionBundle(t *testing.T, files map[string]string) kernel.State {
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

func runDelayedSession(t *testing.T) kernel.State {
	t.Helper()
	s := openSessionBundle(t, map[string]string{"main.ncl": sessionContract, "child.ncl": sessionChild})
	s, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	return s
}

func checkUnchanged(t *testing.T, label string, s, before kernel.State, call func() boundary.Output) {
	t.Helper()
	if out := call(); out.Err != nil {
		t.Fatal(out.Err)
	}
	if !s.Same(before) {
		t.Fatalf("%s changed the State it was given, at %s", label, s.Diff(before))
	}
}

// A Kernel call steps a copy the Kernel owns, so none of Handle, AdvanceTo or ExpireNext changes the State it was given.
func TestAKernelCallNeverChangesTheStateItWasGiven(t *testing.T) {
	s := runDelayedSession(t)
	before := s.Snapshot()
	checkUnchanged(t, "Handle", s, before, func() boundary.Output {
		_, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.KeyReport{Key: "RED", Type: "press"}})
		return out
	})
	checkUnchanged(t, "AdvanceTo", s, before, func() boundary.Output {
		_, out := kernel.AdvanceTo(s, contractEpoch.Add(2*time.Second))
		return out
	})
	checkUnchanged(t, "ExpireNext", s, before, func() boundary.Output {
		_, out := kernel.ExpireNext(s)
		return out
	})
}

// Two calls from the same State give the same result, as a session lives only for its call.
func TestTwoCallsFromTheSameStateGiveTheSameResult(t *testing.T) {
	s := runDelayedSession(t)
	in := boundary.Input{At: contractEpoch.Add(2 * time.Second), Body: boundary.KeyReport{Key: "RED", Type: "press"}}
	first, firstOut := kernel.Handle(s, in)
	second, secondOut := kernel.Handle(s, in)
	if !first.Same(second) {
		t.Fatalf("two calls differ, at %s", first.Diff(second))
	}
	if !reflect.DeepEqual(firstOut, secondOut) {
		t.Fatalf("two calls gave different outputs:\n%#v\n%#v", firstOut, secondOut)
	}
}

// setContract's two Links each set a property of the Nested document from the same onBegin, stepping the child twice in one Reaction.
const setContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="set"><connectorParam name="v"/><simpleCondition role="onBegin"/><simpleAction role="set" value="$v"/></causalConnector>
</connectorBase></head><body id="main"><port id="p" component="go"/><media id="go" src="go.mp4"/>
<media id="document" src="child.ncl"><property name="alpha"/><property name="beta"/></media>
<link id="alpha" xconnector="set"><bind role="onBegin" component="go"/>
<bind role="set" component="document" interface="alpha"><bindParam name="v" value="one"/></bind></link>
<link id="beta" xconnector="set"><bind role="onBegin" component="go"/>
<bind role="set" component="document" interface="beta"><bindParam name="v" value="two"/></bind></link>
</body></ncl>`

const setChild = `<ncl id="child" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="childBody">
<port id="alpha" component="video" interface="alpha"/>
<port id="beta" component="video" interface="beta"/>
<media id="video" src="video.png"><property name="alpha" value="0"/><property name="beta" value="0"/></media>
</body></ncl>`

// A child stepped twice in one call keeps its first step: the session reuses it and writes its State back after each step.
func TestANestedChildSteppedTwiceInOneCallKeepsItsFirstStep(t *testing.T) {
	s := openSessionBundle(t, map[string]string{"main.ncl": setContract, "child.ncl": setChild})
	s, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	if got := s.Property("document/childBody/video", "alpha"); got != "one" {
		t.Errorf("alpha = %q, want one", got)
	}
	if got := s.Property("document/childBody/video", "beta"); got != "two" {
		t.Errorf("beta = %q, want two", got)
	}
	shown := map[string]bool{}
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			r, ok := m.(boundary.Retained)
			if !ok || r.At.Path != "main/document" {
				continue
			}
			value, _ := r.Value.(string)
			shown[r.At.Interface+"="+value] = true
		}
	}
	if !shown["alpha=one"] || !shown["beta=two"] {
		t.Errorf("folded batches = %v, want alpha=one and beta=two", shown)
	}
}

// This Reaction starts a no-Player preparation and a Nested document together, so its held
// follow-up crosses the child's drain.
const prepNestedContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="prepareAndStart"><simpleCondition role="onBegin"/>
<compoundAction operator="seq"><simpleAction role="startPreparation"/><simpleAction role="start"/></compoundAction>
</causalConnector></connectorBase></head><body id="main">
<port id="p" component="trigger"/><media id="trigger" src="trigger.png"/>
<media id="clip" src="clip.mp4"/><media id="document" src="child.ncl"/>
<link xconnector="prepareAndStart"><bind role="onBegin" component="trigger"/>
<bind role="startPreparation" component="clip"/><bind role="start" component="document"/></link>
</body></ncl>`

// 05-building-blocks §How modules meet: a nested step runs on the child's own session, so the
// parent's held follow-up still runs when its Reaction ends.
func TestANestedStepRunsTheFollowUpItsParentHeld(t *testing.T) {
	w := &wire{t: t, s: openSessionBundle(t, map[string]string{"main.ncl": prepNestedContract, "child.ncl": sessionChild}),
		retained: map[boundary.Projected]any{}}
	w.inputOut(0, boundary.Act{Action: boundary.Start, Path: "trigger"})
	w.wantPrepared("clip", "", true)
	if got := w.s.EventState("document/childBody/video", kernel.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("nested video = %s, want occurring", got)
	}
}

const focusContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><descriptorBase>
<descriptor id="dA" focusIndex="0" moveRight="1"/><descriptor id="dB" focusIndex="1"/>
</descriptorBase></head><body id="main">
<port id="pa" component="a"/><port id="pb" component="b"/>
<media id="a" src="a.png" descriptor="dA"/><media id="b" src="b.png" descriptor="dB"/>
</body></ncl>`

// A.3.13 p.140: CURSOR_RIGHT moves Focus by focusIndex to moveRight. The session's view is kept for
// the call, so Output publishes that move in the same Reaction.
func TestASessionViewReadsWhatTheSameReactionChanged(t *testing.T) {
	s := openContractBundle(t, focusContract)
	s, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	s, out = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.KeyReport{Key: "CURSOR_RIGHT", Type: boundary.KeyPress}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	published := map[string]any{}
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if r, ok := m.(boundary.Retained); ok && r.At.Leaf == boundary.LeafFocus {
				published[r.At.Path] = r.Value
			}
		}
	}
	if got := published["main/b"]; got != boundary.FocusFocused {
		t.Fatalf("focus published = %v, want main/b focused", published)
	}
}

const addedLinkContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="after"><simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/>
<simpleAction role="start"/></causalConnector></connectorBase></head>
<body id="main"><port id="p" component="box"/><media id="box" src="box.png"><property name="level" value="1"/></media>
<media id="marker" src="marker.png"/>
<link id="lLevel" xconnector="after"><bind role="onEndAttribution" component="box" interface="level"/><bind role="start" component="marker"/></link>
</body></ncl>`

// #735: a structural edit rebinds the control's root and reindexes its nodes, so a request later
// in the same call sees the nodes the edit added and the Link it added fires on them.
func TestAnEditAndTheActionItEnablesShareOneCall(t *testing.T) {
	s := openContractBundle(t, addedLinkContract)
	s = step(t, s, 0, boundary.Run{})
	s, _ = editInput(t, s, at(0), `{"command":"addNode","time":2,"xmlNode":"<media id=\"extra\" src=\"extra.png\"/>"}`)
	s, _ = editInput(t, s, at(0), `{"command":"addLink","time":2,"xmlLink":"<link id=\"lExtra\" xconnector=\"after\"><bind role=\"onEndAttribution\" component=\"box\" interface=\"level\"/><bind role=\"start\" component=\"extra\"/></link>"}`)

	set := boundary.Act{Action: boundary.Set, Path: "box", Interface: "level", Value: "2"}
	s, out := kernel.Handle(s, boundary.Input{At: at(2), Body: set})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	wantPresentation(t, s, "extra", "occurring")
	wantPresentation(t, s, "marker", "occurring")
}

const restartContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/>
<body id="main"><port id="p" component="m"/><media id="m" src="m.png"/></body></ncl>`

// #735: presenting the bound document again rebuilds the control's root, so an Act later in the
// same call lands on the new body's node.
func TestAStartedDocumentAndTheActionOnItShareOneCall(t *testing.T) {
	s := openContractBundle(t, restartContract)
	s = step(t, s, 0, boundary.Run{})
	s, out := editInput(t, s, at(1), `{"command":"stopDocument"}`)
	wantOutcome(t, out, boundary.OutcomeApplied)
	s, out = editInput(t, s, at(1), `{"command":"addNode","xmlNode":"<media id=\"newNode\" src=\"new.png\"/>"}`)
	wantOutcome(t, out, boundary.OutcomeApplied)
	s, out = editInput(t, s, at(1), `{"command":"startDocument","time":2}`)
	wantOutcome(t, out, boundary.OutcomeScheduled)

	s, out = kernel.Handle(s, boundary.Input{At: at(3), Body: act(boundary.Start, "newNode")})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	wantPresentation(t, s, "newNode", "occurring")
}

const pausedStopContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="pauseThenStop"><simpleCondition role="onBegin"/><compoundAction operator="seq"><simpleAction role="pause"/><simpleAction role="stop"/></compoundAction></causalConnector>
</connectorBase></head>
<body id="main"><port id="p" component="scene"/><media id="go" src="go.png"/>
<context id="scene"><port id="pA" component="A"/><media id="A" src="a.png"/><media id="B" src="b.png"/></context>
<link id="l" xconnector="pauseThenStop"><bind role="onBegin" component="go"/><bind role="pause" component="scene"/><bind role="stop" component="scene"/></link>
</body></ncl>`

// A.4.3.4 p.186: a stop on a context cascades to its children while the context's own pause is
// still held, so the pause must outlast the cascade it is nested in, both within one Reaction.
func TestAPauseAndAStopCascadeShareOneReaction(t *testing.T) {
	s := openContractBundle(t, pausedStopContract)
	s = step(t, s, 0, boundary.Run{})
	wantPresentation(t, s, "scene/A", "occurring")
	s = step(t, s, 1, act(boundary.Start, "go"))
	wantPresentation(t, s, "scene", "sleeping")
	wantPresentation(t, s, "scene/A", "sleeping")
	wantPresentation(t, s, "scene/B", "sleeping")
}
