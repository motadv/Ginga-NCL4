package conformance_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

func TestProjection_CustomNumericTextAlwaysHasAJSONValue(t *testing.T) {
	for _, text := range []string{"NaN", "Inf", "-Inf", "12.5"} {
		t.Run(text, func(t *testing.T) {
			doc := fmt.Sprintf(`<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="main"><media id="m" src="m.png"><property name="custom" value="%s"/></media></body></ncl>`, text)
			e := openContractBundle(t, doc)
			at := boundary.Projected{Leaf: boundary.LeafValue, Path: "main/m", Interface: "custom"}
			value := publishedProjection(t, e)[at]
			payload, err := json.Marshal(value)
			if err != nil {
				t.Fatalf("custom %q cannot be published as JSON: %v", text, err)
			}
			var got any
			if err := json.Unmarshal(payload, &got); err != nil {
				t.Fatal(err)
			}
			var want any = text
			if text == "12.5" {
				want = 12.5
			}
			if got != want {
				t.Errorf("custom %q = %#v, want %#v", text, got, want)
			}
		})
	}
}

func TestProjection_DeclaredPropertiesRemainInterfacesWithoutValues(t *testing.T) {
	// A.3.6 p.118: a property's optional value does not define whether it is an interface.
	e := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="main"><media id="m" src="m.mp4"><property name="custom"/><property name="currentTime"/></media></body></ncl>`)
	at := boundary.Projected{Leaf: boundary.LeafInterfaces, Path: "main/m"}
	interfaces := publishedProjection(t, e)[at].([]boundary.InterfaceEntry)
	for _, name := range []string{"custom", "currentTime"} {
		if !slices.Contains(interfaces, boundary.InterfaceEntry{ID: name, Kind: boundary.InterfaceProperty}) {
			t.Errorf("declared property %q absent from interfaces: %v", name, interfaces)
		}
	}
}

func publishedProjection(t *testing.T, state kernel.State) map[boundary.Projected]any {
	t.Helper()
	_, out := kernel.Handle(state, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	values := map[boundary.Projected]any{}
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if r, ok := m.(boundary.Retained); ok {
				values[r.At] = r.Value
			}
		}
	}
	return values
}
