package conformance_test

import (
	"encoding/json"
	"testing"

	"ncl4/engine/conformance"
	"ncl4/engine/kernel/boundary"
)

func remoteSession(t *testing.T, ncl string) conformance.Session {
	t.Helper()
	s, err := scriptedEngine().Open(conformance.Case{Files: map[string]string{"main.ncl": ncl}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

// A.3.10 p.136, A.3.20.4 p.160: a descriptorSwitch is resolved at each start, and a descriptor whose region is on a device class places the media there.
func TestADescriptorSwitchChoosesARemoteRegionThenTheBaseDevice(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <regionBase device="class_id"><region id="rRemote" left="0" top="0" width="100%" height="100%"/></regionBase>
    <regionBase><region id="rLocal" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase>
      <descriptorSwitch id="dsw">
        <bindRule rule="isEn" constituent="dRemote"/>
        <defaultDescriptor descriptor="dLocal"/>
        <descriptor id="dRemote" region="rRemote"/>
        <descriptor id="dLocal" region="rLocal"/>
      </descriptorSwitch>
    </descriptorBase>
  </head>
  <body id="b">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="en"/></media>
    <media id="m" src="m.png" descriptor="dsw"/>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Set: "settings", Interface: "lang", Value: "en"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	if got := s.State("mRD00", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("copy mRD00 = %s, want occurring", got)
	}
	if _, err := s.Step(0, conformance.Input{Stop: "m"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Set: "settings", Interface: "lang", Value: "pt"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	if got := s.State("m", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("authored m = %s, want occurring", got)
	}
	if got := s.State("mRD00", conformance.Event{Type: "presentation"}); got != "sleeping" {
		t.Fatalf("copy mRD00 = %s, want sleeping", got)
	}
}

func nodePaths(s conformance.Session) map[string]bool {
	paths := map[string]bool{}
	for _, n := range s.Nodes().([]boundary.NodeEntry) {
		paths[n.Path] = true
	}
	return paths
}

// A.3.20.4 p.160, Table A.34 p.159: a placed media is copied per connected device, and a device that leaves aborts its copy.
func TestRemoteDevicesAddsAndDropsCopiesWithTheDeviceList(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body id="b">
    <media id="m" src="m.png" descriptor="d"/>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)", "class_id(2)"}}}); err != nil {
		t.Fatal(err)
	}
	if got := s.State("mRD01", conformance.Event{Type: "presentation"}); got != "sleeping" {
		t.Fatalf("joined device's copy = %s, want sleeping", got)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)"}}}); err != nil {
		t.Fatal(err)
	}
	if nodePaths(s)["mRD01"] {
		t.Fatal("a device that left kept its copy")
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id"}}); err != nil {
		t.Fatal(err)
	}
	if nodePaths(s)["mRD00"] {
		t.Fatal("the last device left and its copy stayed")
	}
}

// A.3.20.4 p.161: with fewer devices than class_id(i) names, the node stays sleeping and Link actions on it are ignored.
func TestAClassIndexWithNoSuchDeviceIgnoresTheStart(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body id="b">
    <media id="m" src="m.png" descriptor="d"><property name="device" value="class_id(2)"/></media>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	if got := s.State("m", conformance.Event{Type: "presentation"}); got != "sleeping" {
		t.Fatalf("m = %s, want sleeping: class_id(2) has no device", got)
	}
	for path := range nodePaths(s) {
		if path != "" && path != "b" && path != "m" {
			t.Fatalf("start with no device i made %q", path)
		}
	}
}

// A.3.10 p.136: a descriptorSwitch stays resolved while its media is occurring or paused, so the earlier class's copies keep presenting.
func TestAnEarlierClassKeepsPresentingWhileAnotherClassStarts(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isA" var="which" comparator="eq" value="a"/></ruleBase>
    <regionBase device="class_a"><region id="rA" left="0" top="0" width="100%" height="100%"/></regionBase>
    <regionBase device="class_b"><region id="rB" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase>
      <descriptorSwitch id="dsw">
        <bindRule rule="isA" constituent="dA"/>
        <defaultDescriptor descriptor="dB"/>
        <descriptor id="dA" region="rA"/>
        <descriptor id="dB" region="rB"/>
      </descriptorSwitch>
    </descriptorBase>
  </head>
  <body id="b">
    <media id="settings" type="application/x-ginga-settings"><property name="which" value="a"/></media>
    <media id="m" src="m.png" descriptor="dsw"/>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_a", Devices: []string{"a1"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_b", Devices: []string{"b1"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Set: "settings", Interface: "which", Value: "b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	if got := s.State("mRD00", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("earlier class's copy = %s, want occurring", got)
	}
	if got := s.State("mRD01", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("new class's copy = %s, want occurring", got)
	}
	if _, err := s.Step(0, conformance.Input{Stop: "m"}); err != nil {
		t.Fatal(err)
	}
	paths := nodePaths(s)
	if paths["mRD00"] {
		t.Fatal("the earlier class's copy was not dropped once sleeping")
	}
	if !paths["mRD01"] {
		t.Fatal("the current class's copy was dropped")
	}
}

// A.3.10 p.136: once its media sleeps the descriptorSwitch is no longer resolved, so a start on another class drops the earlier class's sleeping copy.
func TestAStartOnAnotherClassDropsTheEarlierSleepingCopy(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isA" var="which" comparator="eq" value="a"/></ruleBase>
    <regionBase device="class_a"><region id="rA" left="0" top="0" width="100%" height="100%"/></regionBase>
    <regionBase device="class_b"><region id="rB" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase>
      <descriptorSwitch id="dsw">
        <bindRule rule="isA" constituent="dA"/>
        <defaultDescriptor descriptor="dB"/>
        <descriptor id="dA" region="rA"/>
        <descriptor id="dB" region="rB"/>
      </descriptorSwitch>
    </descriptorBase>
  </head>
  <body id="b">
    <media id="settings" type="application/x-ginga-settings"><property name="which" value="a"/></media>
    <media id="m" src="m.png" descriptor="dsw"><property name="left" value="0"/></media>
  </body>
</ncl>`)
	steps := []conformance.Input{
		{Run: true},
		{Devices: &conformance.Devices{Class: "class_a", Devices: []string{"a1"}}},
		{Devices: &conformance.Devices{Class: "class_b", Devices: []string{"b1"}}},
		{Start: "m"},
		{Stop: "m"},
		{Set: "settings", Interface: "which", Value: "b"},
		{Start: "m"},
		{Set: "m", Interface: "left", Value: "10%"},
	}
	for _, in := range steps {
		if _, err := s.Step(0, in); err != nil {
			t.Fatal(err)
		}
	}
	if nodePaths(s)["mRD00"] {
		t.Fatal("the earlier class's sleeping copy mRD00 was not dropped")
	}
	if got := s.Property("mRD01", "left"); got != "10%" {
		t.Fatalf("current class's copy left = %q, want 10%%", got)
	}
}

// A.3.20.4 pp.160–161, A.3.22.2 p.175: the copies stand in for the authored node, so an edit's setPropertyValue on it reaches each copy.
func TestAnEditsSetReachesEachCopy(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body id="b">
    <media id="m" src="m.png" descriptor="d"><property name="left" value="0"/></media>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	edit := json.RawMessage(`{"command":"setPropertyValue","nodeId":"m","propertyId":"left","value":"10%"}`)
	if _, err := s.Step(0, conformance.Input{Edit: edit}); err != nil {
		t.Fatal(err)
	}
	if got := s.Property("mRD00", "left"); got != "10%" {
		t.Fatalf("copy left = %q, want 10%%", got)
	}
	if got := s.Property("m", "left"); got != "0" {
		t.Fatalf("authored left = %q, want 0", got)
	}
}

func remoteLinkNCL() string {
	return `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
    <connectorBase>
      <causalConnector id="reads">
        <compoundCondition operator="and">
          <simpleCondition role="onEnd"/>
          <assessmentStatement comparator="gte">
            <attributeAssessment role="readRight" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="5"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="$readRight"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="b">
    <media id="intro" src="intro.png"/>
    <media id="m" src="m.png" descriptor="d">
      <property name="left" value="0"/>
      <property name="right" value="7"/>
    </media>
    <link id="readsLink" xconnector="reads">
      <bind role="onEnd" component="intro"/>
      <bind role="readRight" component="m" interface="right"/>
      <bind role="set" component="m" interface="left"/>
    </link>
  </body>
</ncl>`
}

// A.3.20.4 p.160, A.3.20.5 p.162: the Links in which a copied node participates are copied once per copy.
func TestALinkThatReadsACopiedNodeFiresOncePerCopy(t *testing.T) {
	s := remoteSession(t, remoteLinkNCL())
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)", "class_id(2)", "class_id(3)"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "intro"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	for _, set := range []struct{ path, right string }{{"mRD01", "9"}, {"mRD02", "3"}} {
		if _, err := s.Step(0, conformance.Input{Set: set.path, Interface: "right", Value: set.right}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Step(0, conformance.Input{Stop: "intro"}); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"mRD00": "7", "mRD01": "9", "mRD02": "0"} {
		if got := s.Property(path, "left"); got != want {
			t.Fatalf("%s.left = %q, want %s: each copy's assessment and $ value read its own right", path, got, want)
		}
	}
	if got := s.Property("m", "left"); got != "0" {
		t.Fatalf("authored m.left = %q, want 0 (the authored Link is held)", got)
	}
}

// A.3.20.4 p.160: with no device of the class there is no copy, so the Link that reads the node has nothing to read, even before it starts.
func TestALinkThatReadsACopiedNodeDoesNotFireWithNoDevices(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
    <connectorBase>
      <causalConnector id="reads">
        <simpleCondition role="onEnd"/>
        <simpleAction role="set" value="$readRight"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="b">
    <media id="intro" src="intro.png"/>
    <media id="other" src="other.png"><property name="left" value="0"/></media>
    <media id="m" src="m.png" descriptor="d"><property name="right" value="7"/></media>
    <link id="readsLink" xconnector="reads">
      <bind role="onEnd" component="intro"/>
      <bind role="readRight" component="m" interface="right"/>
      <bind role="set" component="other" interface="left"/>
    </link>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "intro"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Stop: "intro"}); err != nil {
		t.Fatal(err)
	}
	if got := s.Property("other", "left"); got != "0" {
		t.Fatalf("other.left = %q, want 0: the Link reading m fired with no device", got)
	}
}

// A.3.20.4 pp.160–161: a startDocument presents the document afresh, so its copies are made again from the current device list.
func TestAStartDocumentMakesTheCopiesAgain(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body id="b">
    <port id="p" component="m"/>
    <media id="m" src="m.png" descriptor="d"/>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if got := s.State("mRD00", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("copy before the restart = %s, want occurring", got)
	}
	for _, edit := range []string{`{"command":"stopDocument"}`, `{"command":"startDocument"}`} {
		if _, err := s.Step(0, conformance.Input{Edit: json.RawMessage(edit)}); err != nil {
			t.Fatal(err)
		}
	}
	if got := s.State("mRD00", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("copy after the restart = %s, want occurring", got)
	}
	if got := s.State("m", conformance.Event{Type: "presentation"}); got != "sleeping" {
		t.Fatalf("authored m = %s, want sleeping", got)
	}
}

// A.3.20.4 p.161: generated ids stay unique, so a copy skips a suffix an authored id already has.
func TestACopySkipsAnIdTheDocumentAlreadyHas(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body id="b">
    <media id="mRD00" src="other.png"/>
    <media id="m" src="m.png" descriptor="d"/>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	if got := s.State("mRD01", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("copy mRD01 = %s, want occurring", got)
	}
	if got := s.State("mRD00", conformance.Event{Type: "presentation"}); got != "sleeping" {
		t.Fatalf("authored mRD00 = %s, want sleeping: the start reached it", got)
	}
}

// A.3.20.4 pp.160–161: a media on a regionBase of a device class presents as its RDnn copy, and a set on it reaches the copy.
func TestRemoteDevicesCopiesAPlacedMedia(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body id="b">
    <media id="m" src="m.png" descriptor="d"/>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "m"}); err != nil {
		t.Fatal(err)
	}
	if got := s.State("mRD00", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("copy mRD00 = %s, want occurring", got)
	}
	if got := s.State("m", conformance.Event{Type: "presentation"}); got != "sleeping" {
		t.Fatalf("authored m = %s, want sleeping", got)
	}
	if _, err := s.Step(0, conformance.Input{Set: "m", Interface: "left", Value: "10%"}); err != nil {
		t.Fatal(err)
	}
	if got := s.Property("mRD00", "left"); got != "10%" {
		t.Fatalf("copy left = %q, want 10%%", got)
	}
}

// A.3.20.4 p.160: a device class's list reaches every document's Remote devices module, the Nested one included.
func TestADeviceInputReachesANestedDocumentsKernelState(t *testing.T) {
	s, err := scriptedEngine().Open(conformance.Case{Files: map[string]string{
		"main.ncl": `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="b">
    <media id="document" src="child.ncl" type="application/x-ginga-NCL"/>
  </body>
</ncl>`,
		"child.ncl": `<ncl id="child" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body id="childBody">
    <port id="p" component="m"/>
    <media id="m" src="m.png" descriptor="d"/>
  </body>
</ncl>`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "class_id", Devices: []string{"class_id(1)"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(0, conformance.Input{Start: "document"}); err != nil {
		t.Fatal(err)
	}
	if got := s.State("document/childBody/mRD00", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("nested copy = %s, want occurring", got)
	}
}

func nodeDevices(s conformance.Session) map[string]string {
	devices := map[string]string{}
	for _, n := range s.Nodes().([]boundary.NodeEntry) {
		if n.DeviceID != "" {
			devices[n.Path] = n.DeviceID
		}
	}
	return devices
}

// A.3.20.4 p.160: a node goes to the class's devices that present its type, counted among them, and each copy names its device.
func TestADeviceThatDoesNotPresentTheTypeGetsNoCopy(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="b">
    <media id="m" src="m.png"><property name="device" value="class_id"/></media>
    <media id="n" src="n.png"><property name="device" value="class_id(2)"/></media>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	devices := &conformance.Devices{Class: "class_id", Devices: []string{"d1", "d2", "d3"},
		Types: map[string][]string{"d1": {"image/png"}, "d2": {"video/mp4"}, "d3": {"image/png"}}}
	if _, err := s.Step(0, conformance.Input{Devices: devices}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"m", "n"} {
		if _, err := s.Step(0, conformance.Input{Start: id}); err != nil {
			t.Fatal(err)
		}
	}
	got := nodeDevices(s)
	want := map[string]string{"mRD00": "d1", "mRD01": "d3", "nRD00": "d3"}
	if len(got) != len(want) {
		t.Fatalf("copies and devices = %v, want %v", got, want)
	}
	for path, device := range want {
		if got[path] != device {
			t.Fatalf("copies and devices = %v, want %v", got, want)
		}
	}
}

// A.3.5 Table A.19: the settings node holds devNumber and each device's screenSize by its place in the list, and a size the
// list no longer gives is left with no value.
func TestTheClassGroupFollowsTheDeviceList(t *testing.T) {
	s := remoteSession(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="b">
    <media id="settings" type="application/x-ginga-settings"/>
  </body>
</ncl>`)
	if _, err := s.Step(0, conformance.Input{Run: true}); err != nil {
		t.Fatal(err)
	}
	devices := &conformance.Devices{Class: "vr", Devices: []string{"d1", "d2"}, ScreenSizes: map[string]string{"d2": "1920,1080"}}
	if _, err := s.Step(0, conformance.Input{Devices: devices}); err != nil {
		t.Fatal(err)
	}
	if got := s.Property("settings", "vr.devNumber"); got != "2" {
		t.Fatalf("vr.devNumber = %q, want 2", got)
	}
	if got := s.Property("settings", "vr.screenSize(2)"); got != "1920,1080" {
		t.Fatalf("vr.screenSize(2) = %q, want 1920,1080", got)
	}
	if got := s.Property("settings", "vr.screenSize(1)"); got != "" {
		t.Fatalf("vr.screenSize(1) = %q, want no value", got)
	}
	if _, err := s.Step(0, conformance.Input{Devices: &conformance.Devices{Class: "vr", Devices: []string{"d2"}}}); err != nil {
		t.Fatal(err)
	}
	if got := s.Property("settings", "vr.devNumber"); got != "1" {
		t.Fatalf("vr.devNumber = %q, want 1", got)
	}
	if got := s.Property("settings", "vr.screenSize(2)"); got != "" {
		t.Fatalf("vr.screenSize(2) = %q, want no value once the list no longer gives it", got)
	}
}
