package output

import (
	"maps"
	"math/big"
	"reflect"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/propertyrule"
)

// defaultLengths are the media's default geometry as composition reads it.
var defaultLengths = func() map[string]length {
	lengths := map[string]length{}
	for _, a := range propertyrule.Axes {
		for _, name := range []string{a.Start, a.Size} {
			l, _ := propertyrule.DefaultValue(propertyrule.Media, name).Length()
			lengths[name] = exactLength(l)
		}
	}
	return lengths
}()

func defaultValue(name string) any {
	v, _ := propertyrule.DefaultValue(propertyrule.Media, name).Parsed()
	return v
}

func PresentationProperties(v view.Presentation, path string) boundary.Properties {
	n := v.Node(path)
	if n != nil && n.Group != nil {
		n = n.Group.Object()
	}
	if n == nil || n.Media == nil {
		return boundary.Properties{}
	}
	written := v.InstanceValues(path)
	maps.DeleteFunc(written, func(_ string, value propertyrule.Value) bool { return value.Text() == "" })
	return resolveChanging(written, n.Media.RegionAncestors)
}

// resolveChanging resolves a running Gradual attribution at both its ends, so the wire carries the change the Player draws, not a step of it.
func resolveChanging(written map[string]propertyrule.Value, ancestors []*document.Region) boundary.Properties {
	changes := map[string]propertyrule.Change{}
	from, to := maps.Clone(written), maps.Clone(written)
	for name, value := range written {
		if c, ok := value.Change(); ok {
			changes[name] = c
			from[name], to[name] = c.From, c.To
		}
	}
	if len(changes) == 0 {
		return resolveProperties(written, ancestors)
	}
	start, end := resolveProperties(from, ancestors), resolveProperties(to, ancestors)
	for name, value := range end {
		c, ok := changeOf(changes, name)
		if !ok || reflect.DeepEqual(start[name], value) {
			continue
		}
		end[name] = changePayload(c, start[name], value)
	}
	return end
}

// changeOf is the change that moves an output value: its own property's, or, for geometry, the one moving its axis.
func changeOf(changes map[string]propertyrule.Change, name string) (propertyrule.Change, bool) {
	if c, ok := changes[name]; ok {
		return c, true
	}
	if a, ok := propertyrule.AxisOf(name); ok {
		for _, member := range []string{a.Start, a.End, a.Size} {
			if c, ok := changes[member]; ok {
				return c, true
			}
		}
	}
	return propertyrule.Change{}, false
}

func changePayload(c propertyrule.Change, from, to any) boundary.Change {
	if text, ok := to.(string); ok {
		if hex, isColour := propertyrule.Hex(text); isColour {
			from, _ = propertyrule.Hex(from.(string))
			to = hex
		}
	}
	return boundary.Change{From: from, To: to, StartedAt: c.StartedAt, Duration: boundary.Seconds(c.Duration.Seconds()), Steps: c.Steps()}
}

// resolveProperties takes a value that broke its rule as unwritten, so it never reaches the wire.
func resolveProperties(written map[string]propertyrule.Value, ancestors []*document.Region) boundary.Properties {
	props := boundary.Properties{}
	for _, name := range sentProperties {
		if _, isGeometry := propertyrule.AxisOf(name); isGeometry {
			continue
		}
		if parsed, ok := written[name].Parsed(); ok {
			props[name] = parsed
		} else {
			props[name] = defaultValue(name)
		}
	}
	props["style"] = ResolveSrc(props["style"].(string))
	var chain []map[string]length
	for _, r := range ancestors {
		chain = append(chain, regionGeometry(r))
	}
	chain = append(chain, writtenGeometry(written))
	for _, a := range propertyrule.Axes {
		start, size := composeAxis(chain, a)
		props[a.Start], props[a.Size] = start.presentationLength(), size.presentationLength()
	}
	return props
}

type length struct{ frac, px *big.Rat }

func rat(n int64) *big.Rat { return big.NewRat(n, 1) }

func whole() length { return length{rat(1), rat(0)} }

func zero() length { return length{rat(0), rat(0)} }

func (l length) presentationLength() boundary.Length {
	f, _ := l.frac.Float64()
	p, _ := l.px.Float64()
	return boundary.Length{Fraction: f, Px: p}
}

func (l length) plus(o length) length {
	return length{new(big.Rat).Add(l.frac, o.frac), new(big.Rat).Add(l.px, o.px)}
}

func (l length) minus(o length) length {
	return length{new(big.Rat).Sub(l.frac, o.frac), new(big.Rat).Sub(l.px, o.px)}
}

func (l length) of(parent length) length {
	return length{
		new(big.Rat).Mul(l.frac, parent.frac),
		new(big.Rat).Add(new(big.Rat).Mul(l.frac, parent.px), l.px),
	}
}

func exactLength(l propertyrule.Length) length {
	return length{l.Fraction, rat(l.Pixels)}
}

func writtenGeometry(written map[string]propertyrule.Value) map[string]length {
	geometry := map[string]length{}
	for _, name := range propertyrule.GeometryNames() {
		if l, ok := written[name].Length(); ok {
			geometry[name] = exactLength(l)
		}
	}
	return geometry
}

func regionGeometry(r *document.Region) map[string]length {
	geometry := map[string]length{}
	for name, text := range r.Geometry() {
		if l, err := propertyrule.ParseLength(propertyrule.Region, name, text); err == nil {
			geometry[name] = exactLength(l)
		}
	}
	return geometry
}

func defaultLength(name string) length {
	return defaultLengths[name]
}

func foldAxis(geometry map[string]length, a propertyrule.Axis) (start, size length) {
	s, hasStart := geometry[a.Start]
	end, hasEnd := geometry[a.End]
	z, hasSize := geometry[a.Size]
	if !hasStart && !hasEnd && !hasSize {
		return defaultLength(a.Start), defaultLength(a.Size)
	}
	if !hasStart {
		s = defaultLength(a.Start)
	}
	if !hasEnd {
		end = zero()
	}
	if !hasSize {
		z = whole().minus(s).minus(end)
	}
	if !hasStart && hasEnd {
		s = whole().minus(end).minus(z)
	}
	return s, z
}

func composeAxis(chain []map[string]length, a propertyrule.Axis) (start, size length) {
	start, size = zero(), whole()
	for _, geometry := range chain {
		s, z := foldAxis(geometry, a)
		start, size = start.plus(s.of(size)), z.of(size)
	}
	return start, size
}
