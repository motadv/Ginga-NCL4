package boundary

import (
	"encoding/json"
	"maps"
)

type ScriptInstance struct {
	Path string
	Seq  uint64
}

type ScriptInstruction interface{ scriptInstruction() }

type ScriptLaunch struct {
	Instance ScriptInstance
	Src      string
	Code     []byte
	Canvas   *CanvasSize
}

type CanvasSize struct{ Width, Height int }

type CanvasAnswered struct {
	Path   string
	Answer CanvasAnswer
}

func (CanvasAnswered) inputBody() {}

type MonitoredEvent struct{ Type, Name string }

type ScriptAction uint8

const (
	ScriptStart ScriptAction = iota
	ScriptStop
	ScriptPause
	ScriptResume
	ScriptAbort
	ScriptSet
	ScriptKey
	ScriptAddEvent
	ScriptRemoveEvent
	ScriptClose
)

type ScriptEvent struct {
	Instance  ScriptInstance
	Action    ScriptAction
	Label     string
	Property  string
	Value     string
	KeyType   string
	Key       string
	Monitored []MonitoredEvent
}

type ScriptSettings map[string]string

type ScriptRenderer string

func (ScriptLaunch) scriptInstruction()   {}
func (ScriptEvent) scriptInstruction()    {}
func (ScriptSettings) scriptInstruction() {}
func (ScriptRenderer) scriptInstruction() {}

type ScriptPosted struct {
	Instance    ScriptInstance
	Event       map[string]any
	Error       *ScriptError
	CheckedEdit *Edit `json:"-"`
	EditError   error `json:"-"`
}

func (p ScriptPosted) DecodeEdit() (Edit, error) {
	table := maps.Clone(p.Event)
	delete(table, "class")
	payload, err := json.Marshal(table)
	if err != nil {
		return Edit{}, err
	}
	var edit Edit
	err = json.Unmarshal(payload, &edit)
	return edit, err
}

func (ScriptPosted) inputBody() {}

type ScriptAssessment struct {
	Launch   ScriptLaunch
	Renderer string
	Property string
}

type Assessment func(ScriptAssessment) (string, bool)
