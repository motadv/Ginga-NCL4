package nclua

import (
	"context"
	"log/slog"
	"slices"
	"sync/atomic"
	"time"

	"ncl4/engine/kernel/boundary"
)

type HostConfig struct {
	App       boundary.AppID
	Canvas    *CanvasRelay
	Read      func(string) ([]byte, error)
	NewTimers func() Timers
	Deadline  time.Duration
	Post      func(boundary.ScriptPosted)
}

type Host struct {
	cfg      HostConfig
	players  map[boundary.ScriptInstance]*hostedPlayer
	retired  []*Player
	settings atomic.Pointer[boundary.ScriptSettings]
	renderer string
}

type hostedPlayer struct {
	player *Player
	canvas *canvasEndpoint
}

func NewHost(cfg HostConfig) *Host {
	return &Host{cfg: cfg, players: make(map[boundary.ScriptInstance]*hostedPlayer)}
}

func (h *Host) CloseCanvases(instructions []boundary.ScriptInstruction) {
	for _, i := range instructions {
		if event, ok := i.(boundary.ScriptEvent); ok && endsScript(event) {
			if hosted := h.players[event.Instance]; hosted != nil {
				hosted.canvas.close()
			}
		}
	}
}

func (h *Host) Carry(instructions []boundary.ScriptInstruction) {
	if len(instructions) == 0 {
		return
	}
	for _, instruction := range instructions {
		if settings, ok := instruction.(boundary.ScriptSettings); ok {
			h.settings.Store(&settings)
		}
	}
	h.retired = slices.DeleteFunc(h.retired, func(p *Player) bool {
		select {
		case <-p.done:
			return true
		default:
			return false
		}
	})
	for _, instruction := range instructions {
		switch i := instruction.(type) {
		case boundary.ScriptRenderer:
			h.cfg.Canvas.setRenderer(h, string(i))
		case boundary.ScriptLaunch:
			h.launch(i, slices.ContainsFunc(instructions, func(next boundary.ScriptInstruction) bool {
				event, ok := next.(boundary.ScriptEvent)
				return ok && event.Instance == i.Instance && endsScript(event)
			}))
		case boundary.ScriptEvent:
			h.instruct(i)
		}
	}
}

func (h *Host) launch(i boundary.ScriptLaunch, ending bool) *hostedPlayer {
	if hosted := h.players[i.Instance]; hosted != nil {
		return hosted
	}
	canvas := &canvasEndpoint{host: h, path: i.Instance.Path, closed: ending}
	player := Launch(Config{
		Object: i.Instance.Path, Src: i.Src, Code: i.Code, Read: h.cfg.Read,
		Timers: h.cfg.NewTimers(), Deadline: h.cfg.Deadline,
		Settings: h.settingValues, Canvas: i.Canvas, CanvasRead: canvas.read,
		Send: func(out Out) {
			if out.Canvas != nil {
				canvas.draw(out.Canvas)
				return
			}
			h.cfg.Post(boundary.ScriptPosted{Instance: i.Instance, Event: out.Event, Error: out.Error})
		},
		Log: func(level slog.Level, line string) { slog.Log(context.Background(), level, line) },
	})
	hosted := &hostedPlayer{player: player, canvas: canvas}
	h.players[i.Instance] = hosted
	return hosted
}

func (h *Host) settingValues() map[string]string {
	if s := h.settings.Load(); s != nil {
		return *s
	}
	return nil
}

func (h *Host) instruct(i boundary.ScriptEvent) {
	hosted := h.players[i.Instance]
	if hosted == nil {
		return
	}
	ending := endsScript(i)
	if ending {
		hosted.canvas.close()
	}
	p := hosted.player
	switch i.Action {
	case boundary.ScriptStart:
		p.Start(i.Label, i.Monitored)
	case boundary.ScriptStop:
		p.Stop(i.Label)
	case boundary.ScriptPause:
		p.Pause(i.Label)
	case boundary.ScriptResume:
		p.Resume(i.Label)
	case boundary.ScriptAbort:
		p.Abort(i.Label)
	case boundary.ScriptSet:
		p.Set(i.Property, i.Value)
	case boundary.ScriptKey:
		p.Key(i.KeyType, i.Key)
	case boundary.ScriptAddEvent:
		for _, m := range i.Monitored {
			p.AddEvent(m)
		}
	case boundary.ScriptRemoveEvent:
		for _, m := range i.Monitored {
			p.RemoveEvent(m)
		}
	case boundary.ScriptClose:
		p.Close()
	}
	if ending {
		delete(h.players, i.Instance)
		h.retired = append(h.retired, p)
	}
}

func endsScript(i boundary.ScriptEvent) bool {
	return i.Action == boundary.ScriptClose || (i.Label == "" && (i.Action == boundary.ScriptStop || i.Action == boundary.ScriptAbort))
}

func (h *Host) Assess(query boundary.ScriptAssessment) (string, bool) {
	// A.4.5 p.188 allows a Link to ask about the instance that started in this Reaction.
	h.cfg.Canvas.setRenderer(h, query.Renderer)
	return h.launch(query.Launch, false).player.Assess(query.Property)
}

func (h *Host) Settle() {
	for _, hosted := range h.players {
		hosted.player.Settle()
	}
	for _, p := range h.retired {
		p.Settle()
	}
}

func (h *Host) Monitored(instance boundary.ScriptInstance) []boundary.MonitoredEvent {
	if hosted := h.players[instance]; hosted != nil {
		return hosted.player.Monitored()
	}
	return nil
}

func (h *Host) Answer(path string, answer boundary.CanvasAnswer) {
	h.cfg.Canvas.Answer(h.cfg.App, path, answer)
}
