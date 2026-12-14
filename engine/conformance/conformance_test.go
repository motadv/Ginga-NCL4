package conformance_test

import (
	"log/slog"
	"os"
	"testing"
	"time"

	"ncl4/engine/conformance"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})))
	os.Exit(m.Run())
}

func TestTheCases(t *testing.T) {
	cases, err := conformance.Load("../../conformance")
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no cases under conformance/")
	}
	driver := scriptedEngine()
	for _, c := range cases {
		passed := t.Run(c.Dir, func(t *testing.T) {
			pending, err := conformance.Check(c, driver)
			if err != nil {
				t.Fatal(err)
			}
			if pending != "" {
				t.Skip(pending)
			}
		})
		if !passed {
			t.Fatalf("stopped at the first failure in sequence order: %s", c.Dir)
		}
	}
}

func scriptedEngine() conformance.Driver {
	return conformance.KernelDriver{Scripts: func(app boundary.AppID, epoch time.Time, read func(string) ([]byte, error), post func(boundary.ScriptPosted)) conformance.ScriptHost {
		return shell.NewSteppedScriptHost(app, epoch, read, post)
	}}
}

func TestNCLuaTimersFollowTheConformanceClock(t *testing.T) {
	// D.5.2 pp.383, 385.
	files := map[string]string{
		"main.ncl": `<ncl id="clock" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body>
    <port id="p" component="lua"/>
    <media id="lua" src="main.lua"><area id="ready" label="ready"/></media>
  </body>
</ncl>`,
		"main.lua": `
			event.timer(50, function()
				if math.abs(event.uptime() - 50) < 0.01 then
					event.post('out', {class='ncl', type='presentation', label='ready', action='start'})
				end
			end)
		`,
	}
	session, err := scriptedEngine().Open(conformance.Case{Files: files})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(session.Close)
	if _, err := session.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		at    float64
		state string
	}{{0.049, "sleeping"}, {0.050, "occurring"}} {
		if _, err := session.Step(step.at, conformance.Input{}); err != nil {
			t.Fatal(err)
		}
		if got := session.State("lua", conformance.Event{Type: "presentation", Interface: "ready"}); got != step.state {
			t.Fatalf("at %.3fs the area is %s, want %s", step.at, got, step.state)
		}
	}
}
