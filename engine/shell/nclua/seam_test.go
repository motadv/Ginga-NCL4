package nclua_test

import (
	. "ncl4/engine/shell/nclua"
	"slices"
	"testing"
	"time"
)

const heard = `
	event.register(function(evt)
		event.post('out', {class='user', heard=evt.type..'/'..evt.action..'/'..(evt.label or evt.name)..'/'..(evt.value or '')})
	end)
`

func heardOf(outs []Out) []string {
	var got []string
	for _, e := range posts(outs) {
		if s, ok := e["heard"].(string); ok {
			got = append(got, s)
		}
	}
	return got
}

func TestEachInstructionReachesTheScriptWithItsLabel(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": heard})
	h.p.Set("score", "3")
	h.p.Start("", nil)
	h.p.Start("menu", nil)
	h.p.Pause("menu")
	h.p.Resume("menu")
	h.p.Abort("menu")
	h.p.Stop("game")
	h.p.Stop("")
	want := []string{"attribution/start/score/3", "presentation/start//", "presentation/start/menu/",
		"presentation/pause/menu/", "presentation/resume/menu/", "presentation/abort/menu/",
		"presentation/stop/game/", "presentation/stop//"}
	if got := heardOf(h.settled()); !slices.Equal(got, want) {
		t.Fatalf("heard %v, want %v", got, want)
	}
	if !h.p.Closed() {
		t.Fatal("stop '' did not close the state")
	}
}

func TestAnAreaStopLeavesTheStateRunning(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": heard})
	h.p.Stop("menu")
	h.p.Abort("menu")
	h.settled()
	if h.p.Closed() {
		t.Fatal("an area's stop or abort closed the state")
	}
}

func TestTheStartCarriesTheMonitoredEventsAndAddRemoveKeepThemCurrent(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": heard})
	h.p.Start("", []Monitored{{Type: "presentation", Name: "menu"}})
	h.p.AddEvent(Monitored{Type: "attribution", Name: "score"})
	h.p.RemoveEvent(Monitored{Type: "presentation", Name: "menu"})
	want := []Monitored{{Type: "attribution", Name: "score"}}
	if got := h.p.Monitored(); !slices.Equal(got, want) {
		t.Fatalf("monitored = %v, want %v", got, want)
	}
	if got := heardOf(h.settled()); len(got) != 1 {
		t.Fatalf("heard %v, want only the start: the list is not an event (D.5.5)", got)
	}
}

func TestAnAssessmentReadsAnAttributeOrCallsAFunction(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		level = 7
		function total() return level * 2 end
		flag = true
	`})
	for name, want := range map[string]string{"level": "7", "total": "14", "flag": "true"} {
		if got, ok := h.p.Assess(name); !ok || got != want {
			t.Errorf("Assess(%q) = %q, %v, want %q", name, got, ok, want)
		}
	}
	if _, ok := h.p.Assess("missing"); ok {
		t.Error("a nil global gave a value, want none so the RuntimeState value is read")
	}
}

func TestAnAssessmentPastTheDeadlineGivesNoValue(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		level = 1
		event.register(function(evt)
			event.post('out', {class='user'})
			local t = os.time() while os.time() - t < 2 do end
		end)
	`})
	h.p.Start("", nil)
	for busy := false; !busy; {
		h.mu.Lock()
		busy = len(h.outs) > 0
		h.mu.Unlock()
		time.Sleep(time.Millisecond)
	}
	if _, ok := h.p.Assess("level"); ok {
		t.Fatal("an assessment answered while a handler ran past the deadline")
	}
}

func TestAnErrorInAnAssessedFunctionGivesNoValueAndIsSent(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `function total() error('no total') end`})
	if _, ok := h.p.Assess("total"); ok {
		t.Fatal("a failed assessment gave a value")
	}
	if errs := errorsOf(h.settled()); len(errs) != 1 {
		t.Fatalf("errors = %v, want the assessment's error, which aborts the object (D.3.2 p.362)", errs)
	}
}

func TestAClosedStateGivesNoAssessment(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `level = 1`})
	h.p.Stop("")
	h.settled()
	if _, ok := h.p.Assess("level"); ok {
		t.Fatal("a closed state answered an assessment")
	}
}
