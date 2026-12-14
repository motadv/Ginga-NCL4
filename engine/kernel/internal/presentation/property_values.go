package presentation

import (
	"maps"
	"slices"
	"strings"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/propertyrule"
)

const explicitDurProperty = "explicitDur"

const focusIndexProperty = "focusIndex"

// writtenValue is a value as its element wrote it, derived from the document until an instance holds it.
type writtenValue struct {
	Text      string
	WrittenBy propertyrule.Element
}

func mediaValue(text string) writtenValue {
	return writtenValue{Text: text, WrittenBy: propertyrule.Media}
}

func mediaDefault(name string) writtenValue {
	return mediaValue(propertyrule.DefaultValue(propertyrule.Media, name).Text())
}

// held reads the value by its writer's rule once, as an instance holds it; text that breaks that rule, which no stage checked, stays unruled.
func (w writtenValue) held(name string) propertyrule.Value {
	if v, err := propertyrule.Ruled(w.WrittenBy, name, w.Text); err == nil {
		return v
	}
	return propertyrule.Unruled(w.Text)
}

func heldValues(written map[string]writtenValue) map[string]propertyrule.Value {
	values := make(map[string]propertyrule.Value, len(written))
	for name, w := range written {
		values[name] = w.held(name)
	}
	return values
}

func regionValues(r *document.Region) map[string]writtenValue {
	values := make(map[string]writtenValue)
	for name, v := range r.Geometry() {
		values[name] = writtenValue{Text: v, WrittenBy: propertyrule.Region}
	}
	return values
}

type descriptorForecast func(*document.Node) document.DescriptorChoice

func initialValues(n *document.Node, forecast descriptorForecast) map[string]writtenValue {
	if n == nil || n.Media == nil {
		return mediaWritten(startingDeclared(n))
	}
	return withDescriptorValues(n, startingDeclared(n), forecast)
}

func withDescriptorValues(n *document.Node, declared []document.Property, forecast descriptorForecast) map[string]writtenValue {
	values := descriptorValues(descriptorChoiceOf(n, forecast))
	if n.Media.Referent != nil {
		delete(values, focusIndexProperty)
	}
	maps.Copy(values, mediaWritten(slices.DeleteFunc(slices.Clone(declared), func(p document.Property) bool { return p.Value == "" })))
	return values
}

func startingDeclared(n *document.Node) []document.Property {
	return expandLists(n.DeclaredProperties())
}

func expandLists(props []document.Property) []document.Property {
	var expanded []document.Property
	for _, p := range props {
		if propertyrule.Members(p.Name) == nil {
			expanded = append(expanded, p)
			continue
		}
		members, _ := propertyrule.SplitList(p.Name, p.Value)
		for _, m := range members {
			if !slices.ContainsFunc(props, func(q document.Property) bool { return q.Name == m.Name && q.Value != "" }) {
				expanded = append(expanded, document.Property{Name: m.Name, Value: m.Value})
			}
		}
	}
	return expanded
}

func mediaWritten(props []document.Property) map[string]writtenValue {
	values := make(map[string]writtenValue)
	for _, p := range props {
		values[p.Name] = mediaValue(p.Value)
	}
	return values
}

func descriptorChoiceOf(n *document.Node, forecast descriptorForecast) document.DescriptorChoice {
	if forecast != nil {
		return forecast(n)
	}
	return n.Media.Choice()
}

func descriptorValues(c document.DescriptorChoice) map[string]writtenValue {
	values := make(map[string]writtenValue)
	if r := c.Region; r != nil {
		values = regionValues(r)
		values["zIndex"] = mediaDefault("zIndex")
		if r.ZIndex != nil {
			values["zIndex"] = writtenValue{Text: *r.ZIndex, WrittenBy: propertyrule.Region}
		}
	}
	if d := c.Descriptor; d != nil {
		for _, a := range descriptorAttributes(d) {
			if a.Value != "" {
				values[a.Name] = mediaValue(a.Value)
			}
		}
		var params []document.Property
		for _, p := range d.DescriptorParams {
			params = append(params, document.Property{Name: p.Name, Value: p.Value})
		}
		maps.Copy(values, mediaWritten(expandLists(params)))
	}
	return values
}

func descriptorAttributes(d *document.Descriptor) []document.Property {
	return []document.Property{
		{Name: explicitDurProperty, Value: d.ExplicitDur},
		{Name: "freeze", Value: d.Freeze},
		{Name: "moveLeft", Value: d.MoveLeft},
		{Name: "moveRight", Value: d.MoveRight},
		{Name: "moveUp", Value: d.MoveUp},
		{Name: "moveDown", Value: d.MoveDown},
		{Name: focusIndexProperty, Value: d.FocusIndex},
		{Name: "focusBorderColor", Value: d.FocusBorderColor},
		{Name: "focusBorderWidth", Value: d.FocusBorderWidth},
		{Name: "focusBorderTransparency", Value: d.FocusBorderTransparency},
		{Name: "focusSrc", Value: d.FocusSrc},
		{Name: "focusSelSrc", Value: d.FocusSelSrc},
		{Name: "selBorderColor", Value: d.SelBorderColor},
		{Name: "transIn", Value: d.TransIn},
		{Name: "transOut", Value: d.TransOut},
	}
}

type propertyValues struct {
	assigned     map[string]propertyrule.Value
	sleepingSets map[string]writtenValue
	everBegun    bool
}

type propertyStore struct {
	values *propertyValues
	node   *document.Node
	reuse  *document.ReuseGroup
	// The owner's callback, kept off the values so they copy.
	forecast descriptorForecast
}

func (c *Control) properties(rt *nodeHandle) propertyStore {
	return propertyStoreOf(rt.nodeRuntime, rt.node, c.readView().forecast)
}

func (c *Control) beginProperties(rt *nodeHandle, members []*document.Node) {
	c.properties(rt).Begin(members)
	c.runtimeGroupChanged(rt.node)
}

func (s propertyStore) Value(name string) string {
	if members := propertyrule.Members(name); members != nil {
		return joinList(members, s.Value)
	}
	text := s.current(name)
	if text != "" || !s.hasDefaults() {
		return text
	}
	if a, ok := propertyrule.AxisOf(name); ok && (s.current(a.Start) != "" || s.current(a.End) != "" || s.current(a.Size) != "") {
		return ""
	}
	return mediaDefault(name).Text
}

func (s propertyStore) current(name string) string {
	if !s.values.everBegun {
		return s.StartValues([]*document.Node{s.node})[name].Text
	}
	return s.values.assigned[name].Text()
}

func (s propertyStore) Snapshot() map[string]string {
	values := map[string]string{}
	for name := range s.StartValues([]*document.Node{s.node}) {
		values[name] = s.Value(name)
	}
	for name := range s.values.assigned {
		values[name] = s.Value(name)
	}
	return values
}

func (s propertyStore) hasDefaults() bool {
	return s.node != nil && s.node.Media != nil && !s.node.IsSettings()
}

func (s propertyStore) StartValues(members []*document.Node) map[string]writtenValue {
	values := s.initial(members)
	maps.Copy(values, s.values.sleepingSets)
	return values
}

func (s propertyStore) initial(members []*document.Node) map[string]writtenValue {
	if s.reuse != nil {
		return groupInitialValues(s.reuse, members, s.forecast)
	}
	return initialValues(s.node, s.forecast)
}

func (s propertyStore) Begin(members []*document.Node) {
	s.values.assigned = heldValues(s.StartValues(members))
	s.values.sleepingSets = nil
	s.values.everBegun = true
}

func (s propertyStore) set(name, value string, sleeping bool) {
	v := mediaValue(value)
	if s.values.assigned == nil {
		s.values.assigned = make(map[string]propertyrule.Value)
	}
	s.values.assigned[name] = v.held(name)
	if sleeping {
		if s.values.sleepingSets == nil {
			s.values.sleepingSets = make(map[string]writtenValue)
		}
		s.values.sleepingSets[name] = v
	}
}

func joinList(names []string, value func(string) string) string {
	values := make([]string, len(names))
	for i, member := range names {
		if values[i] = value(member); values[i] == "" {
			return ""
		}
	}
	return strings.Join(values, ",")
}

func (v propertyValues) copy() propertyValues {
	v.assigned = maps.Clone(v.assigned)
	v.sleepingSets = maps.Clone(v.sleepingSets)
	return v
}

func (c *Control) setProperty(rt *nodeHandle, name, value string) (assigned bool) {
	if !rt.FollowsItsRule(name, value) {
		return false
	}
	if propertyrule.Members(name) != nil {
		members, err := propertyrule.SplitList(name, value)
		for _, m := range members {
			c.setProperty(rt, m.Name, m.Value)
		}
		return err == nil
	}
	sleeping := rt.StateOf(wholePresentation) == document.StateSleeping && !rt.ValuesBegun()
	c.properties(rt).set(name, value, sleeping)
	c.runtimeGroupChanged(rt.node)
	c.publishScheduled(boundary.PropertyChanged{Path: rt.node.Path, Property: name, Value: value})
	return true
}

func (rt *nodeHandle) FollowsItsRule(name, value string) bool {
	if rt.node == nil || !rt.node.PresentsContent() {
		return true
	}
	element := propertyrule.Media
	if rt.node.Type == document.NodeEffect {
		element = propertyrule.Effect
	}
	_, err := propertyrule.Parse(element, name, value)
	return err == nil
}
