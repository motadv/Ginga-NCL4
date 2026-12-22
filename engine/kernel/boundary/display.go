package boundary

import "time"

// DisplayRecorded hands Display hold the Display record of a Player.
type DisplayRecorded struct {
	ID     string
	Screen Screen
}

// DisplayRemoved says a Player's Display record went.
type DisplayRemoved struct{ ID string }

// RendererChanged says which Player the scripts draw for; ID is empty when none remains.
type RendererChanged struct{ ID string }

// PlayerLeft says the last Display record went, so no Player remains.
type PlayerLeft struct{}

// HoldBodyStart asks Display hold to hold the body's start with Interface's <body> port while an expected Player is absent.
type HoldBodyStart struct {
	Interface string
	// StartTime is the instant the document started at, zero for one that starts now.
	StartTime time.Time
}

// BodyStartReleased says the body starts now, from Interface's <body> port.
type BodyStartReleased struct{ Interface string }

func (DisplayRecorded) kernelRequest()   {}
func (DisplayRemoved) kernelRequest()    {}
func (RendererChanged) kernelRequest()   {}
func (PlayerLeft) kernelRequest()        {}
func (HoldBodyStart) kernelRequest()     {}
func (BodyStartReleased) kernelRequest() {}

func (DisplayRecorded) Name() string   { return "display-recorded" }
func (DisplayRemoved) Name() string    { return "display-removed" }
func (RendererChanged) Name() string   { return "renderer-changed" }
func (PlayerLeft) Name() string        { return "player-left" }
func (HoldBodyStart) Name() string     { return "hold-body-start" }
func (BodyStartReleased) Name() string { return "body-start-released" }
