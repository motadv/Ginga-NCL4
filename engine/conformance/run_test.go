package conformance_test

import (
	"encoding/json"
	"strings"
	"testing"

	"ncl4/engine/conformance"
)

const oneMedia = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/>
<body id="main"><port id="p" component="m"/><media id="m" src="m.png"><property name="level" value="1"/></media></body></ncl>`

func caseOf(t *testing.T, doc, steps string) conformance.Case {
	t.Helper()
	c := conformance.Case{Dir: "test", Files: map[string]string{"main.ncl": doc}}
	if err := json.Unmarshal([]byte(steps), &c.Steps); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAMetExpectationPasses(t *testing.T) {
	c := caseOf(t, oneMedia, `[{"input": {"run": true}, "state": {"m": {"state": "occurring", "properties": {"level": "1"}}}}]`)
	if err := conformance.Run(c, conformance.KernelDriver{}); err != nil {
		t.Fatal(err)
	}
}

func TestAMissedExpectationNamesItsStep(t *testing.T) {
	c := caseOf(t, oneMedia, `[{"input": {"run": true}}, {"input": {"stop": "m"}, "state": {"m": {"state": "occurring"}}}]`)
	err := conformance.Run(c, conformance.KernelDriver{})
	if err == nil || !strings.Contains(err.Error(), "step 2") || !strings.Contains(err.Error(), "m.state") {
		t.Fatalf("err = %v, want step 2's m.state named", err)
	}
}

const restartDoc = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>
  <descriptorBase><descriptor id="d" explicitDur="2s"/></descriptorBase>
  <connectorBase><causalConnector id="onBeginRestart">
    <simpleCondition role="onBegin"/>
    <compoundAction operator="seq"><simpleAction role="stop"/><simpleAction role="start"/></compoundAction>
  </causalConnector></connectorBase>
</head>
<body id="main">
  <port id="p" component="m"/>
  <media id="m" src="m.png"/>
  <media id="trig" src="t.png" descriptor="d"/>
  <link xconnector="onBeginRestart"><bind role="onBegin" component="trig"/><bind role="stop" component="m"/><bind role="start" component="m"/></link>
</body></ncl>`

func TestAStopThenStartInOneReactionIsARestart(t *testing.T) {
	c := caseOf(t, restartDoc, `[
		{"input": {"run": true}, "outputs": {"m": {"action": "start", "src": "m.png"}, "trig": null}},
		{"input": {"start": "trig"}, "outputs": {"m": {"action": "restart"}, "trig": {"action": "start"}}}
	]`)
	if err := conformance.Run(c, conformance.KernelDriver{}); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyAtMovesTime(t *testing.T) {
	c := caseOf(t, restartDoc, `[
		{"input": {"start": "trig"}},
		{"at": 1.9, "state": {"trig": {"state": "occurring"}}},
		{"at": 2, "state": {"trig": {"state": "sleeping"}}, "outputs": {"trig": {"action": "stop"}}}
	]`)
	if err := conformance.Run(c, conformance.KernelDriver{}); err != nil {
		t.Fatal(err)
	}
}

func TestANullOutputMeansNone(t *testing.T) {
	c := caseOf(t, oneMedia, `[{"input": {"run": true}, "outputs": {"m": {"action": null, "properties": null, "preparation": "prepare"}}}]`)
	err := conformance.Run(c, conformance.KernelDriver{})
	if err == nil || !strings.Contains(err.Error(), "outputs m") {
		t.Fatalf("err = %v, want outputs m named", err)
	}
}

func TestAPendingCaseThatFailsIsPending(t *testing.T) {
	c := caseOf(t, oneMedia, `[{"input": {"run": true}, "state": {"m": {"state": "sleeping"}}}]`)
	c.Pending = "https://github.com/motadv/NCL4/issues/1"
	pending, err := conformance.Check(c, conformance.KernelDriver{})
	if err != nil || !strings.Contains(pending, c.Pending) {
		t.Fatalf("pending, err = %q, %v; want pending on its issue", pending, err)
	}
}

func TestAPendingCaseThatPassesFails(t *testing.T) {
	c := caseOf(t, oneMedia, `[{"input": {"run": true}, "state": {"m": {"state": "occurring"}}}]`)
	c.Pending = "https://github.com/motadv/NCL4/issues/1"
	if _, err := conformance.Check(c, conformance.KernelDriver{}); err == nil || !strings.Contains(err.Error(), "remove its pending mark") {
		t.Fatalf("err = %v, want the mark's removal asked", err)
	}
}

func TestAStartThenStopInOneReactionLeavesOnlyThePreparation(t *testing.T) {
	doc := strings.NewReplacer(
		`<simpleAction role="stop"/><simpleAction role="start"/>`, `<simpleAction role="start"/><simpleAction role="stop"/>`,
		`<port id="p" component="m"/>`, ``,
	).Replace(restartDoc)
	c := caseOf(t, doc, `[{"input": {"start": "trig"}, "state": {"m": {"state": "sleeping"}}, "outputs": {"m": {"action": null, "properties": null, "preparation": "prepare"}}}]`)
	if err := conformance.Run(c, conformance.KernelDriver{}); err != nil {
		t.Fatal(err)
	}
}

type diagnosticDriver struct {
	diagnostics []map[string]any
}

func (d diagnosticDriver) Open(c conformance.Case) (conformance.Session, error) {
	s, err := conformance.KernelDriver{}.Open(c)
	return diagnosticSession{s, d.diagnostics}, err
}

type diagnosticSession struct {
	conformance.Session
	raised []map[string]any
}

func (s diagnosticSession) StepDiagnostics() []map[string]any { return s.raised }

func TestARaisedDiagnosticMeetsItsExpectation(t *testing.T) {
	c := caseOf(t, oneMedia, `[{"input": {"start": "m"}, "diagnostics": [{"code": "path-ends-nowhere", "path": "m"}]}]`)
	d := diagnosticDriver{[]map[string]any{{"code": "value-unreadable", "path": "m"}, {"code": "path-ends-nowhere", "path": "m", "interface": "x"}}}
	if err := conformance.Run(c, d); err != nil {
		t.Fatal(err)
	}
}

func TestADiagnosticNotRaisedNamesItsStep(t *testing.T) {
	c := caseOf(t, oneMedia, `[{"input": {"run": true}}, {"input": {"start": "m"}, "diagnostics": [{"code": "path-ends-nowhere", "path": "m"}]}]`)
	err := conformance.Run(c, diagnosticDriver{[]map[string]any{{"code": "path-ends-nowhere", "path": "other"}}})
	if err == nil || !strings.Contains(err.Error(), "step 2") || !strings.Contains(err.Error(), "diagnostics") {
		t.Fatalf("err = %v, want step 2's diagnostics named", err)
	}
}

func TestAnEditIsAppliedAndAnswered(t *testing.T) {
	c := caseOf(t, oneMedia, `[
		{"input": {"run": true}},
		{"input": {"edit": {"command": "setPropertyValue", "nodeId": "m", "propertyId": "level", "value": "2"}},
		 "state": {"m": {"properties": {"level": "2"}}},
		 "editResults": [{"command": "setPropertyValue", "scope": "document", "outcome": "applied"}]}
	]`)
	if err := conformance.Run(c, conformance.KernelDriver{}); err != nil {
		t.Fatal(err)
	}
}

func TestAnEditResultNotAnsweredNamesItsStep(t *testing.T) {
	c := caseOf(t, oneMedia, `[
		{"input": {"run": true}},
		{"input": {"edit": {"command": "saveDocument"}}, "editResults": [{"command": "saveDocument", "outcome": "applied"}]}
	]`)
	err := conformance.Run(c, conformance.KernelDriver{})
	if err == nil || !strings.Contains(err.Error(), "step 2") || !strings.Contains(err.Error(), "editResults") {
		t.Fatalf("err = %v, want step 2's editResults named", err)
	}
}
