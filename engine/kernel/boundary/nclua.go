package boundary

// ScriptCause names what caused a script's transition, as NCLua branches on it (A.4.5 p.188).
type ScriptCause int

const (
	// ScriptOther is every cause NCLua does not distinguish: a timer, another Reuse group member's attribution, a display or an invalidation.
	ScriptOther ScriptCause = iota
	ScriptCommanded
	ScriptReported
)

// PostScriptAttribution asks the NCLua bridge to post an attribution event to the script of Path, for a set no attribution transition followed (D.5.5 p.386).
type PostScriptAttribution struct{ Path, Property string }

// VetScriptEdit asks Interaction to refuse a script's edit that would give key control away before the edit goes on.
type VetScriptEdit struct {
	Object string
	Edit   EditArrived
}
type ScriptInstructed struct{ Instruction ScriptInstruction }
type ScriptPublished struct{ Message Message }

// ScriptEnded says the script of Object ended, so its launch is gone.
type ScriptEnded struct{ Object string }

func (PostScriptAttribution) kernelRequest() {}
func (VetScriptEdit) kernelRequest()         {}
func (ScriptInstructed) kernelRequest()      {}
func (ScriptPublished) kernelRequest()       {}
func (ScriptEnded) kernelRequest()           {}
func (PostScriptAttribution) Name() string   { return "post-script-attribution" }
func (VetScriptEdit) Name() string           { return "vet-script-edit" }
func (ScriptInstructed) Name() string        { return "script-instructed" }
func (ScriptPublished) Name() string         { return "script-published" }
func (ScriptEnded) Name() string             { return "script-ended" }
