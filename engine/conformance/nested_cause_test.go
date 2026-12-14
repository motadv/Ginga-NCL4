package conformance_test

import (
	"slices"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/bundle"
)

// A nested Reaction reaches Metrics and the e2e harness by the path the parent publishes, not the child's own one.
func TestANestedReactionNamesItsCauseUnderTheMedia(t *testing.T) {
	files := map[string]string{
		"main.ncl": `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="cause" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="document" src="child.ncl" />
  </body>
</ncl>`,
		"child.ncl": `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="causeChild" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="childBody">
    <port id="pVideo" component="video" />
    <port id="pKeep" component="keep" />
    <media id="video" src="video.png" />
    <media id="keep" src="keep.png" />
  </body>
</ncl>`,
	}
	result, err := bundle.LoadApp("", files, "")
	if err != nil {
		t.Fatal(err)
	}
	loaded := result.TakeLoaded()
	at := time.UnixMilli(1_700_000_000_000)
	loaded.App, loaded.Epoch = boundary.AppID{Service: "conformance", ID: "app"}, at
	state, err := kernel.Open(loaded)
	if err != nil {
		t.Fatal(err)
	}
	state, _ = kernel.Handle(state, boundary.Input{At: at, Body: boundary.Run{}})
	_, out := kernel.Handle(state, boundary.Input{At: at.Add(time.Second), Body: boundary.PlayerReport{
		Event:  boundary.AutonomousEvent{ComponentPath: "document/childBody/video", EventClass: boundary.PresentationEvent},
		Report: boundary.Report{State: boundary.StateSleeping},
	}})
	var causes []string
	for _, batch := range out.Batches {
		if batch.Reaction != nil {
			causes = append(causes, batch.Reaction.Cause.Input)
		}
	}
	if !slices.Contains(causes, "document/childBody/video") {
		t.Fatalf("the nested report's Reaction causes = %v, want document/childBody/video", causes)
	}
}
