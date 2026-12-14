package shell_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/trace"
	"slices"
	"strings"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/shell"
	"ncl4/engine/shell/bundle"
)

var epoch = time.UnixMilli(1_700_000_000_000)

const onBeginStartAfter = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartDelayed">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start" delay="2s"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pFirst" component="first"/>
    <media id="first" src="first.png"/>
    <media id="second" src="second.png"/>
    <link xconnector="onBeginStartDelayed"><bind role="onBegin" component="first"/><bind role="start" component="second"/></link>
  </body>
</ncl>`

func open(t *testing.T) kernel.State {
	t.Helper()
	return opened(t, onBeginStartAfter, false)
}

func reactions(out boundary.Output) []boundary.Batch {
	var batches []boundary.Batch
	for _, b := range out.Batches {
		if b.Reaction != nil {
			batches = append(batches, b)
		}
	}
	return batches
}

func TestRunIsOneReactionCausedByTheDocument(t *testing.T) {
	s := open(t)
	s, out := kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	batches := reactions(out)
	if len(batches) != 1 {
		t.Fatalf("Run gave %d Reactions, want 1", len(batches))
	}
	r := batches[0].Reaction
	if r.Cause.Input != "doc" || !r.Now.Equal(epoch) || len(batches[0].Messages) == 0 {
		t.Errorf("Reaction = %+v with %d messages, want caused by doc at the epoch, with messages", *r, len(batches[0].Messages))
	}
	if got := s.EventState("first", kernel.Event{Type: "presentation"}); got != "occurring" {
		t.Errorf("first is %s, want occurring", got)
	}
}

func TestInitialSettingsLeaveTheProjectionForTheOpeningReaction(t *testing.T) {
	doc := strings.Replace(onBeginStartAfter, `<port id="pFirst" component="first"/>`, `<port id="pFirst" component="first"/><media id="settings" type="application/x-ginga-settings"><property name="user.theme" value="navy"/></media>`, 1)
	s := opened(t, doc, false)
	_, out := kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	projected := false
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if r, ok := m.(boundary.Retained); ok && r.At.Leaf == boundary.LeafNodes {
				if b.Reaction == nil {
					t.Fatal("initial projection is outside the counted opening Reaction")
				}
				projected = true
			}
		}
	}
	if !projected {
		t.Fatal("the opening Reaction did not publish its node list")
	}
}

// An Act opens its own Reaction, so what it raises runs in order after its cause is recorded (one-ordered-reaction ADR).
func TestAnActSendsItsMessagesInItsOwnReaction(t *testing.T) {
	s := open(t)
	s, _ = kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	_, out := kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Act{Action: boundary.Stop, Path: "first"}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	if len(out.Batches) != 1 || out.Batches[0].Reaction == nil || out.Batches[0].Reaction.Cause.Input != "first" ||
		len(out.Batches[0].Messages) == 0 {
		t.Errorf("stopping first gave %+v, want one batch of messages in a Reaction caused by first", out.Batches)
	}
}

// A.3.9 p.133 requires a delayed action to wait before performing the operation.
func TestAdvanceToRunsTheTimersDueByItsTime(t *testing.T) {
	s := open(t)
	s, _ = kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	s, out := kernel.AdvanceTo(s, epoch.Add(time.Second))
	if len(out.Batches) != 0 || s.EventState("second", kernel.Event{Type: "presentation"}) != "sleeping" {
		t.Fatalf("a second in, the 2 s delay already ran: %+v", out.Batches)
	}
	s, out = kernel.AdvanceTo(s, epoch.Add(2*time.Second))
	batches := reactions(out)
	if len(batches) != 1 || batches[0].Reaction.Cause.Timer == nil || !batches[0].Reaction.Now.Equal(epoch.Add(2*time.Second)) {
		t.Fatalf("at 2 s, Reactions = %+v, want one caused by the delay's Timer at 2 s", batches)
	}
	if got := s.EventState("second", kernel.Event{Type: "presentation"}); got != "occurring" {
		t.Errorf("second is %s, want occurring", got)
	}
}

// A.3.9 p.133 defines the delayed action used for the timer.
func TestTimerWinsATieWithAnInput(t *testing.T) {
	s := open(t)
	s, out := kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	due := epoch.Add(2 * time.Second)
	if !out.NextDue.Equal(due) {
		t.Fatalf("next due = %v, want %v", out.NextDue, due)
	}

	s, out = kernel.Handle(s, boundary.Input{At: due, Body: boundary.Act{Action: boundary.Stop, Path: "second"}})
	if len(out.Batches) != 2 || out.Batches[0].Reaction == nil || out.Batches[0].Reaction.Cause.Timer == nil ||
		!out.Batches[0].Reaction.Now.Equal(due) || out.Batches[1].Reaction == nil || out.Batches[1].Reaction.Cause.Input != "second" {
		t.Fatalf("batches at the tie = %+v, want the timer's Reaction followed by the stop", out.Batches)
	}
	if got := s.EventState("second", kernel.Event{Type: "presentation"}); got != "sleeping" {
		t.Errorf("second is %s, want sleeping", got)
	}
	if !out.NextDue.IsZero() {
		t.Errorf("next due = %v after draining the last timer", out.NextDue)
	}
}

func TestTheShellReturnsTheLoadsDiagnostics(t *testing.T) {
	invalid := strings.Replace(onBeginStartAfter, `<media id="second"`, `<media id="first"`, 1)
	sh := shell.New(&broker{}, false)
	diagnostics, err := sh.Load(shell.App{Files: map[string]string{"main.ncl": invalid}})
	if err == nil || !slices.ContainsFunc(diagnostics, func(d diagnostic.Diagnostic) bool { return d.Code == diagnostic.DuplicateID }) {
		t.Errorf("Open of a document using id first twice = %v, %v; want it refused with duplicate-id", diagnostics, err)
	}
}

func TestRunPublishesTheNodeList(t *testing.T) {
	_, out := kernel.Handle(open(t), boundary.Input{At: epoch, Body: boundary.Run{}})
	for _, b := range out.Batches {
		for _, p := range b.Messages {
			r, ok := p.(boundary.Retained)
			if !ok || r.At.Leaf != boundary.LeafNodes {
				continue
			}
			if nodes, _ := r.Value.([]boundary.NodeEntry); len(nodes) == 3 && nodes[1].Path == "first" && nodes[2].Path == "second" {
				return
			}
		}
	}
	t.Errorf("Run published no retained list of first and second: %+v", out.Batches)
}

func withdrawn(out boundary.Output, app string) (nodes, fonts bool) {
	for _, b := range out.Batches {
		if b.App.ID != app {
			continue
		}
		for _, p := range b.Messages {
			r, ok := p.(boundary.Retained)
			if !ok || r.Value != nil {
				continue
			}
			nodes = nodes || r.At.Leaf == boundary.LeafNodes
			fonts = fonts || r.At.Leaf == boundary.LeafHead
		}
	}
	return nodes, fonts
}

func TestClearWithdrawsTheNodeListAndFonts(t *testing.T) {
	s, _ := kernel.Handle(open(t), boundary.Input{At: epoch, Body: boundary.Run{}})
	s, out := kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Clear{}})
	if nodes, fonts := withdrawn(out, "app"); !nodes || !fonts {
		t.Errorf("Clear emptied nodes=%t fonts=%t, want both", nodes, fonts)
	}
	if _, out := kernel.AdvanceTo(s, epoch.Add(2*time.Second)); len(out.Batches) != 0 {
		t.Errorf("advancing time after Clear still ran the App: %+v", out.Batches)
	}
}

func TestLoadedStopsTheRunningAppAndRunsTheNewOne(t *testing.T) {
	old, _ := kernel.Handle(open(t), boundary.Input{At: epoch, Body: boundary.Run{}})
	result, err := bundle.Load(bundle.Memory{"main.ncl": onBeginStartAfter}, "")
	if err != nil {
		t.Fatal(err)
	}
	next := result.TakeLoaded()
	next.App, next.Epoch = boundary.AppID{Service: "svc", ID: "next"}, epoch
	s, out := kernel.Handle(old, boundary.Input{At: epoch, Body: next})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	if nodes, _ := withdrawn(out, "app"); !nodes {
		t.Error("Loaded did not empty the old App's node list")
	}
	stopped := false
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if a, ok := m.(boundary.PlayerAction); ok && a.Action == boundary.ActStop && strings.HasSuffix(a.At.Path, "first") {
				stopped = true
			}
		}
	}
	if !stopped {
		t.Error("Loaded did not stop the old App's first")
	}
	if got := old.EventState("first", kernel.Event{Type: "presentation"}); got != "occurring" {
		t.Errorf("the State Loaded was given changed: first is %s, want occurring", got)
	}
	s, _ = kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	t.Cleanup(func() { kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Clear{}}) })
	if got := s.EventState("first", kernel.Event{Type: "presentation"}); got != "occurring" {
		t.Errorf("the new App's first is %s, want occurring", got)
	}
}

// Table A.22 (p.127) allows start only from sleeping.
func TestRepeatedStartRaisesTheTransitionIgnoredDiagnostic(t *testing.T) {
	doc := strings.Replace(onBeginStartAfter, `role="start" component="second"`, `role="start" component="first"`, 1)
	s := opened(t, doc, false)
	s, _ = kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
	_, out := kernel.AdvanceTo(s, epoch.Add(2*time.Second))
	batches := reactions(out)
	if len(batches) != 1 || len(batches[0].Reaction.Diagnostics) != 1 {
		t.Fatalf("repeated start returned %+v, want one Reaction with one Diagnostic", batches)
	}
	d := batches[0].Reaction.Diagnostics[0]
	if d.Code != diagnostic.TransitionIgnored || d.Subject != "first" {
		t.Errorf("Diagnostic = %+v, want transition-ignored for first", d)
	}
}

func traced(t *testing.T, fn func()) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "trace.out")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := trace.Start(f); err != nil {
		t.Skipf("a trace is already running: %v", err)
	}
	fn()
	trace.Stop()
	f.Close()
	parsed, err := exec.Command("go", "tool", "trace", "-d=parsed", file).CombinedOutput()
	if err != nil {
		t.Fatalf("go tool trace: %v\n%s", err, parsed)
	}
	return string(parsed)
}

var traceEvent = regexp.MustCompile(`(TaskBegin|RegionBegin) Time=\d+ (?:ID|Task)=(\d+).*Type="([^"]+)"`)

func TestEachReactionIsATraceTaskWithARegionPerModuleCall(t *testing.T) {
	s := open(t)
	parsed := traced(t, func() {
		s, _ = kernel.Handle(s, boundary.Input{At: epoch, Body: boundary.Run{}})
		s, _ = kernel.AdvanceTo(s, epoch.Add(2*time.Second))
		kernel.Handle(s, boundary.Input{At: epoch.Add(2 * time.Second), Body: boundary.Clear{}})
	})
	regions := map[string][]string{}
	var tasks []string
	for _, m := range traceEvent.FindAllStringSubmatch(parsed, -1) {
		if m[1] == "TaskBegin" && m[3] == "reaction" {
			tasks = append(tasks, m[2])
		} else if m[1] == "RegionBegin" {
			regions[m[2]] = append(regions[m[2]], m[3])
		}
	}
	if len(tasks) != 3 {
		t.Fatalf("traced %d reaction tasks, want 3 (Run, the delay, Clear):\n%s", len(tasks), parsed)
	}
	for _, id := range tasks {
		if !slices.Contains(regions[id], "presentation") || !slices.Contains(regions[id], "output") {
			t.Errorf("reaction task %s has regions %v, want the presentation and output module calls", id, regions[id])
		}
	}
}
