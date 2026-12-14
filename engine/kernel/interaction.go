package kernel

import (
	"ncl4/engine/kernel/internal/interaction"
)

// interactionReader lends Interaction's Focus to the modules that publish it.
type interactionReader struct {
	own *interaction.State
}

func (p interactionReader) Focus() (string, bool) { return p.own.Focus() }
