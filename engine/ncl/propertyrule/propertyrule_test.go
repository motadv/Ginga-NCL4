package propertyrule_test

import (
	"fmt"
	"math/big"
	"slices"
	"testing"

	"ncl4/engine/ncl/propertyrule"
)

var geometryNames = []string{"left", "top", "right", "bottom", "width", "height"}

func TestRegionGeometry(t *testing.T) {
	for value, accepted := range map[string]bool{
		"0": true, "100": true, "100px": true, "50%": true, "10.5%": true, "150%": true,
		"": false, "-10": false, "-10px": false, "-10%": false, "1.5": false, "12.5px": false,
		"50px%": false, "50%px": false, "px": false, "%": false, "abc": false, "+10": false,
		"10 px": false, "3/4": false, "1/3%": false, "0x10": false,
	} {
		for _, name := range geometryNames {
			_, err := propertyrule.Parse(propertyrule.Region, name, value)
			if (err == nil) != accepted {
				t.Errorf("region %s=%q: error %v, want accepted %v", name, value, err, accepted)
			}
		}
	}
}

func TestMediaGeometry(t *testing.T) {
	for _, tc := range []struct {
		value             string
		position, sizeToo bool
	}{
		{"0", true, true},
		{"10", true, true},
		{"10px", true, true},
		{"-10", true, false},
		{"-10px", true, false},
		{"0%", true, true},
		{"12.5%", true, true},
		{"100%", true, true},
		{"100.5%", false, false},
		{"150%", false, false},
		{"-1%", false, false},
		{"12.5px", false, false},
		{"1.5", false, false},
		{"", false, false},
		{"abc", false, false},
		{"+10", false, false},
		{"+10px", false, false},
		{"10 px", false, false},
		{"3/4", false, false},
		{"1/3%", false, false},
		{"0x10", false, false},
	} {
		for _, name := range geometryNames {
			want := tc.position
			if name == "width" || name == "height" {
				want = tc.sizeToo
			}
			_, err := propertyrule.Parse(propertyrule.Media, name, tc.value)
			if (err == nil) != want {
				t.Errorf("media %s=%q: error %v, want accepted %v", name, tc.value, err, want)
			}
		}
	}
}

func TestGeometryParsedValue(t *testing.T) {
	for _, tc := range []struct {
		element propertyrule.Element
		value   string
		want    propertyrule.Length
	}{
		{propertyrule.Media, "25%", propertyrule.Length{Fraction: big.NewRat(1, 4), Pixels: 0}},
		{propertyrule.Media, "12.5%", propertyrule.Length{Fraction: big.NewRat(1, 8), Pixels: 0}},
		{propertyrule.Media, "-10px", propertyrule.Length{Fraction: big.NewRat(0, 1), Pixels: -10}},
		{propertyrule.Media, "30", propertyrule.Length{Fraction: big.NewRat(0, 1), Pixels: 30}},
		{propertyrule.Region, "150%", propertyrule.Length{Fraction: big.NewRat(3, 2), Pixels: 0}},
		{propertyrule.Region, "1920px", propertyrule.Length{Fraction: big.NewRat(0, 1), Pixels: 1920}},
	} {
		got, err := propertyrule.ParseLength(tc.element, "left", tc.value)
		if err != nil {
			t.Fatalf("%q: %v", tc.value, err)
		}
		if got.Fraction.Cmp(tc.want.Fraction) != 0 || got.Pixels != tc.want.Pixels {
			t.Errorf("%q parsed to %v, want %v", tc.value, got, tc.want)
		}
	}
	for _, tc := range []struct {
		element propertyrule.Element
		name    string
	}{{propertyrule.Media, "zIndex"}, {propertyrule.Effect, "left"}} {
		if l, err := propertyrule.ParseLength(tc.element, tc.name, "10%"); err == nil {
			t.Errorf("%s %s=10%%: parsed to %v as a geometry, want an error", tc.element, tc.name, l)
		}
	}
}

func TestRejectionSaysWhy(t *testing.T) {
	_, err := propertyrule.Parse(propertyrule.Media, "width", "-5")
	if err == nil || err.Error() == "" {
		t.Fatalf("width=-5: error %v, want a reason", err)
	}
}

func TestNoRuleAcceptsAnyValue(t *testing.T) {
	for _, tc := range []struct {
		element propertyrule.Element
		name    string
		value   string
	}{
		{propertyrule.Media, "myOwnProperty", "anything at all"},
		{propertyrule.Media, "system.language", ""},
		{propertyrule.Effect, "left", "abc"},
	} {
		v, err := propertyrule.Parse(tc.element, tc.name, tc.value)
		if err != nil || v != tc.value {
			t.Errorf("%s=%q: got %v, %v; want the value back", tc.name, tc.value, v, err)
		}
	}
}

func TestMediaDefault(t *testing.T) {
	for name, want := range map[string]string{
		"left": "0%", "top": "0%", "width": "100%", "height": "100%", "right": "", "bottom": "",
		"visible": "true", "zIndex": "0", "background": "transparent",
		"reusePlayer": "false", "playerLife": "close", "transparency": "0%", "soundLevel": "100%", "myOwnProperty": "",
		"fontFamily": "Noto Sans", "fontSize": "22", "fontStyle": "normal", "fontVariant": "normal",
		"fontWeight": "normal", "fontColor": "black", "style": "",
	} {
		if got := propertyrule.DefaultValue(propertyrule.Media, name).Text(); got != want {
			t.Errorf("DefaultValue(media, %s) = %q, want %q", name, got, want)
		}
	}
}

func TestAxisOf(t *testing.T) {
	for name, want := range map[string]propertyrule.Axis{
		"left": {Start: "left", End: "right", Size: "width"}, "right": {Start: "left", End: "right", Size: "width"},
		"height": {Start: "top", End: "bottom", Size: "height"},
	} {
		if got, ok := propertyrule.AxisOf(name); !ok || got != want {
			t.Errorf("AxisOf(%s) = %v, %v; want %v", name, got, ok, want)
		}
	}
	if _, ok := propertyrule.AxisOf("zIndex"); ok {
		t.Error("zIndex is on no axis")
	}
}

func TestMembers(t *testing.T) {
	for name, want := range map[string]string{
		"location": "[left top]", "size": "[width height]", "bounds": "[left top width height]", "left": "[]",
	} {
		if got := fmt.Sprint(propertyrule.Members(name)); got != want {
			t.Errorf("Members(%s) = %s, want %s", name, got, want)
		}
	}
}

func TestMediaList(t *testing.T) {
	type m = propertyrule.Member
	for _, tc := range []struct {
		name, value string
		want        []propertyrule.Member
	}{
		{"location", "10%,20%", []m{{"left", "10%"}, {"top", "20%"}}},
		{"location", "-5,0px", []m{{"left", "-5"}, {"top", "0px"}}},
		{"size", "30%, 40px", []m{{"width", "30%"}, {"height", "40px"}}},
		{"bounds", "0, 0, 50%, 50%", []m{{"left", "0"}, {"top", "0"}, {"width", "50%"}, {"height", "50%"}}},
	} {
		v, err := propertyrule.Parse(propertyrule.Media, tc.name, tc.value)
		if got, ok := v.([]propertyrule.Member); err != nil || !ok || !slices.Equal(got, tc.want) {
			t.Errorf("%s=%q parsed to %v, %v; want %v", tc.name, tc.value, v, err, tc.want)
		}
	}
	for _, tc := range []struct{ name, value string }{
		{"location", ""}, {"location", "10%"}, {"location", "1,2,3"}, {"location", "-5%,0"},
		{"location", "10%,"}, {"location", "abc,0"}, {"location", "1;2"},
		{"size", "-5,10"}, {"size", "150%,10%"}, {"size", "1.5,10"}, {"size", "50%,abc"},
		{"bounds", "10%,20%"}, {"bounds", "0,0,10,-1"}, {"bounds", "0,0,10,10,10"},
	} {
		if _, err := propertyrule.Parse(propertyrule.Media, tc.name, tc.value); err == nil {
			t.Errorf("%s=%q accepted, want rejected", tc.name, tc.value)
		}
	}
}

func TestZIndex(t *testing.T) {
	for _, element := range []propertyrule.Element{propertyrule.Media, propertyrule.Region} {
		for value, want := range map[string]int{"0": 0, "7": 7, "255": 255} {
			if v, err := propertyrule.Parse(element, "zIndex", value); err != nil || v != want {
				t.Errorf("%s zIndex=%q parsed to %#v, %v; want %d", element, value, v, err, want)
			}
		}
		for _, value := range []string{"", "-1", "256", "1.5", "abc", "+5", " 5", "5px", "99999999999999999999"} {
			if _, err := propertyrule.Parse(element, "zIndex", value); err == nil {
				t.Errorf("%s zIndex=%q accepted, want rejected", element, value)
			}
		}
	}
}

func TestVisible(t *testing.T) {
	for value, want := range map[string]bool{"true": true, "false": false} {
		if v, err := propertyrule.Parse(propertyrule.Media, "visible", value); err != nil || v != want {
			t.Errorf("visible=%q parsed to %#v, %v; want %v", value, v, err, want)
		}
	}
	for _, value := range []string{"", "1", "0", "TRUE", "False", "yes", " true"} {
		if _, err := propertyrule.Parse(propertyrule.Media, "visible", value); err == nil {
			t.Errorf("visible=%q accepted, want rejected", value)
		}
	}
}

func TestLevels(t *testing.T) {
	for _, name := range []string{"transparency", "soundLevel", "balanceLevel", "trebleLevel", "bassLevel", "focusBorderTransparency"} {
		for value, want := range map[string]float64{
			"0": 0, "1": 1, "0.25": 0.25, "1.0": 1, "0%": 0, "30%": 0.3, "12.5%": 0.125, "100%": 1,
		} {
			if v, err := propertyrule.Parse(propertyrule.Media, name, value); err != nil || v != want {
				t.Errorf("%s=%q parsed to %#v, %v; want %v", name, value, v, err, want)
			}
		}
		for _, value := range []string{"", "1.5", "-0.5", "-0", "50", "150%", "100.5%", "-1%", "abc", "30 %", "0.5%%", "+0.5", "1e-1"} {
			if _, err := propertyrule.Parse(propertyrule.Media, name, value); err == nil {
				t.Errorf("%s=%q accepted, want rejected", name, value)
			}
		}
	}
}

func TestPresentationRulesBelongToTheirElements(t *testing.T) {
	for _, tc := range []struct {
		element     propertyrule.Element
		name, value string
	}{
		{propertyrule.Region, "visible", "1"},
		{propertyrule.Region, "transparency", "150%"},
		{propertyrule.Effect, "zIndex", "999"},
	} {
		if v, err := propertyrule.Parse(tc.element, tc.name, tc.value); err != nil || v != tc.value {
			t.Errorf("%s %s=%q: got %v, %v; want the value back", tc.element, tc.name, tc.value, v, err)
		}
	}
}

func TestColor(t *testing.T) {
	for value, accepted := range map[string]bool{
		"red": true, "RED": true, "Aqua": true, "fuchsia": true, "yellow": true, "#00FF00": true, "#a0b1c2": true,
		"": false, "orange": false, "chartreuse": false, "#FF00": false, "FF0000": false, "#GG0000": false,
		"#FF00000": false, "transparent": false, " red": false,
	} {
		if err := propertyrule.CheckColor(value); (err == nil) != accepted {
			t.Errorf("color %q: error %v, want accepted %v", value, err, accepted)
		}
	}
}

func TestColorProperties(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		accepted    bool
	}{
		{"background", "transparent", true},
		{"background", "navy", true},
		{"background", "#000000", true},
		{"background", "", false},
		{"background", "none", false},
		{"background", "#000", false},
		{"fontColor", "white", true},
		{"fontColor", "#FFFFFF", true},
		{"fontColor", "transparent", false},
		{"fontColor", "", false},
		{"fontColor", "orange", false},
	} {
		if _, err := propertyrule.Parse(propertyrule.Media, tc.name, tc.value); (err == nil) != tc.accepted {
			t.Errorf("%s=%q: error %v, want accepted %v", tc.name, tc.value, err, tc.accepted)
		}
	}
}

func TestEnumeratedProperties(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		accepted    bool
	}{
		{"fit", "meetBest", true},
		{"fit", "fil", false},
		{"fit", "Fill", false},
		{"scroll", "automatic", true},
		{"scroll", "auto", false},
		{"fontStyle", "italic", true},
		{"fontStyle", "oblique", false},
		{"fontVariant", "small-caps", true},
		{"fontVariant", "small_caps", false},
		{"fontWeight", "bold", true},
		{"fontWeight", "bolder", false},
		{"reusePlayer", "false", true},
		{"reusePlayer", "TRUE", false},
		{"playerLife", "keep", true},
		{"playerLife", "kept", false},
		{"playerLife", " close", false},
		{"playerLife", "", false},
	} {
		got, err := propertyrule.Parse(propertyrule.Media, tc.name, tc.value)
		if (err == nil) != tc.accepted || (tc.accepted && got != tc.value) {
			t.Errorf("%s=%q parsed to %v, %v; want accepted %v and the value back", tc.name, tc.value, got, err, tc.accepted)
		}
	}
}

func TestFontSize(t *testing.T) {
	for value, want := range map[string]float64{"12": 12, "12px": 12, "0": 0, "10.5px": 10.5} {
		if got, err := propertyrule.Parse(propertyrule.Media, "fontSize", value); err != nil || got != want {
			t.Errorf("fontSize=%q parsed to %v, %v; want %v", value, got, err, want)
		}
	}
	for _, value := range []string{"", "large", "1.4em", "12pt", "50%", "-3px", " 12"} {
		if _, err := propertyrule.Parse(propertyrule.Media, "fontSize", value); err == nil {
			t.Errorf("fontSize=%q accepted, want rejected", value)
		}
	}
}

func TestFontFamily(t *testing.T) {
	for value, want := range map[string][]string{
		"Tiresias":                       {"Tiresias"},
		"Tiresias, sans-serif":           {"Tiresias", "sans-serif"},
		`"Noto Sans",'Open Sans' ,serif`: {"Noto Sans", "Open Sans", "serif"},
	} {
		if got, err := propertyrule.Parse(propertyrule.Media, "fontFamily", value); err != nil || !slices.Equal(got.([]string), want) {
			t.Errorf("fontFamily=%q parsed to %v, %v; want %q", value, got, err, want)
		}
	}
	for _, value := range []string{"", "Tiresias,", `""`, " , serif"} {
		if _, err := propertyrule.Parse(propertyrule.Media, "fontFamily", value); err == nil {
			t.Errorf("fontFamily=%q accepted, want rejected", value)
		}
	}
}

func TestStyleIsAnyLocator(t *testing.T) {
	for _, value := range []string{"", "css/style.css", "http://example.org/a.css"} {
		if got, err := propertyrule.Parse(propertyrule.Media, "style", value); err != nil || got != value {
			t.Errorf("style=%q parsed to %v, %v; want it back", value, got, err)
		}
	}
}

func TestLocation3D(t *testing.T) {
	for value, want := range map[string]*propertyrule.Location3D{
		"left:top:front":         {X: "left", Y: "top", Z: "front"},
		"centerleft:middle:back": {X: "centerleft", Y: "middle", Z: "back"},
		"center:bottom:midway":   {X: "center", Y: "bottom", Z: "midway"},
		"centerright:top:back":   {X: "centerright", Y: "top", Z: "back"},
		"right:middle:front":     {X: "right", Y: "middle", Z: "front"},
		"left:*:back":            {X: "left", Y: "*", Z: "back"},
		"*:*:*":                  {X: "*", Y: "*", Z: "*"},
		"left:**:back":           nil,
		"left::back":             nil,
		"":                       nil,
		"left:top":               nil,
		"left:top:front:back":    nil,
		"top:left:front":         nil,
		"left:top:middle":        nil,
		"Left:top:front":         nil,
		"left top front":         nil,
		"lefttopfront":           nil,
		"left, top, front":       nil,
		"left: top:front":        nil,
		"10%,20%":                nil,
	} {
		for _, element := range []propertyrule.Element{propertyrule.Effect, propertyrule.Region} {
			got, err := propertyrule.Parse(element, "location", value)
			if want == nil {
				if err == nil {
					t.Errorf("%s location=%q: accepted as %v, want an error", element, value, got)
				}
				continue
			}
			if err != nil || got != *want {
				t.Errorf("%s location=%q: got %v, %v; want %v", element, value, got, err, *want)
			}
		}
	}
	if _, err := propertyrule.Parse(propertyrule.Media, "location", "left:top:front"); err == nil {
		t.Errorf("media location=%q accepted, want its List property's error", "left:top:front")
	}
}

func TestARuledValueKeepsWhatItsRuleRead(t *testing.T) {
	width, err := propertyrule.Ruled(propertyrule.Region, "width", "25%")
	if err != nil {
		t.Fatal(err)
	}
	length, _ := width.Length()
	length.Fraction.SetInt64(7)
	again, ok := width.Length()
	if !ok || again.Fraction.Cmp(big.NewRat(1, 4)) != 0 || width.Text() != "25%" {
		t.Errorf("width 25%% reads %v (%v) as %q after its Length was changed, want 1/4", again.Fraction, ok, width.Text())
	}
}

func TestARuledValueHandsOutACopyOfItsList(t *testing.T) {
	family, err := propertyrule.Ruled(propertyrule.Media, "fontFamily", "Tiresias, sans-serif")
	if err != nil {
		t.Fatal(err)
	}
	read, _ := family.Parsed()
	read.([]string)[0] = "changed"
	again, ok := family.Parsed()
	if want := []string{"Tiresias", "sans-serif"}; !ok || !slices.Equal(again.([]string), want) {
		t.Errorf("fontFamily reads %v (%v) after its list was changed, want %v", again, ok, want)
	}
}

func TestAValueBreakingItsRuleIsNotRuled(t *testing.T) {
	if _, err := propertyrule.Ruled(propertyrule.Media, "visible", "maybe"); err == nil {
		t.Error(`visible="maybe" was ruled`)
	}
	held := propertyrule.Unruled("maybe")
	if _, ok := held.Parsed(); ok || held.Text() != "maybe" {
		t.Errorf("an unruled value reads %q with a reading %v", held.Text(), ok)
	}
}

func TestADefaultIsRuledByTheMediaRule(t *testing.T) {
	width := propertyrule.DefaultValue(propertyrule.Media, "width")
	if l, ok := width.Length(); !ok || l.Fraction.Cmp(big.NewRat(1, 1)) != 0 || width.Text() != "100%" {
		t.Errorf("the width default reads %q as %v (%v), want 100%% as 1", width.Text(), l.Fraction, ok)
	}
	if none := propertyrule.DefaultValue(propertyrule.Region, "width"); none.Text() != "" {
		t.Errorf("a region's width has default %q, want none", none.Text())
	}
}
