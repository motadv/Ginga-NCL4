package shell

import (
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/nclua"
	"ncl4/engine/shell/timer"
)

type ScriptHost struct {
	*nclua.Host
	epoch time.Time
}

type SteppedScriptHost struct {
	*nclua.Host
	*timer.Stepped
}

func NewSteppedScriptHost(app boundary.AppID, epoch time.Time, read func(string) ([]byte, error), post func(boundary.ScriptPosted)) *SteppedScriptHost {
	clock := timer.NewStepped(epoch)
	return &SteppedScriptHost{
		Stepped: clock,
		Host: nclua.NewHost(nclua.HostConfig{
			App: app, Read: read, Post: post,
			Canvas:    nclua.NewCanvasRelay(func(boundary.AppID, boundary.Message) error { return nil }),
			NewTimers: func() nclua.Timers { return clock.NewScript() },
		}),
	}
}

func newScriptHost(app boundary.AppID, epoch time.Time, deadline time.Duration, canvas *nclua.CanvasRelay, read func(string) ([]byte, error), post func(boundary.ScriptPosted)) *ScriptHost {
	host := &ScriptHost{epoch: epoch}
	host.Host = nclua.NewHost(nclua.HostConfig{
		App: app, Read: read, Deadline: deadline, Canvas: canvas, Post: post,
		NewTimers: func() nclua.Timers { return timer.NewRealtimeScript(host.epoch) },
	})
	return host
}
