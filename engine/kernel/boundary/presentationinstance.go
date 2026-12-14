package boundary

import "ncl4/engine/ncl/document"

// InstanceStarted says Member joined Presentation instance Instance; Changed says the shared instance itself began.
type InstanceStarted struct {
	Instance string
	Member   string
	Changed  bool
}

// InstancePaused says Member of Presentation instance Instance paused; Changed says the shared instance moved from occurring to paused.
type InstancePaused struct {
	Instance string
	Member   string
	Changed  bool
}

// InstanceResumed says Member of Presentation instance Instance resumed; Changed says the shared instance moved from paused to occurring.
type InstanceResumed struct {
	Instance string
	Member   string
	Changed  bool
}

// InstanceEnded says Member left Presentation instance Instance through Action; Changed says the shared instance itself ended.
type InstanceEnded struct {
	Instance string
	Member   string
	Action   document.Action
	Changed  bool
}

// MainEventChosen says a sleeping media chose Main as its Main event on Presentation instance Instance (A.4.2.1).
type MainEventChosen struct {
	Instance string
	Path     string
	Main     document.Anchor
}

// InstanceStartSettled says a released Pending start finished presenting its starting Reuse group members on Instance.
type InstanceStartSettled struct{ Instance string }

func (InstanceStarted) kernelRequest()      {}
func (InstancePaused) kernelRequest()       {}
func (InstanceResumed) kernelRequest()      {}
func (InstanceEnded) kernelRequest()        {}
func (MainEventChosen) kernelRequest()      {}
func (InstanceStartSettled) kernelRequest() {}

func (InstanceStarted) Name() string      { return "instance-started" }
func (InstancePaused) Name() string       { return "instance-paused" }
func (InstanceResumed) Name() string      { return "instance-resumed" }
func (InstanceEnded) Name() string        { return "instance-ended" }
func (MainEventChosen) Name() string      { return "main-event-chosen" }
func (InstanceStartSettled) Name() string { return "instance-start-settled" }
