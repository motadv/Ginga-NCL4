package boundary

import "ncl4/engine/ncl/document"

// Restart is what a repetition starts again, as data the Event's owner resolves when it runs.
type Restart interface{ restart() }

type (
	RestartAssign struct {
		Anchor document.Anchor
		Value  string
		// A Gradual attribution repeats once its change ends, each repetition from the value the property holds then.
		Duration Seconds
		By       string
	}
	RestartAnchor struct{ Anchor document.Anchor }
	RestartNode   struct{}
	RestartMedia  struct{}
)

func (RestartAssign) restart() {}
func (RestartAnchor) restart() {}
func (RestartNode) restart()   {}
func (RestartMedia) restart()  {}

// SetContentRepetitions asks Content time to give the Event its repetitions, dropping a restart its earlier ones left pending (A.3.9 p.133).
type SetContentRepetitions struct {
	Path        string
	Event       document.EventKey
	Repetitions int
	Delay       Seconds
	Restart     Restart
}

// ContentRestart asks the Event's owner to start again what a repetition repeats.
type ContentRestart struct {
	Path    string
	Restart Restart
}

func (SetContentRepetitions) kernelRequest() {}
func (ContentRestart) kernelRequest()        {}

func (SetContentRepetitions) Name() string { return "set-content-repetitions" }
func (ContentRestart) Name() string        { return "content-restart" }
