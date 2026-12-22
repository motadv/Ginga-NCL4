package shell_test

import (
	"testing"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell"
)

type recordingSensoryEffects struct{ seen chan boundary.SensoryEffect }

func (r recordingSensoryEffects) Carry(_ boundary.AppID, in []boundary.SensoryEffect) error {
	for _, effect := range in {
		select {
		case r.seen <- effect:
		default:
		}
	}
	return nil
}

type recordingPersistentMedia struct{ seen chan boundary.PersistentMedia }

func (r recordingPersistentMedia) Carry(in []boundary.PersistentMedia) error {
	for _, media := range in {
		select {
		case r.seen <- media:
		default:
		}
	}
	return nil
}

// A.4.8.1 p.190, NBR §7.6: the Shell composer carries what the Kernel sends to each Common Core adapter.
func TestTheShellCarriesTheCommonCoreInstructions(t *testing.T) {
	doc := `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>
<descriptorBase><descriptor id="pmp" player="1"/></descriptorBase>
</head><body id="main"><port id="p" component="wind"/><port id="q" component="movie"/>
<effect id="wind" type="WindType"/>
<media id="movie" src="m.mp4" descriptor="pmp"/>
</body></ncl>`
	effects := recordingSensoryEffects{seen: make(chan boundary.SensoryEffect, 4)}
	media := recordingPersistentMedia{seen: make(chan boundary.PersistentMedia, 4)}
	b := &broker{}
	sh := shell.New(b, false).WithSensoryEffect(effects).WithPersistentMedia(media)
	if _, err := sh.Load(shell.App{Files: map[string]string{"main.ncl": doc}, Service: "svc", ID: "app"}); err != nil {
		t.Fatal(err)
	}
	sh.Start()
	t.Cleanup(sh.Stop)

	waitEffect := func(want string) boundary.SensoryEffect {
		t.Helper()
		for {
			select {
			case effect := <-effects.seen:
				if effect.Action == want {
					return effect
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("no effect instruction %q", want)
			}
		}
	}
	waitMedia := func(want string) boundary.PersistentMedia {
		t.Helper()
		for {
			select {
			case media := <-media.seen:
				if media.Action == want {
					return media
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("no Persistent Media Player instruction %q", want)
			}
		}
	}

	if effect := waitEffect(boundary.ActionPrepare); effect.Path != "wind" || effect.Type != "WindType" {
		t.Errorf("first effect = %+v, want the wind element", effect)
	}
	if effect := waitEffect(boundary.ActionStart); effect.Path != "wind" {
		t.Errorf("effect start = %+v, want the wind element", effect)
	}
	if media := waitMedia(boundary.ActionPrepare); media.Path != "movie" || media.Src != "m.mp4" {
		t.Errorf("first persistent media = %+v, want movie", media)
	}
	if media := waitMedia(boundary.ActionStart); media.Path != "movie" {
		t.Errorf("persistent media start = %+v, want movie", media)
	}
}
