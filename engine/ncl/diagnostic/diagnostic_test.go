package diagnostic_test

import (
	"strings"
	"testing"

	"ncl4/engine/ncl/diagnostic"
)

func TestEveryCodeHasARow(t *testing.T) {
	names := map[string]bool{}
	for k, row := range diagnostic.Table {
		if row.Name == "" || row.Norm == "" || row.Means == "" {
			t.Errorf("Code %d has an incomplete row: %+v", k, row)
		}
		if names[row.Name] {
			t.Errorf("Code name %q is used twice", row.Name)
		}
		names[row.Name] = true
	}
}

func TestADiagnosticReadsAsOneLine(t *testing.T) {
	d := diagnostic.DuplicateID.New("media.id", `duplicate id "intro"`)
	d.Source = "main.ncl:17:5"
	want := `main.ncl:17:5: error: duplicate-id: media.id: duplicate id "intro" (A.3.12 p.138) [see docs/ncl-rules.md#code-duplicate-id]`
	if got := d.String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestADiagnosticLeavesOutWhatItLacks(t *testing.T) {
	d := diagnostic.LinkCycle.New("", "links l1 → l2 may cause each other forever")
	want := "warn: link-cycle: links l1 → l2 may cause each other forever (A.3.8 p.124) [see docs/ncl-rules.md#code-link-cycle]"
	if got := d.String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestADiagnosticRaisedByARuleLinksToItsEntry(t *testing.T) {
	d := diagnostic.DuplicateID.New("media.id", `duplicate id "intro"`)
	d.Rule = "duplicate-id"
	if want := "[see docs/ncl-rules.md#duplicate-id]"; !strings.HasSuffix(d.String(), want) {
		t.Errorf("got %s\nwant it to end %s", d, want)
	}
	d.Rule = "regionBase"
	if want := "[see docs/ncl-rules.md#regionbase]"; !strings.HasSuffix(d.String(), want) {
		t.Errorf("got %s\nwant it to end %s", d, want)
	}
}
