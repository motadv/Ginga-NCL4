package propertyrule

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Element int

const (
	Media Element = iota
	Effect
	Region
)

func (e Element) String() string {
	return [...]string{"media", "effect", "region"}[e]
}

type Axis struct{ Start, End, Size string }

var Axes = []Axis{{"left", "right", "width"}, {"top", "bottom", "height"}}

func AxisOf(name string) (a Axis, ok bool) {
	i := slices.IndexFunc(Axes, func(a Axis) bool { return name == a.Start || name == a.End || name == a.Size })
	if i < 0 {
		return Axis{}, false
	}
	return Axes[i], true
}

func GeometryNames() []string {
	var names []string
	for _, a := range Axes {
		names = append(names, a.Start, a.End, a.Size)
	}
	return names
}

type Length struct {
	Fraction *big.Rat
	Pixels   int64
}

func Parse(element Element, name, value string) (any, error) {
	if element == Media && Members(name) != nil {
		return SplitList(name, value)
	}
	if name == "location" && element != Media {
		return parseLocation3D(value)
	}
	if a, ok := AxisOf(name); ok && element != Effect {
		return parseGeometry(element, name == a.Size, value)
	}
	if name == "zIndex" && element != Effect {
		return parseZIndex(value)
	}
	if element != Media {
		return value, nil
	}
	switch {
	case name == "visible":
		return parseVisible(value)
	case slices.Contains(levelNames, name):
		return ParseLevel(value)
	case name == "background" && value == "transparent":
		return value, nil
	case name == "background" || name == "fontColor":
		return value, CheckColor(value)
	case enumerations[name] != nil:
		return value, checkEnumeration(enumerations[name], value)
	case name == "fontSize":
		return parseFontSize(value)
	case name == "fontFamily":
		return parseFontFamily(value)
	}
	return value, nil
}

func ParseLength(element Element, name, value string) (Length, error) {
	a, ok := AxisOf(name)
	if !ok || element == Effect {
		return Length{}, fmt.Errorf("%s has no geometry rule on this element", name)
	}
	return parseGeometry(element, name == a.Size, value)
}

var mediaDefaults = map[string]string{
	"left": "0%", "top": "0%", "width": "100%", "height": "100%",
	"visible": "true", "zIndex": "0", "background": "transparent",
	"reusePlayer": "false", "playerLife": "close",
	"transparency": "0%", "soundLevel": "100%",
	"fontFamily": "Noto Sans", "fontSize": "22", "fontStyle": "normal", "fontVariant": "normal",
	"fontWeight": "normal", "fontColor": "black", "style": "",
}

var listMembers = map[string][]string{
	"location": {"left", "top"},
	"size":     {"width", "height"},
	"bounds":   {"left", "top", "width", "height"},
}

func Members(name string) []string {
	return listMembers[name]
}

type Member struct{ Name, Value string }

func SplitList(name, value string) ([]Member, error) {
	names := Members(name)
	if names == nil {
		return nil, fmt.Errorf("%s is not a List property", name)
	}
	elements := strings.Split(value, ",")
	if len(elements) != len(names) {
		return nil, fmt.Errorf("%q is not a list of %d elements", value, len(names))
	}
	members := make([]Member, len(names))
	for i, member := range names {
		v := strings.TrimSpace(elements[i])
		if _, err := Parse(Media, member, v); err != nil {
			return nil, fmt.Errorf("%s of %q: %w", member, value, err)
		}
		members[i] = Member{member, v}
	}
	return members, nil
}

type Location3D struct{ X, Y, Z string }

var location3DTerms = [3][]string{
	{"left", "centerleft", "center", "centerright", "right"},
	{"top", "middle", "bottom"},
	{"front", "midway", "back"},
}

func parseLocation3D(value string) (Location3D, error) {
	terms := strings.Split(value, ":")
	if len(terms) != 3 {
		return Location3D{}, fmt.Errorf("%q is not an NCL 3D location x:y:z", value)
	}
	for i, term := range terms {
		if term != "*" && !slices.Contains(location3DTerms[i], term) {
			return Location3D{}, fmt.Errorf("%q of %q is neither \"*\" nor one of %q", term, value, location3DTerms[i])
		}
	}
	return Location3D{terms[0], terms[1], terms[2]}, nil
}

var (
	pixelsRegex     = regexp.MustCompile(`^(-?\d+)(px)?$`)
	percentageRegex = regexp.MustCompile(`^(\d+(\.\d+)?)%$`)
)

func parseGeometry(element Element, isSize bool, value string) (Length, error) {
	if m := percentageRegex.FindStringSubmatch(value); m != nil {
		pct, _ := new(big.Rat).SetString(m[1])
		if element == Media && pct.Cmp(big.NewRat(100, 1)) > 0 {
			return Length{}, fmt.Errorf("%q is a percentage over 100%%", value)
		}
		return Length{Fraction: pct.Quo(pct, big.NewRat(100, 1))}, nil
	}
	m := pixelsRegex.FindStringSubmatch(value)
	if m == nil {
		return Length{}, fmt.Errorf("%q is neither a non-negative percentage nor an integer pixel count", value)
	}
	if strings.HasPrefix(m[1], "-") && (element == Region || isSize) {
		return Length{}, fmt.Errorf("%q is a negative pixel count", value)
	}
	var px big.Int
	if _, ok := px.SetString(m[1], 10); !ok || !px.IsInt64() {
		return Length{}, fmt.Errorf("%q is a pixel count out of range", value)
	}
	return Length{Fraction: new(big.Rat), Pixels: px.Int64()}, nil
}

var levelNames = []string{
	"transparency", "soundLevel", "balanceLevel", "trebleLevel", "bassLevel",
	"focusBorderTransparency",
}

var (
	nonNegativeIntegerRegex = regexp.MustCompile(`^\d+$`)
	nonNegativeRealRegex    = regexp.MustCompile(`^\d+(\.\d+)?$`)
)

func parseZIndex(value string) (int, error) {
	if !nonNegativeIntegerRegex.MatchString(value) {
		return 0, fmt.Errorf("%q is not a non-negative integer", value)
	}
	z, err := strconv.Atoi(value)
	if err != nil || z > 255 {
		return 0, fmt.Errorf("%q is not in [0, 255]", value)
	}
	return z, nil
}

func parseVisible(value string) (bool, error) {
	switch value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return false, fmt.Errorf("%q is neither \"true\" nor \"false\"", value)
}

func ParseLevel(value string) (float64, error) {
	number, isPercentage := strings.CutSuffix(value, "%")
	if !nonNegativeRealRegex.MatchString(number) {
		return 0, fmt.Errorf("%q is neither a non-negative real number nor a percentage", value)
	}
	level, _ := new(big.Rat).SetString(number)
	if isPercentage {
		level.Quo(level, big.NewRat(100, 1))
	}
	if level.Cmp(big.NewRat(1, 1)) > 0 {
		return 0, fmt.Errorf("%q is over 1 or 100%%", value)
	}
	f, _ := level.Float64()
	return f, nil
}

var colorNames = []string{
	"aqua", "black", "blue", "fuchsia", "gray", "green", "lime", "maroon",
	"navy", "olive", "purple", "red", "silver", "teal", "white", "yellow",
}

var hexColorRegex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func CheckColor(value string) error {
	if slices.Contains(colorNames, strings.ToLower(value)) || hexColorRegex.MatchString(value) {
		return nil
	}
	return fmt.Errorf("%q is neither an NCL color name nor \"#rrggbb\"", value)
}

var enumerations = map[string][]string{
	"fit":         {"fill", "hidden", "meet", "meetBest", "slice"},
	"scroll":      {"none", "horizontal", "vertical", "both", "automatic"},
	"fontStyle":   {"normal", "italic"},
	"fontVariant": {"small-caps", "normal"},
	"fontWeight":  {"normal", "bold"},
	"reusePlayer": {"false", "true"},
	"playerLife":  {"keep", "close"},
}

func checkEnumeration(values []string, value string) error {
	if slices.Contains(values, value) {
		return nil
	}
	return fmt.Errorf("%q is not one of %q", value, values)
}

var fontSizeRegex = regexp.MustCompile(`^(\d+(\.\d+)?)(px)?$`)

func parseFontSize(value string) (float64, error) {
	m := fontSizeRegex.FindStringSubmatch(value)
	if m == nil {
		return 0, fmt.Errorf("%q is not a non-negative pixel size", value)
	}
	size, _ := strconv.ParseFloat(m[1], 64)
	return size, nil
}

// parseFontFamily reads the prioritized family list of A.3.7 p.123 as CSS writes it.
func parseFontFamily(value string) ([]string, error) {
	var families []string
	for _, written := range strings.Split(value, ",") {
		family := strings.TrimSpace(written)
		if len(family) >= 2 && (family[0] == '"' || family[0] == '\'') && family[len(family)-1] == family[0] {
			family = strings.TrimSpace(family[1 : len(family)-1])
		}
		if family == "" {
			return nil, fmt.Errorf("%q names an empty font family", value)
		}
		families = append(families, family)
	}
	return families, nil
}

// Value is a property value as written, with the reading its rule gave it, so no reader parses it again.
type Value struct {
	text     string
	parsed   any
	ruled    bool
	property string
	// change holds a Gradual attribution, whose text and reading are where it goes; At reads it at an instant.
	change *Change
}

// Ruled is the one place text gets its reading, so no reader of the value parses it again.
func Ruled(element Element, name, text string) (Value, error) {
	parsed, err := Parse(element, name, text)
	if err != nil {
		return Value{}, err
	}
	return Value{text: text, parsed: parsed, ruled: true, property: name}, nil
}

func (v Value) Text() string { return v.text }

// Length is the value's geometry reading, copied so the Value stays as its rule read it.
func (v Value) Length() (Length, bool) {
	l, ok := v.parsed.(Length)
	if !ok {
		return Length{}, false
	}
	return l.copy(), true
}

func (l Length) copy() Length {
	return Length{Fraction: new(big.Rat).Set(l.Fraction), Pixels: l.Pixels}
}

// Unruled holds text no rule read: a value on an element with no rule, or one no stage checked.
func Unruled(text string) Value {
	return Value{text: text}
}

// Parsed is the reading the value's rule gave, copied so the Value stays as its rule read it.
func (v Value) Parsed() (any, bool) {
	if !v.ruled {
		return nil, false
	}
	switch p := v.parsed.(type) {
	case Length:
		return p.copy(), true
	case []string:
		return slices.Clone(p), true
	case []Member:
		return slices.Clone(p), true
	}
	return v.parsed, true
}

var ruledMediaDefaults = func() map[string]Value {
	values := map[string]Value{}
	for name, text := range mediaDefaults {
		v, err := Ruled(Media, name, text)
		if err != nil {
			panic(fmt.Sprintf("the %s default %q breaks its rule: %v", name, text, err))
		}
		values[name] = v
	}
	return values
}()

// DefaultValue is ruled once per process, as the defaults are constants.
func DefaultValue(element Element, name string) Value {
	if element != Media {
		return Value{}
	}
	return ruledMediaDefaults[name]
}
