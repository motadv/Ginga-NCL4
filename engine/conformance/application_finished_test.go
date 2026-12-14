package conformance_test

import (
	"slices"
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

// A.3.22.2 p.172: stopDocument does not end the application, so only clearing the app releases the renderer.
func TestKernelClearingReleasesTheRendererAndStopDocumentDoesNot(t *testing.T) {
	s := openContractBundleExpectingPlayer(t, restartContract)
	s = step(t, s, 0, boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}})
	s = step(t, s, 0, boundary.Run{})

	s, out := editInput(t, s, at(1), `{"command":"stopDocument"}`)
	wantOutcome(t, out, boundary.OutcomeApplied)
	if releasesTheRenderer(out) {
		t.Fatal("stopDocument released the renderer")
	}

	_, out = kernel.Handle(s, boundary.Input{At: at(2), Body: boundary.Clear{}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	if !releasesTheRenderer(out) {
		t.Fatal("clearing the app kept the renderer")
	}
}

func releasesTheRenderer(out boundary.Output) bool {
	return slices.ContainsFunc(out.Batches, func(b boundary.Batch) bool {
		return slices.Contains(b.Scripts, boundary.ScriptInstruction(boundary.ScriptRenderer("")))
	})
}
