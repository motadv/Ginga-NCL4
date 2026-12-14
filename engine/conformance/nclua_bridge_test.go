package conformance_test

import (
	"reflect"
	"slices"
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/shell/bundle"
)

const scriptContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="began"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
</connectorBase></head><body id="main">
<media id="lua" src="main.lua"><area id="cue" label="show"/><property name="score" value="1"/></media>
<media id="sink" src="sink.png"/>
<link xconnector="began"><bind role="onBegin" component="lua" interface="cue"/><bind role="start" component="sink"/></link>
</body></ncl>`

func openScriptContract(t *testing.T) kernel.State {
	t.Helper()
	loaded, err := bundle.LoadApp("", map[string]string{"main.ncl": scriptContract, "main.lua": "event.register(function(e) end)"}, "")
	if err != nil {
		t.Fatal(err)
	}
	app := loaded.TakeLoaded()
	app.Epoch = contractEpoch
	state, err := kernel.Open(app)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func scriptInstructions(out boundary.Output) []boundary.ScriptInstruction {
	var instructions []boundary.ScriptInstruction
	for _, b := range out.Batches {
		instructions = append(instructions, b.Scripts...)
	}
	return instructions
}

// A.4.5 p.188: an area start wakes the instance with its label and monitored events; the Lambda is not started twice.
func TestKernelNCLuaAreaStartCarriesItsInstructions(t *testing.T) {
	s := openScriptContract(t)
	before := s.Snapshot()
	next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "lua", Interface: "cue", Action: boundary.Start}})
	instructions := scriptInstructions(out)
	if len(instructions) != 3 {
		t.Fatalf("instructions = %+v, want launch, initial set and area start", instructions)
	}
	launch, ok := instructions[0].(boundary.ScriptLaunch)
	if !ok || launch.Instance.Path != "lua" || launch.Src != "main.lua" || len(launch.Code) == 0 {
		t.Fatalf("launch = %+v", instructions[0])
	}
	want := boundary.ScriptEvent{Instance: launch.Instance, Action: boundary.ScriptStart, Label: "show", Monitored: []boundary.MonitoredEvent{{Type: "presentation", Name: "show"}}}
	if got := instructions[2]; !reflect.DeepEqual(got, want) {
		t.Fatalf("start = %+v, want %+v", got, want)
	}
	if !s.Same(before) {
		t.Fatal("start changed the State it was given")
	}
	// The Shell may keep and modify its output without touching the Kernel's next State.
	launch.Code[0] = '!'
	stopped, stopOut := kernel.Handle(next, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "lua", Action: boundary.Stop}})
	events := scriptInstructions(stopOut)
	wantStop := []boundary.ScriptInstruction{boundary.ScriptEvent{Instance: launch.Instance, Action: boundary.ScriptStop}}
	if !reflect.DeepEqual(events, wantStop) {
		t.Fatalf("stop instructions = %+v, want %+v", events, wantStop)
	}
	_, restartOut := kernel.Handle(stopped, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "lua", Action: boundary.Start}})
	restarted := scriptInstructions(restartOut)[0].(boundary.ScriptLaunch)
	if restarted.Instance.Seq <= launch.Instance.Seq || restarted.Code[0] == '!' {
		t.Fatalf("restart reused instance or mutated script: %+v", restarted)
	}
}

// A.4.5 p.188: assessment reaches the running script synchronously, with RuntimeState as the fallback.
func TestKernelNCLuaAssessmentUsesTheRunningInstance(t *testing.T) {
	s := openScriptContract(t)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "lua", Action: boundary.Start}})
	var asked []boundary.ScriptAssessment
	s = s.WithAssessment(func(q boundary.ScriptAssessment) (string, bool) { asked = append(asked, q); return "14", true })
	if got := s.Property("lua", "score"); got != "14" || len(asked) != 1 || asked[0].Launch.Instance.Path != "lua" || asked[0].Property != "score" {
		t.Fatalf("assessment = %q, questions = %+v", got, asked)
	}
	s = s.WithAssessment(func(boundary.ScriptAssessment) (string, bool) { return "", false })
	if got := s.Property("lua", "score"); got != "1" {
		t.Fatalf("failed assessment = %q, want RuntimeState value 1", got)
	}
}

// D.5.5 p.386: the bridge reads a post and diagnoses one whose label names nothing or whose action it cannot parse.
func TestKernelNCLuaPostIsReadByTheBridge(t *testing.T) {
	for _, test := range []struct {
		name  string
		event map[string]any
		code  diagnostic.Code
	}{
		{"names nothing", map[string]any{"class": "ncl", "type": "presentation", "label": "nowhere", "action": "start"}, diagnostic.PathEndsNowhere},
		{"no action", map[string]any{"class": "ncl", "type": "presentation", "label": "show"}, diagnostic.TransitionIgnored},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := openScriptContract(t)
			next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "lua", Action: boundary.Start}})
			launch := scriptInstructions(out)[0].(boundary.ScriptLaunch)
			_, postOut := kernel.Handle(next, boundary.Input{At: contractEpoch, Body: boundary.ScriptPosted{Instance: launch.Instance, Event: test.event}})
			if diagnostics := outputDiagnostics(postOut); !slices.ContainsFunc(diagnostics, func(d diagnostic.Diagnostic) bool { return d.Code == test.code }) {
				t.Fatalf("diagnostics = %+v, want %s", diagnostics, test.code)
			}
		})
	}
}

// D.5.5 p.386: a valid post becomes an ActionRequest with Origin Reported, so the script never hears its own area start.
func TestKernelNCLuaPostRaisesItsAction(t *testing.T) {
	s := openScriptContract(t)
	next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "lua", Action: boundary.Start}})
	launch := scriptInstructions(out)[0].(boundary.ScriptLaunch)
	next, postOut := kernel.Handle(next, boundary.Input{At: contractEpoch, Body: boundary.ScriptPosted{Instance: launch.Instance,
		Event: map[string]any{"class": "ncl", "type": "presentation", "label": "show", "action": "start"}}})
	if got := next.EventState("lua", kernel.Event{Interface: "cue", Type: "presentation"}); got != "occurring" {
		t.Fatalf("cue = %s, want occurring", got)
	}
	for _, instruction := range scriptInstructions(postOut) {
		if event, ok := instruction.(boundary.ScriptEvent); ok && event.Action == boundary.ScriptStart && event.Label == "show" {
			t.Fatalf("the post echoed back as %+v", event)
		}
	}
}

func outputDiagnostics(out boundary.Output) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, b := range out.Batches {
		if b.Reaction != nil {
			diagnostics = append(diagnostics, b.Reaction.Diagnostics...)
		}
	}
	return diagnostics
}

// Kernel outputs belong to the Shell; retaining or changing a launch cannot change the Kernel's State.
func TestKernelNCLuaLaunchOutputDoesNotShareState(t *testing.T) {
	s := openScriptContract(t)
	next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "lua", Action: boundary.Start}})
	before := next.Snapshot()
	launch := scriptInstructions(out)[0].(boundary.ScriptLaunch)
	launch.Code[0] = '!'
	if !next.Same(before) {
		t.Fatal("changing the launch output changed the Kernel's State")
	}
}
