package conformance_test

import (
	"fmt"
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

// A.3.9 p.134; ADR Void (#591): absent values stay unknown through Boolean statements.
func TestKernelStatementsWithVoidAreThreeValued(t *testing.T) {
	for _, tc := range []struct {
		name, operator, negated, other string
		holds                          bool
	}{
		{"unknown or true", "or", "false", "v", true},
		{"unknown or false", "or", "false", "no", false},
		{"unknown and true", "and", "false", "v", false},
		{"unknown and false", "and", "false", "no", false},
		{"negated unknown or true", "or", "true", "no", true},
		{"negated unknown and true", "and", "true", "no", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := fmt.Sprintf(`<ncl id="test" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase><causalConnector id="c">
   <compoundCondition operator="and"><simpleCondition role="onBegin"/>
    <compoundStatement operator="%s" isNegated="%s">
     <assessmentStatement comparator="eq"><attributeAssessment role="missing" eventType="attribution"/><valueAssessment value="v"/></assessmentStatement>
     <assessmentStatement comparator="eq"><attributeAssessment role="known" eventType="attribution"/><valueAssessment value="%s"/></assessmentStatement>
    </compoundStatement>
   </compoundCondition><simpleAction role="start"/></causalConnector></connectorBase></head><body>
   <media id="go" src="go.png"/><media id="gate" src="gate.png"><property name="p" value="v"/></media><media id="result" src="result.png"/>
   <link xconnector="c"><bind role="onBegin" component="go"/><bind role="missing" component="void" interface="p"/><bind role="known" component="gate" interface="p"/><bind role="start" component="result"/></link>
   </body></ncl>`, tc.operator, tc.negated, tc.other)
			s := actAt(t, openContractBundle(t, text), 0, boundary.Act{Action: boundary.Start, Path: "go"})
			want := "sleeping"
			if tc.holds {
				want = "occurring"
			}
			if got := s.EventState("result", kernel.Event{Type: "presentation"}); got != want {
				t.Fatalf("result = %s, want %s", got, want)
			}
		})
	}
}

// A.3.9 p.133; ADR Void (#591): a no-op in seq still consumes its delay.
func TestKernelAVoidActionKeepsItsDelayAndOtherPendingLinkWork(t *testing.T) {
	s := openContractBundle(t, `<ncl id="test" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase><causalConnector id="c"><simpleCondition role="onBegin"/><compoundAction operator="seq"><simpleAction role="start" delay="2s"/><simpleAction role="set" value="v"/></compoundAction></causalConnector></connectorBase></head><body><media id="go" src="go.png"/><media id="result" src="result.png"><property name="p" value="before"/></media><link xconnector="c"><bind role="onBegin" component="go"/><bind role="start" component="missing"/><bind role="set" component="result" interface="p"/></link></body></ncl>`)
	s = actAt(t, s, 0, boundary.Act{Action: boundary.Start, Path: "go"})
	s, out := editInput(t, s, at(1), `{"command":"addNode","xmlNode":"<media id=\"unrelated\" src=\"u.png\"/>"}`)
	wantOutcome(t, out, boundary.OutcomeApplied)
	s, _ = kernel.AdvanceTo(s, at(1.9))
	if got := s.Property("result", "p"); got != "before" {
		t.Fatalf("before delay = %s", got)
	}
	s, _ = kernel.AdvanceTo(s, at(2))
	if got := s.Property("result", "p"); got != "v" {
		t.Fatalf("after delay and unrelated edit = %s", got)
	}
}

// ADR Void (#591): voided reports only references whose reachability changed in this edit.
func TestKernelRemovingALinkDoesNotReportAnAlreadyVoidBind(t *testing.T) {
	s := openContractBundle(t, `<ncl id="test" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase><causalConnector id="c"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector></connectorBase></head><body><media id="a" src="a.png"/><link id="first" xconnector="c"><bind role="onBegin" component="a"/><bind role="start" component="a"/></link><link xconnector="c"><bind role="onBegin" component="missing"/><bind role="start" component="a"/></link><link id="alreadyVoid" xconnector="c"><bind role="onBegin" component="missing"/><bind role="start" component="a"/></link></body></ncl>`)
	_, out := editInput(t, s, at(0), `{"command":"removeLink","linkId":"first"}`)
	wantOutcome(t, out, boundary.OutcomeApplied)
	for _, b := range out.Batches {
		for _, message := range b.Messages {
			if result, ok := message.(boundary.EditResult); ok && result.Voided != nil {
				t.Fatalf("already Void references reported: %+v", result.Voided)
			}
		}
	}
}
