package conformance_test

import (
	"reflect"
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

// The wire contract's {doc}/edit/result: an edit sent without an id is answered with a generated edit-N.
func TestKernelEditsWithoutIdsGetGeneratedEditIds(t *testing.T) {
	s := openContractBundle(t, editedContract)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	var got []string
	for _, value := range []string{"2", "3"} {
		var out boundary.Output
		s, out = editInput(t, s, contractEpoch, `{"command":"setPropertyValue","nodeId":"m","propertyId":"level","value":"`+value+`"}`)
		wantOutcome(t, out, boundary.OutcomeApplied)
		for _, b := range out.Batches {
			for _, m := range b.Messages {
				if r, ok := m.(boundary.EditResult); ok {
					got = append(got, r.ID)
				}
			}
		}
	}
	if want := []string{"edit-1", "edit-2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("generated ids = %v, want %v", got, want)
	}
}

// A.3.22.2 p.174: a document-scoped edit still changes the kept document after a stop, and its value must follow its rule.
func TestKernelStoppedDocumentChecksADocumentScopedValueAgainstItsRule(t *testing.T) {
	const contract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/>
<body id="main"><port id="p" component="m"/><media id="m" src="m.png"><property name="transparency" value="0%"/></media></body></ncl>`
	s := openContractBundle(t, contract)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	s, out := editInput(t, s, contractEpoch, `{"command":"stopDocument"}`)
	wantOutcome(t, out, boundary.OutcomeApplied)
	s, out = editInput(t, s, contractEpoch, `{"command":"setPropertyValue","nodeId":"m","propertyId":"transparency","value":"150%"}`)
	wantOutcome(t, out, boundary.OutcomeIgnored)
	if got := s.Kept().Property("m", "transparency"); got != "0%" {
		t.Fatalf("kept transparency = %q after an invalid value, want 0%%", got)
	}
	s, out = editInput(t, s, contractEpoch, `{"command":"setPropertyValue","nodeId":"m","propertyId":"transparency","value":"50%"}`)
	wantOutcome(t, out, boundary.OutcomeApplied)
	if got := s.Kept().Property("m", "transparency"); got != "50%" {
		t.Fatalf("kept transparency = %q, want 50%%", got)
	}
}

// D.5.6 pp.386–387: a presentation-scoped edit changes only the presented document, so with no presentation there is nothing to edit.
func TestKernelPresentationScopedEditWithoutAPresentationIsIgnored(t *testing.T) {
	for _, tc := range []struct {
		name  string
		run   bool
		stops bool
	}{
		{name: "before the document ever starts"},
		{name: "after the document stops", run: true, stops: true},
	} {
		for _, edit := range []struct {
			name string
			text string
		}{
			{name: "set property", text: `{"command":"setPropertyValue","scope":"presentation","nodeId":"m","propertyId":"level","value":"2"}`},
			{name: "add node", text: `{"command":"addNode","scope":"presentation","xmlNode":"<media id=\"extra\" src=\"extra.png\"/>"}`},
		} {
			t.Run(tc.name+"/"+edit.name, func(t *testing.T) {
				s := openContractBundle(t, editedContract)
				if tc.run {
					s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
				}
				if tc.stops {
					var out boundary.Output
					s, out = editInput(t, s, contractEpoch, `{"command":"stopDocument"}`)
					wantOutcome(t, out, boundary.OutcomeApplied)
				}
				var out boundary.Output
				s, out = editInput(t, s, contractEpoch, edit.text)
				wantOutcome(t, out, boundary.OutcomeIgnored)
				if got := s.Kept().Property("m", "level"); got != "1" {
					t.Fatalf("kept level = %q, want 1", got)
				}
				if s.Kept().HasNode("extra") {
					t.Fatal("the ignored edit changed the kept document")
				}
				if tc.stops && s.Presented().HasNode("m") {
					t.Fatal("the stopped document's presented document was kept")
				}
			})
		}
	}
}
