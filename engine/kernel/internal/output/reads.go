package output

import (
	"math"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/propertyrule"
	"slices"
	"strconv"
)

// sentProperties are the properties a media's presentation carries (A.3.6).
var sentProperties = []string{"left", "right", "width", "top", "bottom", "height", "zIndex", "visible", "transparency", "soundLevel",
	"background", "fontFamily", "fontSize", "fontStyle", "fontVariant", "fontWeight", "fontColor", "style"}

var propertyAxes = [][3]string{{"left", "right", "width"}, {"top", "bottom", "height"}}

var listMembers = map[string][]string{
	"location": {"left", "top"},
	"size":     {"width", "height"},
	"bounds":   {"left", "top", "width", "height"},
}

var defaults = map[string]bool{
	"left": true, "top": true, "width": true, "height": true,
	"visible": true, "zIndex": true, "transparency": true, "soundLevel": true,
	"background": true, "fontFamily": true, "fontSize": true, "fontStyle": true, "fontVariant": true,
	"fontWeight": true, "fontColor": true, "style": true,
}

// wireBody is the document's wire body, its ncl id when the body has none (A.3.3).
func wireBody(v view.Presentation) string {
	body := ""
	if root := v.Root(); root != nil {
		body = root.ID
	}
	if body == "" {
		body = v.DocumentID()
	}
	return body
}

// nodeValues holds every value the node's topics carry: declared, sent with its default, or the highlight.
func nodeValues(v view.Presentation, n *document.Node) map[string]any {
	values := map[string]any{}
	resolved := n.Media != nil && !n.IsSettings()
	for name, text := range v.Values(n.Path) {
		if resolved && slices.Contains(sentProperties, name) {
			continue
		}
		if name != string(document.CurrentTimeAnchor) && (text != "" || n.IsSettings()) {
			values[name] = typedValue(name, text)
		}
	}
	if !resolved {
		return values
	}
	for name, held := range v.InstanceValues(n.Path) {
		if c, ok := held.Change(); ok && c.Running() && !slices.Contains(sentProperties, name) {
			values[name] = changePayload(c, typedValue(name, c.From.Text()), typedValue(name, c.To.Text()))
		}
	}
	for name, value := range PresentationProperties(v, n.Path) {
		values[name] = value
	}
	values["freeze"] = freezes(v, n.Path)
	if focusIndex(v, n) != "" {
		for name, value := range highlight(v, n) {
			values[name] = value
		}
	}
	return values
}

// effectProperties is what an effect's renderer runs with.
func effectProperties(v view.Presentation, object string) boundary.Properties {
	n := v.Node(object)
	if n == nil || n.Media == nil {
		return boundary.Properties{}
	}
	properties := boundary.Properties{}
	for name, text := range v.Values(object) {
		if text != "" {
			properties[name] = text
		}
	}
	return properties
}

// setProperties is the values a property attribution changes on object.
func setProperties(v view.Presentation, object, property string) map[string]any {
	n := v.Node(object)
	if n == nil || n.Media == nil || (!isPresentationOrList(property) && n.Type != document.NodeEffect) || !v.ValuesBegun(object) {
		return nil
	}
	changed := boundary.Properties{}
	if n.Type == document.NodeEffect {
		for _, name := range changedBy(property, nil) {
			if value := v.Property(object, name); value != "" {
				changed[name] = value
			}
		}
		return changed
	}
	resolved := PresentationProperties(v, object)
	for _, name := range changedBy(property, writtenProperties(v, n)) {
		if value, ok := resolved[name]; ok {
			changed[name] = value
		}
	}
	return changed
}

// writtenProperties are the properties whose value the runtime model holds, including a media's defaults.
func writtenProperties(v view.Presentation, n *document.Node) map[string]bool {
	values := v.Values(n.Path)
	written := map[string]bool{}
	hasDefaults := n.Media != nil && !n.IsSettings()
	for _, name := range sentProperties {
		if values[name] != "" {
			written[name] = true
			continue
		}
		if !hasDefaults {
			continue
		}
		if axis, ok := axisOf(name); ok && (values[axis[0]] != "" || values[axis[1]] != "" || values[axis[2]] != "") {
			continue
		}
		if defaults[name] {
			written[name] = true
		}
	}
	return written
}

func isPresentationOrList(name string) bool {
	if listMembers[name] != nil {
		return true
	}
	for _, sent := range sentProperties {
		if sent == name {
			return true
		}
	}
	return false
}

func changedBy(name string, written map[string]bool) []string {
	if members := listMembers[name]; members != nil {
		var changed []string
		for _, member := range members {
			for _, n := range changedBy(member, written) {
				if !contains(changed, n) {
					changed = append(changed, n)
				}
			}
		}
		return changed
	}
	axis, ok := axisOf(name)
	if !ok {
		return []string{name}
	}
	var changed []string
	for _, n := range []string{axis[0], axis[2]} {
		if name == n || !written[n] {
			changed = append(changed, n)
		}
	}
	return changed
}

func axisOf(name string) ([3]string, bool) {
	for _, axis := range propertyAxes {
		for _, member := range axis {
			if member == name {
				return axis, true
			}
		}
	}
	return [3]string{}, false
}

func contains(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

func freezes(v view.Presentation, componentPath string) bool {
	n := v.Node(componentPath)
	return n != nil && n.Media != nil && n.Media.Descriptor != nil && n.Media.Descriptor.Freeze == "true"
}

func focusIndex(v view.Presentation, n *document.Node) string {
	if n.Media.Referent != nil && n.Group != nil {
		return ""
	}
	return v.Property(n.Path, "focusIndex")
}

// focusHighlight is what the Focus payload and the projection's highlight draw, read once so the two cannot disagree (A.3.13 pp.140–141).
type focusHighlight struct {
	FocusBorderColor        string
	SelBorderColor          string
	FocusBorderWidth        int
	FocusBorderTransparency float64
	FocusSrc                string
	HasFocusSrc             bool
	FocusSelSrc             string
	HasFocusSelSrc          bool
}

func readFocusHighlight(v view.Presentation, n *document.Node) focusHighlight {
	width, _ := borderWidth(v, highlightValue(v, n, "focusBorderWidth", func(value string) bool {
		_, ok := borderWidth(v, value)
		return ok
	}))
	transparency, _ := borderTransparency(v, highlightValue(v, n, "focusBorderTransparency", func(value string) bool {
		_, ok := borderTransparency(v, value)
		return ok
	}))
	read := focusHighlight{
		FocusBorderColor:        highlightValue(v, n, "focusBorderColor", nonEmpty),
		SelBorderColor:          highlightValue(v, n, "selBorderColor", nonEmpty),
		FocusBorderWidth:        width,
		FocusBorderTransparency: transparency,
	}
	if src := v.Property(n.Path, "focusSrc"); src != "" {
		read.FocusSrc, read.HasFocusSrc = ResolveSrc(src), true
	}
	if src := v.Property(n.Path, "focusSelSrc"); src != "" {
		read.FocusSelSrc, read.HasFocusSelSrc = ResolveSrc(src), true
	}
	return read
}

func highlight(v view.Presentation, n *document.Node) map[string]any {
	read := readFocusHighlight(v, n)
	values := map[string]any{
		"focusBorderColor":        read.FocusBorderColor,
		"selBorderColor":          read.SelBorderColor,
		"focusBorderWidth":        read.FocusBorderWidth,
		"focusBorderTransparency": read.FocusBorderTransparency,
	}
	if read.HasFocusSrc {
		values["focusSrc"] = read.FocusSrc
	}
	if read.HasFocusSelSrc {
		values["focusSelSrc"] = read.FocusSelSrc
	}
	return values
}

func highlightValue(v view.Presentation, n *document.Node, attribute string, readable func(string) bool) string {
	setting := "default." + attribute
	for _, value := range []string{v.Property(n.Path, attribute), settingValue(v, setting)} {
		if readable(value) {
			return value
		}
	}
	return boundary.SettingDefaults[setting]
}

func settingValue(v view.Presentation, name string) string {
	if root := v.Root(); root != nil {
		if n := root.SettingsNode(); n != nil {
			if value := v.Property(n.Path, name); value != "" {
				return value
			}
		}
	}
	return boundary.SettingDefaults[name]
}

func nonEmpty(value string) bool { return value != "" }

func borderWidth(v view.Presentation, value string) (int, bool) {
	n, ok := typedValue("focusBorderWidth", value).(float64)
	if !ok || n != float64(int(n)) {
		return 0, false
	}
	return int(n), true
}

func borderTransparency(v view.Presentation, value string) (float64, bool) {
	n, ok := typedValue("focusBorderTransparency", value).(float64)
	return n, ok
}

// asksOutput says one of a quiet batch's transitions reaches the wire.
func asksOutput(v view.Presentation, transitions []boundary.Transition) bool {
	for _, t := range transitions {
		switch t.Ask {
		case "":
		case boundary.ActionSet:
			if len(setProperties(v, t.Object, string(t.Event.Anchor))) != 0 {
				return true
			}
		default:
			return true
		}
	}
	return false
}

func typedValue(name, text string) any {
	if _, isGeometry := propertyrule.AxisOf(name); !isGeometry {
		if v, err := propertyrule.Parse(propertyrule.Media, name, text); err == nil {
			if s, isText := v.(string); !isText || s != text {
				return v
			}
		}
	}
	if number, err := strconv.ParseFloat(text, 64); err == nil && !math.IsNaN(number) && !math.IsInf(number, 0) {
		return number
	}
	return text
}
