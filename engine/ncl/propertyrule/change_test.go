package propertyrule_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"ncl4/engine/ncl/propertyrule"
)

var epoch = time.Unix(1_700_000_000, 0)

func ruled(t *testing.T, name, text string) propertyrule.Value {
	t.Helper()
	v, err := propertyrule.Ruled(propertyrule.Media, name, text)
	if err != nil {
		t.Fatalf("%s=%q: %v", name, text, err)
	}
	return v
}

func changing(t *testing.T, name, from, to string, by float64) propertyrule.Value {
	t.Helper()
	v, err := propertyrule.Changing(name, ruled(t, name, from), ruled(t, name, to), epoch, 2*time.Second, by)
	if err != nil {
		t.Fatalf("%s from %q to %q: %v", name, from, to, err)
	}
	return v
}

func after(seconds float64) time.Time {
	return epoch.Add(time.Duration(seconds * float64(time.Second)))
}

// A.3.14 pp.141–142: the value changes over duration, linearly unless by gives the step.
func TestAChangeIsWorkedOutFromTheInstantItIsRead(t *testing.T) {
	for _, tc := range []struct {
		name, from, to string
		by             float64
		at             float64
		want           string
	}{
		{"left", "2%", "51%", 0, 0, "2%"},
		{"left", "2%", "51%", 0, 1, "26.5%"},
		{"left", "2%", "51%", 0, 2, "51%"},
		{"left", "2%", "51%", 0, 5, "51%"},
		{"left", "0px", "100px", 0, 0.5, "25px"},
		{"top", "100", "0", 0, 1, "50"},
		{"transparency", "0", "1", 0, 1, "0.5"},
		{"transparency", "0", "50%", 0, 1, "25%"},
		{"transparency", "0", "1", 0.25, 1.4, "0.5"},
		{"transparency", "0", "1", 0.25, 1.9, "0.75"},
		{"transparency", "0", "1", 0.3, 1.9, "0.9"},
		{"transparency", "0", "1", 2, 1.9, "0"},
		{"transparency", "0", "1", 2, 2, "1"},
		{"zIndex", "0", "10", 0, 1, "5"},
		{"fontSize", "10", "20px", 0, 1, "15px"},
		{"background", "black", "white", 0, 1, "#808080"},
		{"background", "#000000", "#ff0000", 100, 1.2, "#640000"},
	} {
		got := changing(t, tc.name, tc.from, tc.to, tc.by).At(after(tc.at)).Text()
		if got != tc.want {
			t.Errorf("%s from %q to %q by %v at %vs = %q, want %q", tc.name, tc.from, tc.to, tc.by, tc.at, got, tc.want)
		}
	}
}

// A.4.2.4–A.4.2.5 p.181: a pause freezes the change and a resume continues it from there.
func TestAPausedChangeContinuesFromWhereItStopped(t *testing.T) {
	v := changing(t, "transparency", "0", "1", 0).Paused(after(0.5))
	if got := v.At(after(10)).Text(); got != "0.25" {
		t.Fatalf("paused at 0.5s, read at 10s = %q, want 0.25", got)
	}
	v = v.Resumed(after(10))
	if c, _ := v.Change(); !c.Running() {
		t.Fatal("a resumed change is not running")
	}
	if got := v.At(after(11)).Text(); got != "0.75" {
		t.Fatalf("resumed at 10s, read at 11s = %q, want 0.75", got)
	}
	if got := v.At(after(11.5)).Text(); got != "1" {
		t.Fatalf("resumed at 10s, read at 11.5s = %q, want 1", got)
	}
}

func TestAChangeOnlyJoinsLengthsWrittenInOneUnit(t *testing.T) {
	_, err := propertyrule.Changing("left", ruled(t, "left", "10%"), ruled(t, "left", "100px"), epoch, time.Second, 0)
	if !errors.Is(err, propertyrule.ErrMixedUnits) {
		t.Fatalf("10%% to 100px: %v, want ErrMixedUnits", err)
	}
	_, err = propertyrule.Changing("background", ruled(t, "background", "transparent"), ruled(t, "background", "red"), epoch, time.Second, 0)
	if err == nil {
		t.Fatal("transparent to red changed gradually; transparent is no colour")
	}
}

// A.3.14 p.141: only numbers and colours change gradually.
func TestOnlyNumbersAndColoursChangeGradually(t *testing.T) {
	for name, want := range map[string]bool{
		"left": true, "bounds": true, "transparency": true, "zIndex": true, "fontSize": true, "fontColor": true,
		"visible": false, "src": false, "fontFamily": false, "explicitDur": false, "score": false,
	} {
		if got := propertyrule.Gradual(propertyrule.Media, name); got != want {
			t.Errorf("Gradual(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestStepsAreTheShareOfTheChangeEachCovers(t *testing.T) {
	c, _ := changing(t, "background", "#000000", "#ff8000", 64).Change()
	if got, want := c.Steps(), []float64{64.0 / 255, 64.0 / 128, 1}; !slices.Equal(got, want) {
		t.Fatalf("steps = %v, want %v", got, want)
	}
}

// A.3.14 p.141 gives by no unit, so the project reads it in its value's unit and refuses another (#307).
func TestStepReadsByInTheValuesUnit(t *testing.T) {
	cases := []struct {
		by, value string
		want      float64
		err       error
	}{
		{"", "1", 0, nil},
		{"indefinite", "1", 0, nil},
		{"0.25", "1", 0.25, nil},
		{"25", "100%", 25, nil},
		{"25%", "100%", 25, nil},
		{"10px", "300px", 10, nil},
		{"25%", "1", 0, propertyrule.ErrStepUnit},
		{"10px", "50%", 0, propertyrule.ErrStepUnit},
		{"10%", "#ff0000", 0, propertyrule.ErrStepUnit},
		{"lots", "1", 0, nil},
	}
	for _, c := range cases {
		got, err := propertyrule.Step(c.by, c.value)
		if got != c.want || !errors.Is(err, c.err) {
			t.Errorf("Step(%q, %q) = %v, %v; want %v, %v", c.by, c.value, got, err, c.want, c.err)
		}
	}
}
