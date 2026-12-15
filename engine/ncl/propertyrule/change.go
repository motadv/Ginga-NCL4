package propertyrule

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Change is a Gradual attribution's value: worked out from the instant it is read, never stored step by step (A.3.14 pp.141–142).
type Change struct {
	From, To  Value
	StartedAt time.Time
	Duration  time.Duration
	// By is the step in the target's unit, per channel for a colour; 0 changes linearly (by="indefinite").
	By       float64
	paused   bool
	progress float64
}

// ErrMixedUnits says a length's ends are written in different units, which only the region's size in pixels can join.
var ErrMixedUnits = errors.New("the ends of the change are written in different units")

// ErrStepUnit says a by is written in a unit its value is not, which no step size joins (#307).
var ErrStepUnit = errors.New("by is written in a unit the value is not")

// Step reads by in value's unit: a by with no unit, or the value's own, is a step; "indefinite" or none is a linear change (A.3.14 pp.141–142).
func Step(by, value string) (float64, error) {
	by = strings.TrimSpace(by)
	if by == "" || by == "indefinite" {
		return 0, nil
	}
	unit := unitOf(by)
	step, err := strconv.ParseFloat(strings.TrimSuffix(by, unit), 64)
	if err != nil || step <= 0 || math.IsInf(step, 0) {
		return 0, nil
	}
	if unit != "" && unit != unitOf(strings.TrimSpace(value)) {
		return 0, ErrStepUnit
	}
	return step, nil
}

func unitOf(text string) string {
	for _, unit := range []string{"%", "px"} {
		if strings.HasSuffix(text, unit) {
			return unit
		}
	}
	return ""
}

// Gradual says name's rule reads numbers, lengths or colours, the only values A.3.14 p.141 lets change over time.
func Gradual(element Element, name string) bool {
	if element != Media {
		return false
	}
	if Members(name) != nil {
		return true
	}
	if _, ok := AxisOf(name); ok {
		return true
	}
	return name == "zIndex" || name == "fontSize" || name == "background" || name == "fontColor" || slices.Contains(levelNames, name)
}

// Changing is a Gradual attribution from from to to, starting at startedAt; it fails where either end is no number or colour.
func Changing(name string, from, to Value, startedAt time.Time, duration time.Duration, by float64) (Value, error) {
	if !Gradual(Media, name) || Members(name) != nil {
		return Value{}, fmt.Errorf("%s is not one value that changes gradually", name)
	}
	from, to = from.fixed(), to.fixed()
	start, err := readScale(name, from.text, to.text)
	if err != nil {
		return Value{}, err
	}
	end, err := readScale(name, to.text, to.text)
	if err != nil {
		return Value{}, err
	}
	if start.unit != end.unit {
		return Value{}, ErrMixedUnits
	}
	from, err = Ruled(Media, name, start.write(start.numbers))
	if err != nil {
		return Value{}, err
	}
	c := &Change{From: from, To: to, StartedAt: startedAt, Duration: duration, By: math.Max(by, 0)}
	return Value{text: to.text, parsed: to.parsed, ruled: to.ruled, change: c}, nil
}

// Change is the Gradual attribution the value holds, if it is one.
func (v Value) Change() (Change, bool) {
	if v.change == nil {
		return Change{}, false
	}
	return *v.change, true
}

// Running says the change goes on with time, rather than waiting paused.
func (c Change) Running() bool { return !c.paused }

// At is the value a reader sees at instant t: a fixed value is the same at every instant.
func (v Value) At(t time.Time) Value {
	if v.change == nil {
		return v
	}
	c := v.change
	return c.valueAt(c.progressAt(t))
}

// Paused freezes the change where it is at t, so a resume continues from there (A.4.2.4 p.181).
func (v Value) Paused(t time.Time) Value {
	if v.change == nil || v.change.paused {
		return v
	}
	c := *v.change
	c.progress, c.paused = c.progressAt(t), true
	v.change = &c
	return v
}

// Resumed moves the start so the change goes on at t from where the pause froze it (A.4.2.5 p.181).
func (v Value) Resumed(t time.Time) Value {
	if v.change == nil || !v.change.paused {
		return v
	}
	c := *v.change
	c.StartedAt = t.Add(-time.Duration(c.progress * float64(c.Duration)))
	c.paused, c.progress = false, 0
	v.change = &c
	return v
}

// Steps travels as shares of the change, so the Player steps without knowing the property's unit.
func (c Change) Steps() []float64 {
	if c.By <= 0 {
		return nil
	}
	from, _ := readScale(c.To.name(), c.From.text, c.To.text)
	to, _ := readScale(c.To.name(), c.To.text, c.To.text)
	steps := make([]float64, len(to.numbers))
	for i := range steps {
		steps[i] = 1
		if delta := math.Abs(to.numbers[i] - from.numbers[i]); delta > c.By {
			steps[i] = c.By / delta
		}
	}
	return steps
}

func (v Value) fixed() Value {
	v.change = nil
	return v
}

func (c *Change) progressAt(t time.Time) float64 {
	if c.paused {
		return c.progress
	}
	if c.Duration <= 0 {
		return 1
	}
	return math.Min(math.Max(float64(t.Sub(c.StartedAt))/float64(c.Duration), 0), 1)
}

func (c *Change) valueAt(p float64) Value {
	if p >= 1 {
		return c.To
	}
	name := c.To.name()
	from, _ := readScale(name, c.From.text, c.To.text)
	to, _ := readScale(name, c.To.text, c.To.text)
	numbers := make([]float64, len(to.numbers))
	for i := range numbers {
		numbers[i] = stepped(from.numbers[i], to.numbers[i], c.By, p)
	}
	v, err := Ruled(Media, name, to.write(numbers))
	if err != nil {
		return c.From
	}
	return v
}

// stepped moves by whole steps of by, so a by larger than the whole change is one step at the end (A.3.14 p.142).
func stepped(from, to, by, p float64) float64 {
	delta := to - from
	if by <= 0 {
		return from + delta*p
	}
	steps := math.Floor(math.Abs(delta)*p/by + 1e-9)
	return from + math.Copysign(math.Min(steps*by, math.Abs(delta)), delta)
}

// name is kept on the value's reading, as a Change reads its ends by the rule of the property they belong to.
func (v Value) name() string { return v.property }

// scale is a value read as the numbers a Gradual attribution changes, in one unit, with the way back to text in it.
type scale struct {
	numbers []float64
	unit    string
	write   func([]float64) string
}

// readScale reads text in target's unit where the rule can convert it exactly, as a level's percentage and its real number.
func readScale(name, text, target string) (scale, error) {
	switch {
	case func() bool { _, ok := AxisOf(name); return ok }():
		return lengthScale(text, target)
	case name == "zIndex":
		z, err := parseZIndex(text)
		return scale{[]float64{float64(z)}, "", func(n []float64) string { return strconv.Itoa(int(math.Round(n[0]))) }}, err
	case name == "fontSize":
		size, err := parseFontSize(text)
		unit := ""
		if strings.HasSuffix(target, "px") {
			unit = "px"
		}
		return scale{[]float64{size}, "", func(n []float64) string { return decimal(n[0]) + unit }}, err
	case slices.Contains(levelNames, name):
		level, err := ParseLevel(text)
		if strings.HasSuffix(target, "%") {
			return scale{[]float64{level * 100}, "", func(n []float64) string { return decimal(n[0]) + "%" }}, err
		}
		return scale{[]float64{level}, "", func(n []float64) string { return decimal(n[0]) }}, err
	case name == "background" || name == "fontColor":
		rgb, err := channels(text)
		return scale{rgb, "", func(n []float64) string { return hexColor(n) }}, err
	}
	return scale{}, fmt.Errorf("%s does not change gradually", name)
}

func lengthScale(text, target string) (scale, error) {
	if number, ok := strings.CutSuffix(text, "%"); ok {
		pct, err := strconv.ParseFloat(number, 64)
		return scale{[]float64{pct}, "%", func(n []float64) string { return decimal(n[0]) + "%" }}, err
	}
	m := pixelsRegex.FindStringSubmatch(text)
	if m == nil {
		return scale{}, fmt.Errorf("%q is not a length", text)
	}
	px, err := strconv.ParseFloat(m[1], 64)
	suffix := ""
	if strings.HasSuffix(target, "px") {
		suffix = "px"
	}
	return scale{[]float64{px}, "px", func(n []float64) string { return strconv.Itoa(int(math.Round(n[0]))) + suffix }}, err
}

// decimal keeps six places, so the change's arithmetic never shows as a value no author wrote.
func decimal(n float64) string {
	return strconv.FormatFloat(math.Round(n*1e6)/1e6, 'f', -1, 64)
}

var colorChannels = map[string][3]float64{
	"aqua": {0, 255, 255}, "black": {0, 0, 0}, "blue": {0, 0, 255}, "fuchsia": {255, 0, 255},
	"gray": {128, 128, 128}, "green": {0, 128, 0}, "lime": {0, 255, 0}, "maroon": {128, 0, 0},
	"navy": {0, 0, 128}, "olive": {128, 128, 0}, "purple": {128, 0, 128}, "red": {255, 0, 0},
	"silver": {192, 192, 192}, "teal": {0, 128, 128}, "white": {255, 255, 255}, "yellow": {255, 255, 0},
}

// channels reads a colour's red, green and blue, so it changes per channel.
func channels(text string) ([]float64, error) {
	if err := CheckColor(text); err != nil {
		return nil, err
	}
	if rgb, ok := colorChannels[strings.ToLower(text)]; ok {
		return rgb[:], nil
	}
	rgb := make([]float64, 3)
	for i := range rgb {
		c, _ := strconv.ParseUint(text[1+2*i:3+2*i], 16, 8)
		rgb[i] = float64(c)
	}
	return rgb, nil
}

func hexColor(rgb []float64) string {
	return fmt.Sprintf("#%02x%02x%02x", int(math.Round(rgb[0])), int(math.Round(rgb[1])), int(math.Round(rgb[2])))
}

// Hex writes a colour value as "#rrggbb", the form a change's ends travel in.
func Hex(text string) (string, bool) {
	rgb, err := channels(text)
	if err != nil {
		return "", false
	}
	return hexColor(rgb), true
}

// InPixels writes a length in pixels of a region region pixels long, so lengths written in different units change in one.
func InPixels(v Value, region float64) Value {
	l, ok := v.fixed().Length()
	if !ok {
		return v
	}
	px, _ := l.Fraction.Float64()
	text := strconv.Itoa(int(math.Round(px*region+float64(l.Pixels)))) + "px"
	if inPixels, err := Ruled(Media, v.property, text); err == nil {
		return inPixels
	}
	return v
}

// RegionSize is the size, in pixels, a chain of regions, outermost first, leaves its media along axis a of a screen screen pixels long.
func RegionSize(chain []map[string]Length, a Axis, screen float64) float64 {
	size := screen
	for _, geometry := range chain {
		if z, ok := geometry[a.Size]; ok {
			size = z.pixelsOf(size)
			continue
		}
		size -= geometry[a.Start].pixelsOf(size) + geometry[a.End].pixelsOf(size)
	}
	return size
}

func (l Length) pixelsOf(parent float64) float64 {
	if l.Fraction == nil {
		return float64(l.Pixels)
	}
	f, _ := l.Fraction.Float64()
	return f*parent + float64(l.Pixels)
}
