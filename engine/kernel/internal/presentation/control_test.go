package presentation_test

import (
	"slices"
	"testing"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/presentation"
	"ncl4/engine/kernel/view"
)

// #735: a Kernel call keeps one control, so it must drop what one request raised before the next,
// or the failure reaches Output twice. An Act on a path no node has raises Failed; the Advance after it raises nothing.
func TestAControlDropsOneRequestOutcomeBeforeTheNext(t *testing.T) {
	control := presentation.Begin(&presentation.State{}, view.EmptyKernel{})
	first := control.Handle(boundary.InputArrived{Body: boundary.Act{Action: boundary.Start, Path: "missing"}})
	if !raisesFailure(first) {
		t.Fatalf("the Act raised no failure: %+v", first)
	}
	if second := control.Handle(boundary.Advance{To: time.Unix(1, 0)}); raisesFailure(second) {
		t.Fatalf("the Advance raised the Act's failure again: %+v", second)
	}
}

func raisesFailure(reqs []boundary.Request) bool {
	return slices.ContainsFunc(reqs, func(req boundary.Request) bool {
		_, failed := req.(boundary.Failed)
		return failed
	})
}
