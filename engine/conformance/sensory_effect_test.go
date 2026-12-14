package conformance_test

import (
	"strings"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

const effectDoc = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>
<descriptorBase><descriptor id="d" explicitDur="2s"/></descriptorBase>
</head><body id="main"><port id="p" component="wind"/>
<effect id="wind" type="WindType" descriptor="d"><property name="intensityValue" value="5"/></effect>
</body></ncl>`

// A.4.8.1 p.190: one renderer instance per effect element, created when its preparation starts and ended when its explicit duration runs out.
func TestKernelOutputsASensoryEffect(t *testing.T) {
	s := openContractBundle(t, effectDoc)
	next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	got := sensoryEffects(out)
	if len(got) != 2 {
		t.Fatalf("effect instructions = %+v, want create then start", got)
	}
	if got[0].Action != boundary.ActionPrepare || got[1].Action != boundary.ActionStart {
		t.Fatalf("effect actions = %q, %q, want create then start", got[0].Action, got[1].Action)
	}
	for _, e := range got {
		if e.Path != "wind" || e.Type != "WindType" {
			t.Errorf("effect = %+v, want the wind effect element", e)
		}
		if e.Properties["intensityValue"] != "5" {
			t.Errorf("effect properties = %+v, want intensityValue 5", e.Properties)
		}
	}
	if actions := presentationActions(out, "main/wind"); len(actions) != 0 {
		t.Errorf("player actions for the effect = %+v, want none", actions)
	}

	_, end := kernel.AdvanceTo(next, contractEpoch.Add(2*time.Second))
	if got := sensoryEffects(end); len(got) != 1 || got[0].Action != boundary.ActionStop {
		t.Fatalf("effect end = %+v, want one stop", got)
	}
	if got := wirePaths(out, "wind"); len(got) != 0 {
		t.Errorf("effect reached the Player wire as %+v, want nothing", got)
	}
}

// A.4.8.1 p.190: a stop action on the effect ends its renderer instance.
func TestKernelStopsASensoryEffect(t *testing.T) {
	s := openContractBundle(t, effectDoc)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	_, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "wind", Action: boundary.Stop}})
	if got := sensoryEffects(out); len(got) != 1 || got[0].Action != boundary.ActionStop {
		t.Fatalf("effect stop = %+v, want one stop", got)
	}
}

// A.4.8.1 p.190: a preparation abandoned before the effect presents still destroys its renderer instance.
func TestKernelAbortsAPreparedSensoryEffect(t *testing.T) {
	text := `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="prep"><simpleCondition role="onBegin"/><simpleAction role="startPreparation"/></causalConnector>
<causalConnector id="abort"><simpleCondition role="onBegin"/><simpleAction role="abortPreparation"/></causalConnector>
</connectorBase></head><body id="main"><port id="p" component="go"/>
<media id="go" src="go.png"/><media id="cancel" src="cancel.png"/>
<effect id="wind" type="WindType"/>
<link xconnector="prep"><bind role="onBegin" component="go"/><bind role="startPreparation" component="wind"/></link>
<link xconnector="abort"><bind role="onBegin" component="cancel"/><bind role="abortPreparation" component="wind"/></link>
</body></ncl>`
	s := openContractBundle(t, text)
	s, run := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	if got := sensoryEffects(run); len(got) != 1 || got[0].Action != boundary.ActionPrepare {
		t.Fatalf("prepared effect = %+v, want one prepare", got)
	}
	_, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "cancel", Action: boundary.Start}})
	if got := sensoryEffects(out); len(got) != 1 || got[0].Action != boundary.ActionAbort {
		t.Fatalf("abandoned effect = %+v, want one abort", got)
	}
}

// wirePaths lists the Player topics and node entries that mention path.
func wirePaths(out boundary.Output, path string) []string {
	var paths []string
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			switch m := m.(type) {
			case boundary.Nodes:
				for _, n := range m {
					if n.Path == path {
						paths = append(paths, "nodes:"+n.Path)
					}
				}
			case boundary.Retained:
				if strings.Contains(m.At.Path, path) {
					paths = append(paths, "retained:"+m.At.Path)
				}
			case boundary.PlayerAction:
				if strings.Contains(m.At.Path, path) {
					paths = append(paths, "action:"+m.At.Path)
				}
			}
		}
	}
	return paths
}

const persistentMediaDoc = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>
<descriptorBase><descriptor id="pmp" player="1"/></descriptorBase>
</head><body id="main"><port id="p" component="m"/>
<media id="m" src="m.mp4" descriptor="pmp"/>
</body></ncl>`

// NBR §7.6, A.3.4 p.110: a media whose descriptor names the Persistent Media Player is driven through its own adapter, not the Player.
func TestKernelOutputsPersistentMedia(t *testing.T) {
	s := openContractBundle(t, persistentMediaDoc)
	_, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	got := persistentMedia(out)
	if len(got) == 0 {
		t.Fatal("no instruction reached the Persistent Media Player")
	}
	if got[0].Path != "m" || got[0].Action != boundary.ActionPrepare {
		t.Fatalf("first instruction = %+v, want PREPARE for m", got[0])
	}
	if last := got[len(got)-1]; last.Action != boundary.ActionStart || last.Src != "m.mp4" {
		t.Fatalf("last instruction = %+v, want START for m.mp4", last)
	}
	if actions := presentationActions(out, "main/m"); len(actions) != 0 {
		t.Errorf("player actions for persistent media = %+v, want none", actions)
	}
}

// A.3.19 p.150: a property attributed on a presented effect reaches its renderer instance.
func TestKernelSetsAPresentedEffectProperty(t *testing.T) {
	s := openContractBundle(t, effectDoc)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{
		Path: "wind", Interface: "intensityValue", Action: boundary.Set, Value: "9"}})
	if got := next.Property("wind", "intensityValue"); got != "9" {
		t.Fatalf("effect intensityValue = %q, want 9", got)
	}
	got := sensoryEffects(out)
	if len(got) != 1 || got[0].Action != boundary.ActionSet || got[0].Properties["intensityValue"] != "9" {
		t.Fatalf("effect set = %+v, want the new intensityValue", got)
	}
}

func sensoryEffects(out boundary.Output) []boundary.SensoryEffect {
	var effects []boundary.SensoryEffect
	for _, b := range out.Batches {
		effects = append(effects, b.Effects...)
	}
	return effects
}

func persistentMedia(out boundary.Output) []boundary.PersistentMedia {
	var media []boundary.PersistentMedia
	for _, b := range out.Batches {
		media = append(media, b.PersistentMedia...)
	}
	return media
}

// A.3.19 p.150: a set on an effect's property reaches it in the renderer's instruction.
func TestKernelALinkSetsAnEffectProperty(t *testing.T) {
	text := `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="set"><simpleCondition role="onBegin"/><simpleAction role="set" value="9"/></causalConnector>
</connectorBase></head><body id="main"><port id="p" component="trig"/>
<media id="trig" src="trig.png"/>
<effect id="wind" type="WindType"><property name="intensityValue" value="5"/></effect>
<link xconnector="set"><bind role="onBegin" component="trig"/><bind role="set" component="wind" interface="intensityValue"/></link>
</body></ncl>`
	s := openContractBundle(t, text)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	next, _ := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "wind", Action: boundary.Start}})
	if got := next.Property("wind", "intensityValue"); got != "9" {
		t.Errorf("effect intensityValue = %q, want 9", got)
	}
}
