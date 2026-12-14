package boundary

// CurrentFocus and CurrentKeyMaster are the application group's variables the Interaction module keeps (A.3.5 p.114).
const (
	CurrentFocus     = "application.currentFocus"
	CurrentKeyMaster = "application.currentKeyMaster"
)

// InitialFocusAwaited says the body's start waits for Path's display before Focus starts.
type InitialFocusAwaited struct{ Path string }

// InitialFocusSettled says Path's start no longer waits for its display.
type InitialFocusSettled struct{ Path string }

// KeyControlOffered asks whether the media Path, just selected by the activation key, takes key control.
type KeyControlOffered struct{ Path string }

// FocusMoved says Focus went from one media to another, or its selection changed, so the projection publishes it.
type FocusMoved struct{ From, To string }

// KeySelected asks Presentation control to select by Key every presented media listening for it; Focused is the media the activation key selected.
type KeySelected struct{ Key, Focused string }

// SettingSet asks for an application group variable to be set, whether or not a settings node declares it (per-node-topics).
type SettingSet struct{ Variable, Value string }

// ScriptKeyed asks for a key event to go to the script Script.
type ScriptKeyed struct {
	Script    ScriptInstance
	Type, Key string
}

func (InitialFocusAwaited) kernelRequest() {}
func (InitialFocusSettled) kernelRequest() {}
func (KeyControlOffered) kernelRequest()   {}
func (FocusMoved) kernelRequest()          {}
func (KeySelected) kernelRequest()         {}
func (SettingSet) kernelRequest()          {}
func (ScriptKeyed) kernelRequest()         {}

func (InitialFocusAwaited) Name() string { return "initial-focus-awaited" }
func (InitialFocusSettled) Name() string { return "initial-focus-settled" }
func (KeyControlOffered) Name() string   { return "key-control-offered" }
func (FocusMoved) Name() string          { return "focus-moved" }
func (KeySelected) Name() string         { return "key-selected" }
func (SettingSet) Name() string          { return "setting-set" }
func (ScriptKeyed) Name() string         { return "script-keyed" }
