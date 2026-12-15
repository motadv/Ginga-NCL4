package bind

import (
	"strings"
	"unicode"

	"ncl4/engine/ncl/document"
	"ncl4/engine/ncl/parser/syntax"
)

func child(e *syntax.Element, name string) *syntax.Element {
	if e == nil {
		return nil
	}
	for _, c := range e.Children {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func children(e *syntax.Element, name string) []*syntax.Element {
	if e == nil {
		return nil
	}
	var named []*syntax.Element
	for _, c := range e.Children {
		if c.Name == name {
			named = append(named, c)
		}
	}
	return named
}

func place(e *syntax.Element) document.Place {
	p := document.Place{At: e.At.String(), Attrs: map[string]string{}}
	for _, a := range e.Attrs {
		p.Attrs[a.Name] = a.At.String()
	}
	return p
}

func media(e *syntax.Element, src string) *document.Media {
	m := &document.Media{ID: e.Value("id"), Src: src, Refer: e.Value("refer"),
		Instance: e.Value("instance"), Type: e.Value("type"), Properties: properties(e), Place: place(e)}
	for _, a := range children(e, "area") {
		m.Areas = append(m.Areas, area(a))
	}
	return m
}

func area(e *syntax.Element) document.Area {
	return document.Area{ID: e.Value("id"), Coords: e.Value("coords"), Begin: e.Value("begin"), End: e.Value("end"),
		BeginText: e.Value("beginText"), BeginPosition: e.Value("beginPosition"), EndText: e.Value("endText"),
		EndPosition: e.Value("endPosition"), First: e.Value("first"), Last: e.Value("last"),
		Label: e.Value("label"), Clip: e.Value("clip")}
}

func properties(e *syntax.Element) []document.Property {
	var ps []document.Property
	for _, p := range children(e, "property") {
		ps = append(ps, document.Property{Name: p.Value("name"), Value: p.Value("value"), Place: place(p)})
	}
	return ps
}

func connector(e *syntax.Element) *document.CausalConnector {
	c := &document.CausalConnector{ID: e.Value("id")}
	for _, k := range e.Children {
		switch k.Name {
		case "connectorParam":
			c.ConnectorParams = append(c.ConnectorParams, document.ConnectorParam{Name: k.Value("name"), Type: k.Value("type")})
		case "simpleCondition":
			c.SimpleCondition = simpleCondition(k)
		case "compoundCondition":
			c.CompoundCondition = compoundCondition(k)
		case "simpleAction":
			c.SimpleAction = simpleAction(k)
		case "compoundAction":
			c.CompoundAction = compoundAction(k)
		}
	}
	return c
}

func simpleCondition(e *syntax.Element) document.SimpleCondition {
	return document.SimpleCondition{Role: e.Value("role"), Delay: e.Value("delay"), EventType: e.Value("eventType"),
		Key: e.Value("key"), User: e.Value("user"), Transition: e.Value("transition"), Min: e.Value("min"),
		Max: e.Value("max"), Qualifier: e.Value("qualifier"), Place: place(e)}
}

func compoundCondition(e *syntax.Element) document.CompoundCondition {
	c := document.CompoundCondition{Operator: e.Value("operator"), Delay: e.Value("delay"),
		AssessmentStatements: assessments(e), CompoundStatements: compoundStatements(e)}
	for _, k := range children(e, "simpleCondition") {
		c.SimpleConditions = append(c.SimpleConditions, simpleCondition(k))
	}
	for _, k := range children(e, "compoundCondition") {
		c.CompoundConditions = append(c.CompoundConditions, compoundCondition(k))
	}
	return c
}

func simpleAction(e *syntax.Element) document.SimpleAction {
	return document.SimpleAction{Role: e.Value("role"), Delay: e.Value("delay"), EventType: e.Value("eventType"),
		ActionType: e.Value("actionType"), Value: e.Value("value"), Min: e.Value("min"), Max: e.Value("max"),
		Qualifier: e.Value("qualifier"), Repeat: e.Value("repeat"), RepeatDelay: e.Value("repeatDelay"),
		Duration: e.Value("duration"), By: e.Value("by"), Place: place(e)}
}

func compoundAction(e *syntax.Element) document.CompoundAction {
	a := document.CompoundAction{Operator: e.Value("operator"), Delay: e.Value("delay")}
	for _, k := range children(e, "simpleAction") {
		a.SimpleActions = append(a.SimpleActions, simpleAction(k))
	}
	for _, k := range children(e, "compoundAction") {
		a.CompoundActions = append(a.CompoundActions, compoundAction(k))
	}
	return a
}

func assessments(e *syntax.Element) []document.AssessmentStatement {
	var bound []document.AssessmentStatement
	for _, k := range children(e, "assessmentStatement") {
		s := document.AssessmentStatement{Comparator: k.Value("comparator")}
		for _, a := range children(k, "attributeAssessment") {
			s.AttributeAssessments = append(s.AttributeAssessments, document.AttributeAssessment{Role: a.Value("role"),
				EventType: a.Value("eventType"), Key: a.Value("key"), AttributeType: a.Value("attributeType"),
				Offset: a.Value("offset")})
		}
		for _, v := range children(k, "valueAssessment") {
			s.ValueAssessment = append(s.ValueAssessment, document.ValueAssessment{Value: v.Value("value")})
		}
		bound = append(bound, s)
	}
	return bound
}

func compoundStatements(e *syntax.Element) []document.CompoundStatement {
	var bound []document.CompoundStatement
	for _, k := range children(e, "compoundStatement") {
		bound = append(bound, document.CompoundStatement{Operator: k.Value("operator"), IsNegated: k.Value("isNegated"),
			AssessmentStatements: assessments(k), CompoundStatements: compoundStatements(k)})
	}
	return bound
}

func rule(e *syntax.Element) document.Rule {
	return document.Rule{ID: e.Value("id"), Var: e.Value("var"), Comparator: e.Value("comparator"), Value: e.Value("value")}
}

func compositeRule(e *syntax.Element) document.CompositeRule {
	cr := document.CompositeRule{ID: e.Value("id"), Operator: e.Value("operator")}
	for _, k := range children(e, "rule") {
		cr.Rules = append(cr.Rules, rule(k))
	}
	for _, k := range children(e, "compositeRule") {
		cr.CompositeRules = append(cr.CompositeRules, compositeRule(k))
	}
	return cr
}

func fontKey(f document.Font) [3]string {
	family := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, f.FontFamily)
	orNormal := func(v string) string {
		if v == "" {
			return "normal"
		}
		return v
	}
	return [3]string{family, orNormal(f.FontStyle), orNormal(f.FontWeight)}
}

func region(e *syntax.Element) *document.Region {
	written := func(name string) *string {
		if a, ok := e.Attr(name); ok {
			return &a.Value
		}
		return nil
	}
	return &document.Region{ID: e.Value("id"), Title: e.Value("title"), Left: written("left"), Right: written("right"),
		Top: written("top"), Bottom: written("bottom"), Height: written("height"), Width: written("width"),
		ZIndex: written("zIndex"), Azimuthal: e.Value("azimuthal"), Polar: e.Value("polar"),
		Direction: e.Value("direction"), Location: written("location"), Place: place(e)}
}

func descriptor(e *syntax.Element) *document.Descriptor {
	d := &document.Descriptor{ID: e.Value("id"), Player: e.Value("player"), ExplicitDur: e.Value("explicitDur"),
		Region: e.Value("region"), Freeze: e.Value("freeze"), MoveLeft: e.Value("moveLeft"),
		MoveRight: e.Value("moveRight"), MoveUp: e.Value("moveUp"), MoveDown: e.Value("moveDown"),
		FocusIndex: e.Value("focusIndex"), FocusBorderColor: e.Value("focusBorderColor"),
		FocusBorderWidth: e.Value("focusBorderWidth"), FocusBorderTransparency: e.Value("focusBorderTransparency"),
		FocusSrc: e.Value("focusSrc"), FocusSelSrc: e.Value("focusSelSrc"), SelBorderColor: e.Value("selBorderColor"),
		TransIn: e.Value("transIn"), TransOut: e.Value("transOut"), Place: place(e)}
	for _, p := range children(e, "descriptorParam") {
		d.DescriptorParams = append(d.DescriptorParams, document.DescriptorParam{Name: p.Value("name"), Value: p.Value("value"), Place: place(p)})
	}
	return d
}
