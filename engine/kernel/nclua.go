package kernel

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/displayhold"
	"ncl4/engine/kernel/internal/nclua"
)

// ncluaReader lends the NCLua bridge's launches and assessments to the modules that read them.
type ncluaReader struct {
	own     *nclua.State
	display *displayhold.State
}

func (p ncluaReader) Launch(object string) *boundary.ScriptLaunch { return p.own.Launch(object) }

func (p ncluaReader) Assess(object, property string, query boundary.Assessment) (string, bool) {
	renderer := ""
	if p.display != nil {
		renderer = p.display.Player()
	}
	return p.own.Assess(object, property, renderer, query)
}
