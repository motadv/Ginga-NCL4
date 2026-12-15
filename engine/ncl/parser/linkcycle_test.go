package parser_test

import (
	"strings"
	"testing"
)

func TestLinksThatCauseEachOtherWithinOneInstantAreWarnedOnTheFirst(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="stopOnBegin" xconnector="onBeginStop">
      <linkParam name="stopDelay" value="0s"/>
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a"/>
    </link>
    <link id="restart" xconnector="onEndStart">
      <bind role="onEnd" component="a"/>
      <bind role="start" component="a"/>
    </link>`)
	want := "warn: link-cycle: links may cause each other forever within one instant: stopOnBegin → restart → stopOnBegin"
	if len(w) != 1 || !strings.Contains(w[0], want) {
		t.Errorf("want one warning %q, got: %v", want, w)
	}
}

const cycleConnectors = `
    <connectorBase>
      <causalConnector id="onBeginStop">
        <simpleCondition role="onBegin"/>
        <simpleAction role="stop" delay="$stopDelay"/>
        <connectorParam name="stopDelay"/>
      </causalConnector>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onEndStartLater">
        <simpleCondition role="onEnd"/>
        <compoundAction operator="seq">
          <simpleAction role="set" value="1" delay="1s"/>
          <simpleAction role="start"/>
        </compoundAction>
      </causalConnector>
      <causalConnector id="onEndSetThenStart">
        <simpleCondition role="onEnd"/>
        <compoundAction operator="seq">
          <simpleAction role="set" value="1" delay="$setDelay"/>
          <simpleAction role="start"/>
        </compoundAction>
        <connectorParam name="setDelay"/>
      </causalConnector>
      <causalConnector id="onEndAttributionStart">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onBeginStopStart">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq">
          <simpleAction role="stop"/>
          <simpleAction role="start"/>
        </compoundAction>
      </causalConnector>
      <causalConnector id="onEndAttributionSet">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/>
        <simpleAction role="set" value="1"/>
      </causalConnector>
      <causalConnector id="onBeginHide">
        <simpleCondition role="onBegin"/>
        <simpleAction role="hide" eventType="presentation" actionType="stop"/>
      </causalConnector>
      <causalConnector id="onEndStopAs">
        <simpleCondition role="onEnd"/>
        <simpleAction role="stop" actionType="$act"/>
        <connectorParam name="act"/>
      </causalConnector>
      <causalConnector id="onBeginSet">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="1"/>
      </causalConnector>
    </connectorBase>`

func linkCycleWarnings(t *testing.T, media, links string) []string {
	t.Helper()
	doc := `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>` + cycleConnectors + `
  </head>
  <body>
    <port id="entry" component="a"/>` + media + links + `
  </body>
</ncl>`
	var cycles []string
	for _, d := range parse(t, map[string]string{"main.ncl": doc}) {
		if strings.Contains(d, ": link-cycle: ") {
			cycles = append(cycles, d)
		}
	}
	return cycles
}

// A.3.9 p.132: a role that is not a reserved value acts by its eventType and actionType.
func TestALinkCycleThroughANonReservedActionRoleIsWarned(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="hideOnBegin" xconnector="onBeginHide">
      <bind role="onBegin" component="a"/>
      <bind role="hide" component="a"/>
    </link>
    <link id="restart" xconnector="onEndStart">
      <bind role="onEnd" component="a"/>
      <bind role="start" component="a"/>
    </link>`)
	want := "warn: link-cycle: links may cause each other forever within one instant: hideOnBegin → restart → hideOnBegin"
	if len(w) != 1 || !strings.Contains(w[0], want) {
		t.Errorf("want one warning %q, got: %v", want, w)
	}
}

// A.3.9 p.134: an actionType written $name takes the link's value before the action is read.
func TestALinkCycleThroughAnActionTypeParameterIsWarned(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="stopOnBegin" xconnector="onBeginStop">
      <linkParam name="stopDelay" value="0s"/>
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a"/>
    </link>
    <link id="restart" xconnector="onEndStopAs">
      <linkParam name="act" value="start"/>
      <bind role="onEnd" component="a"/>
      <bind role="stop" component="a"/>
    </link>`)
	if len(w) != 1 {
		t.Errorf("want one cycle warning, got: %v", w)
	}
}

const mediaA = `<media id="a" src="a.mp4"><property name="x"/></media>`

func TestRestartingAMediaOnItsEndIsNoLinkCycle(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="restart" xconnector="onEndStart">
      <bind role="onEnd" component="a"/>
      <bind role="start" component="a"/>
    </link>`)
	if len(w) != 0 {
		t.Errorf("expected no cycle warning, got: %v", w)
	}
}

// A.3.9 p.133: a delayed action waits before it is performed.
func TestADelayedActionBreaksALinkCycle(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="stopOnBegin" xconnector="onBeginStop">
      <linkParam name="stopDelay" value="1s"/>
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a"/>
    </link>
    <link id="restart" xconnector="onEndStart">
      <bind role="onEnd" component="a"/>
      <bind role="start" component="a"/>
    </link>`)
	if len(w) != 0 {
		t.Errorf("expected no cycle warning, got: %v", w)
	}
}

func TestAZeroDelayParamKeepsALinkCycle(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="stopOnBegin" xconnector="onBeginStop">
      <linkParam name="stopDelay" value="0s"/>
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a"/>
    </link>
    <link id="restart" xconnector="onEndStart">
      <bind role="onEnd" component="a"/>
      <bind role="start" component="a"/>
    </link>`)
	if len(w) != 1 {
		t.Errorf("expected one cycle warning, got: %v", w)
	}
}

// A.3.9 p.133: a seq initiates its actions in order.
func TestASeqDelayDelaysTheActionsAfterIt(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="stopOnBegin" xconnector="onBeginStop">
      <linkParam name="stopDelay" value="0s"/>
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a"/>
    </link>
    <link id="restartLater" xconnector="onEndStartLater">
      <bind role="onEnd" component="a"/>
      <bind role="set" component="a" interface="x"/>
      <bind role="start" component="a"/>
    </link>`)
	if len(w) != 0 {
		t.Errorf("expected no cycle warning, got: %v", w)
	}
}

// A.3.9 p.128: an attribution occurs while a property's value is set.
func TestASetEndsAnAttributionAnotherLinkWaitsOn(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="setOnBegin" xconnector="onBeginSet">
      <bind role="onBegin" component="a"/>
      <bind role="set" component="a" interface="x"/>
    </link>
    <link id="startOnSetEnd" xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="a" interface="x"/>
      <bind role="start" component="a"/>
    </link>`)
	if len(w) != 1 {
		t.Fatalf("expected one cycle warning, got: %v", w)
	}
	if !strings.Contains(w[0], "setOnBegin") || !strings.Contains(w[0], "startOnSetEnd") {
		t.Errorf("warning %q does not name both links", w[0])
	}
}

func TestStartingAnOccurringEventIsNoLinkCycle(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="startOnBegin" xconnector="onBeginStart">
      <bind role="onBegin" component="a"/>
      <bind role="start" component="a"/>
    </link>`)
	if len(w) != 0 {
		t.Errorf("expected no cycle warning, got: %v", w)
	}
}

func TestALinkLeavingTheStateItWaitsOnLoopsOnItself(t *testing.T) {
	for name, links := range map[string]string{
		"stop then start": `
    <link id="self" xconnector="onBeginStopStart">
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a"/>
      <bind role="start" component="a"/>
    </link>`,
		"set on its own end": `
    <link id="self" xconnector="onEndAttributionSet">
      <bind role="onEndAttribution" component="a" interface="x"/>
      <bind role="set" component="a" interface="x"/>
    </link>`,
	} {
		w := linkCycleWarnings(t, mediaA, links)
		if len(w) != 1 || !strings.Contains(w[0], "self → self") {
			t.Errorf("%s: expected one warning naming self → self, got: %v", name, w)
		}
	}
}

func TestAZeroBindParamDelayOverAPositiveLinkParamKeepsALinkCycle(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="stopOnBegin" xconnector="onBeginStop">
      <linkParam name="stopDelay" value="1s"/>
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a">
        <bindParam name="stopDelay" value="0s"/>
      </bind>
    </link>
    <link id="restart" xconnector="onEndStart">
      <bind role="onEnd" component="a"/>
      <bind role="start" component="a"/>
    </link>`)
	if len(w) != 1 {
		t.Errorf("expected one cycle warning, got: %v", w)
	}
}

func TestAPositiveBindParamDelayBreaksALinkCycle(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="stopOnBegin" xconnector="onBeginStop">
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a">
        <bindParam name="stopDelay" value="1s"/>
      </bind>
    </link>
    <link id="restart" xconnector="onEndStart">
      <bind role="onEnd" component="a"/>
      <bind role="start" component="a"/>
    </link>`)
	if len(w) != 0 {
		t.Errorf("expected no cycle warning, got: %v", w)
	}
}

func TestASeqBindDelayLeavesTheNextSiblingInTheSameInstant(t *testing.T) {
	w := linkCycleWarnings(t, mediaA, `
    <link id="stopOnBegin" xconnector="onBeginStop">
      <linkParam name="stopDelay" value="0s"/>
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a"/>
    </link>
    <link id="restartAfterSet" xconnector="onEndSetThenStart">
      <linkParam name="setDelay" value="0s"/>
      <bind role="onEnd" component="a"/>
      <bind role="set" component="a" interface="x">
        <bindParam name="setDelay" value="1s"/>
      </bind>
      <bind role="start" component="a"/>
    </link>`)
	if len(w) != 1 {
		t.Errorf("expected one cycle warning, got: %v", w)
	}
}
