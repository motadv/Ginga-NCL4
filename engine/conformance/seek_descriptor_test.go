package conformance_test

import (
	"fmt"
	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"testing"
)

func seekSwitchDoc(dur string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase>
      <rule id="rShort" var="dur" comparator="eq" value="short"/>
    </ruleBase>
    <descriptorBase>
      <descriptorSwitch id="ds">
        <bindRule constituent="d10" rule="rShort"/>
        <defaultDescriptor descriptor="d30"/>
        <descriptor id="d10" explicitDur="10s"/>
        <descriptor id="d30" explicitDur="30s"/>
      </descriptorSwitch>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings">
      <property name="dur" value="%s"/>
    </media>
    <media id="m" src="clip.mp4" descriptor="ds"/>
    <media id="begun" src="card.png"/>
    <link xconnector="onBeginStart">
      <bind role="onBegin" component="m"/>
      <bind role="start" component="begun"/>
    </link>
  </body>
</ncl>`, dur)
}

// A.4.2.11 p.185, A.3.11: a sleeping seek consults the current Descriptor choice without freezing it.
func TestKernelSleepingSeekUsesTheNextDescriptorChoice(t *testing.T) {
	for _, tc := range []struct {
		value, position string
		end             float64
		begins          bool
	}{{"5", "5", 5, false}, {"8", "8", 2, false}, {"20", "0", 10, true}} {
		s := openContractBundle(t, seekSwitchDoc("long"))
		s = actAt(t, s, 0, boundary.Act{Action: boundary.Set, Path: "m", Interface: "currentTime", Value: tc.value})
		s = actAt(t, s, 0, boundary.Act{Action: boundary.Set, Path: "settings", Interface: "dur", Value: "short"})
		s = actAt(t, s, 0, boundary.Act{Action: boundary.Start, Path: "m"})
		if got := s.Property("m", "currentTime"); got != tc.position {
			t.Fatalf("seek %s: start position = %s, want %s", tc.value, got, tc.position)
		}
		want := "sleeping"
		if tc.begins {
			want = "occurring"
		}
		wantPresentation(t, s, "begun", want)
		s, _ = kernel.AdvanceTo(s, at(tc.end-0.005))
		wantPresentation(t, s, "m", "occurring")
		s, _ = kernel.AdvanceTo(s, at(tc.end+0.005))
		wantPresentation(t, s, "m", "sleeping")
	}
}

// A.4.2.11 p.185: both a never-started and a stopped media use the next choice's duration to reject a seek.
func TestKernelSleepingSeekRejectsPastTheNextChoice(t *testing.T) {
	for _, stopped := range []bool{false, true} {
		s := openContractBundle(t, seekSwitchDoc("short"))
		if stopped {
			s = actAt(t, s, 0, boundary.Act{Action: boundary.Set, Path: "settings", Interface: "dur", Value: "long"})
			s = actAt(t, s, 0, boundary.Act{Action: boundary.Start, Path: "m"})
			s = actAt(t, s, 0, boundary.Act{Action: boundary.Stop, Path: "m"})
			s = actAt(t, s, 0, boundary.Act{Action: boundary.Set, Path: "settings", Interface: "dur", Value: "short"})
		}
		s = actAt(t, s, 0, boundary.Act{Action: boundary.Set, Path: "m", Interface: "currentTime", Value: "20"})
		if got := s.Occurrences("m", kernel.Event{Interface: "currentTime", Type: "attribution"}); got != 0 {
			t.Fatalf("rejected seek counted %d attributions", got)
		}
	}
}
