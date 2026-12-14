package conformance_test

import (
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

const abortContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/>
<body id="main"><media id="m" src="m.png"/><media id="idle" src="idle.png"/></body></ncl>`

// A.3.9 p.129: an abort leaves the Event sleeping without counting an occurrence, and the wire says so (wire-contract.md: state is sleeping, occurring or paused).
func TestKernelAFirstRunAbortPublishesSleeping(t *testing.T) {
	s := openContractBundle(t, abortContract)
	s = handled(t, s, contractEpoch, boundary.Act{Action: boundary.Start, Path: "m"})
	_, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: boundary.Abort, Path: "m"}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	if got, ok := retainedPresentation(out, "main/m", boundary.LeafState); !ok || got != "sleeping" {
		t.Fatalf("m's state = %#v (published %v), want \"sleeping\"", got, ok)
	}
	if got, ok := retainedPresentation(out, "main/m", boundary.LeafOccurrences); ok && got != 0 {
		t.Fatalf("m's occurrences = %#v, want its retained 0 kept", got)
	}
}

func retainedPresentation(out boundary.Output, path string, leaf boundary.Leaf) (any, bool) {
	var value any
	published := false
	for _, batch := range out.Batches {
		for _, message := range batch.Messages {
			if r, ok := message.(boundary.Retained); ok && r.At.Path == path && r.At.Leaf == leaf && r.At.Event == boundary.PresentationEvent && r.At.Interface == "" {
				value, published = r.Value, true
			}
		}
	}
	return value, published
}

// A.3.9 p.129: a stop on a sleeping Event changes nothing (Table A.22), so the wire still publishes nothing for it.
func TestKernelANeverStartedEventStaysUnpublished(t *testing.T) {
	s := openContractBundle(t, abortContract)
	_, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: boundary.Stop, Path: "idle"}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	for _, leaf := range []boundary.Leaf{boundary.LeafState, boundary.LeafOccurrences} {
		if got, ok := retainedPresentation(out, "main/idle", leaf); ok {
			t.Fatalf("idle published %v = %#v, want nothing for an Event that never started", leaf, got)
		}
	}
}
