package conformance_test

import (
	"slices"
	"testing"
)

// ADR one-ordered-reaction: Output turns the transition log into the wire at the batch seal, so
// onBegin A → start B never sends START B before START A; the norm gives no order among the effects
// of one transition (A.4.1 p.177, A.4.4 pp.186–187).
func TestKernelTheWireSendsAStartBeforeTheStartItCauses(t *testing.T) {
	w := onTheWire(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="began"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
</connectorBase></head><body id="main"><media id="trigger" src="trigger.png"/><media id="caused" src="caused.png"/>
<link xconnector="began"><bind role="onBegin" component="trigger"/><bind role="start" component="caused"/></link>
</body></ncl>`)
	w.start("trigger", "")
	if got := w.startOrder(); !slices.Equal(got, []string{"trigger", "caused"}) {
		t.Fatalf("STARTs = %v, want the trigger's start before the caused start", got)
	}
}
