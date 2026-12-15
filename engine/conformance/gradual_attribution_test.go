package conformance_test

import (
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

const gradualContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="slide"><simpleCondition role="onBegin"/><simpleAction role="set" value="51%" duration="2s"/></causalConnector>
</connectorBase></head><body id="main">
<media id="go" src="go.png"/><media id="red" src="red.png"><property name="left" value="2%"/></media>
<link xconnector="slide"><bind role="onBegin" component="go"/><bind role="set" component="red" interface="left"/></link>
</body></ncl>`

func reactions(out boundary.Output) int {
	n := 0
	for _, b := range out.Batches {
		if b.Reaction != nil {
			n++
		}
	}
	return n
}

// A.3.14 pp.141–142, A.4.2.6 p.182: a 2s Gradual attribution is worked out from time, so only its start and its end are Reactions (ADR gradual-attribution).
func TestAGradualAttributionIsTwoReactions(t *testing.T) {
	s := openContractBundle(t, gradualContract)
	s = handled(t, s, contractEpoch, boundary.Act{Action: boundary.Start, Path: "red"})
	s, start := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: boundary.Start, Path: "go"}})
	if start.Err != nil {
		t.Fatal(start.Err)
	}
	if got := reactions(start); got != 1 {
		t.Fatalf("the set's start ran %d Reactions, want 1", got)
	}
	end := contractEpoch.Add(2 * time.Second)
	if got := s.NextDue(); !got.Equal(end) {
		t.Fatalf("next due = %v, want the change's end at 2s", got)
	}
	s, halfway := kernel.AdvanceTo(s, contractEpoch.Add(time.Second))
	if got := reactions(halfway); got != 0 {
		t.Fatalf("halfway ran %d Reactions, want none: nothing ticks", got)
	}
	if got := s.Property("red", "left"); got != "26.5%" {
		t.Fatalf("left halfway = %q, want 26.5%%", got)
	}
	s, ended := kernel.AdvanceTo(s, end.Add(time.Second))
	if got, causes := reactions(ended), timerCauses(ended); got != 1 || len(causes) != 1 || causes[0] != "gradual-attribution red#left" {
		t.Fatalf("the end ran %d Reactions caused by %q, want 1 by the change's end", got, causes)
	}
	if got := s.Property("red", "left"); got != "51%" {
		t.Fatalf("left at the end = %q, want 51%%", got)
	}
}
