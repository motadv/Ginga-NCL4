package inbox_test

import (
	"testing"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/inbox"
)

func TestInputsAreTakenInTheOrderPut(t *testing.T) {
	in := inbox.New[boundary.InputBody]()
	keys := []string{"a", "b", "c"}
	for _, key := range keys {
		in.Put(boundary.KeyReport{Key: key})
	}
	for _, want := range keys {
		got, ok := in.Take(nil)
		if !ok || got.Value.(boundary.KeyReport).Key != want {
			t.Fatalf("took %+v, %v; want %s", got, ok, want)
		}
	}
}

func TestAnInputIsStampedWhenPutNotWhenTaken(t *testing.T) {
	in := inbox.New[boundary.InputBody]()
	before := time.Now()
	in.Put(boundary.Clear{})
	after := time.Now()
	time.Sleep(5 * time.Millisecond)
	got, _ := in.Take(nil)
	if got.At.Before(before) || got.At.After(after) {
		t.Errorf("stamped %v, want between %v and %v, when it was put", got.At, before, after)
	}
}

func TestTakeWaitsForAnInput(t *testing.T) {
	in := inbox.New[boundary.InputBody]()
	took := make(chan inbox.Entry[boundary.InputBody])
	go func() {
		got, _ := in.Take(nil)
		took <- got
	}()
	select {
	case got := <-took:
		t.Fatalf("took %+v from an empty inbox", got)
	case <-time.After(5 * time.Millisecond):
	}
	in.Put(boundary.Run{})
	if got := <-took; got.Value != (boundary.Run{}) {
		t.Errorf("took %+v, want the Run put after Take began waiting", got)
	}
}

func TestAClosedInboxGivesWhatItHoldsThenNothing(t *testing.T) {
	in := inbox.New[boundary.InputBody]()
	in.Put(boundary.Run{})
	in.Close()
	in.Put(boundary.Clear{})
	if got, ok := in.Take(nil); !ok || got.Value != (boundary.Run{}) {
		t.Fatalf("took %+v, %v; want the Run put before Close", got, ok)
	}
	if got, ok := in.Take(nil); ok {
		t.Errorf("took %+v after Close, want nothing", got)
	}
}
