package boundary

import "time"

// RunCatchUp asks the composer to start the body at From, already past, and to run it to the present in this Reaction (A.3.22.2 Table A.38).
type RunCatchUp struct {
	Interface string
	From      time.Time
}

// CatchUpBegan says the document's clock stands at From: until CatchUpEnded nothing waits for the Player and nothing is published.
type CatchUpBegan struct{ From time.Time }

// CatchUpEnded says the document reached At, the present.
type CatchUpEnded struct{ At time.Time }

func (RunCatchUp) kernelRequest()   {}
func (CatchUpBegan) kernelRequest() {}
func (CatchUpEnded) kernelRequest() {}

func (RunCatchUp) Name() string   { return "run-catch-up" }
func (CatchUpBegan) Name() string { return "catch-up-began" }
func (CatchUpEnded) Name() string { return "catch-up-ended" }
