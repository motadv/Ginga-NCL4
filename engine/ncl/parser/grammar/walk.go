package grammar

import (
	"fmt"
	"slices"
	"strings"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/parser/syntax"
)

type Profile struct {
	Name      string
	XMLNS     string
	Source    string
	Modules   []string
	Overrides []Row
}

var MainDTV = Profile{
	Name: "MainDTVProfile", XMLNS: "http://www.ncl.org.br/NCL4.0/MainDTVProfile", Source: "A.3.1 p.97",
	Modules: []string{"Structure", "Layout", "Media", "Context", "MediaContentAnchor", "CompositeNodeInterface",
		"PropertyAnchor", "SwitchInterface", "Descriptor", "Font", "Linking", "CausalConnectorFunctionality",
		"ConnectorBase", "TestRule", "TestRuleUse", "ContentControl", "DescriptorControl", "Import",
		"TransitionBase", "Transition", "Metainformation", "Users", "SensoryEffect"},
}

var CausalConnector = Profile{
	Name: "CausalConnectorProfile", XMLNS: "http://www.ncl.org.br/NCL4.0/CausalConnectorProfile", Source: "A.3.1 p.97",
	Modules: []string{"Structure", "CausalConnectorFunctionality", "ConnectorBase"},
	Overrides: []Row{
		{Element: "ncl", Module: "Structure", Source: "A.3.1 p.97",
			About:   "The root of a document that only holds connectors: this profile does not use <body>.",
			Attrs:   []Attr{required("id", ID, ""), attr("title", Text), attr("xmlns", Text)},
			Content: []Child{optional("head")}},
	},
}

var Profiles = []Profile{MainDTV, CausalConnector}

// ProfileOf reads the profile from the root's xmlns; an unknown one is read as MainDTV (A.3.3 p.108).
func ProfileOf(root *syntax.Element) (Profile, bool) {
	xmlns := root.Value("xmlns")
	for _, p := range Profiles {
		if p.XMLNS == xmlns {
			return p, true
		}
	}
	return MainDTV, false
}

func (p Profile) row(element string) (Row, bool) {
	for _, rows := range [][]Row{p.Overrides, Rows} {
		if i := slices.IndexFunc(rows, func(r Row) bool { return r.Element == element }); i >= 0 {
			return rows[i], true
		}
	}
	return Row{}, false
}

func (p Profile) has(module string) bool { return slices.Contains(p.Modules, module) }

// Check walks the whole tree, so one wrong element never hides another's errors.
func Check(root *syntax.Element) []diagnostic.Diagnostic {
	profile, known := ProfileOf(root)
	w := walker{profile: profile}
	if !known {
		xmlns, _ := root.Attr("xmlns")
		at := root.At
		if xmlns.Name != "" {
			at = xmlns.At
		}
		w.report(at, "", diagnostic.UnknownNamespace, "ncl.xmlns",
			fmt.Sprintf("xmlns %q names no NCL 4.0 profile, so the document is read as %s", root.Value("xmlns"), MainDTV.Name))
	}
	if root.Name != "ncl" {
		w.report(root.At, "ncl", diagnostic.UnexpectedElement, root.Name, fmt.Sprintf("the root element is <%s>, not <ncl>", root.Name))
		return w.ds
	}
	w.element(root)
	return w.ds
}

// CheckElement leaves out where the element may stand, as an example or an edit's fragment has no parent to read.
func CheckElement(profile Profile, e *syntax.Element) []diagnostic.Diagnostic {
	w := walker{profile: profile}
	if _, known := profile.row(e.Name); !known {
		w.report(e.At, "", diagnostic.UnexpectedElement, e.Name, fmt.Sprintf("<%s> is not an NCL element", e.Name))
		return w.ds
	}
	w.element(e)
	return w.ds
}

type walker struct {
	profile Profile
	ds      []diagnostic.Diagnostic
}

func (w *walker) report(at syntax.Position, element string, code diagnostic.Code, subject, message string) {
	d := at.Diagnostic(code, subject, message)
	d.Rule = diagnostic.Rule(element)
	w.ds = append(w.ds, d)
}

func (w *walker) element(e *syntax.Element) {
	row, _ := w.profile.row(e.Name)
	if !w.profile.has(row.Module) {
		w.report(e.At, e.Name, diagnostic.ModuleNotInProfile, e.Name,
			fmt.Sprintf("<%s> belongs to the %s module, which profile %s does not include", e.Name, row.Module, w.profile.Name))
	}
	w.attrs(e, row)
	if !row.AnyContent {
		w.children(e, row)
	}
}

func (w *walker) attrs(e *syntax.Element, row Row) {
	for _, a := range e.Attrs {
		i := slices.IndexFunc(row.Attrs, func(r Attr) bool { return r.Name == a.Name })
		if i < 0 {
			if a.Name != "xmlns" {
				w.report(a.At, e.Name, diagnostic.UndefinedAttribute, e.Name+"."+a.Name,
					fmt.Sprintf("<%s> defines no attribute %q, so it is ignored", e.Name, a.Name))
			}
			continue
		}
		if row.Parameters && strings.HasPrefix(a.Value, "$") {
			continue
		}
		valueType := row.Attrs[i].ValueType
		if problem := valueType.problem(a.Value); problem != "" {
			w.report(a.At, e.Name, valueType.Reports, e.Name+"."+a.Name, fmt.Sprintf("%s of <%s>: %s", a.Name, e.Name, problem))
		}
	}
	for _, r := range row.Attrs {
		if _, ok := e.Attr(r.Name); r.Required && !ok {
			missing := diagnostic.MissingAttribute
			if r.ValueType.Name == ID.Name {
				missing = diagnostic.InvalidID
			}
			w.report(e.At, e.Name, missing, e.Name+"."+r.Name, fmt.Sprintf("<%s> needs the %s attribute", e.Name, r.Name))
		}
	}
}

func (w *walker) children(e *syntax.Element, row Row) {
	counts := make([]int, len(row.Content))
	for _, c := range e.Children {
		if _, known := w.profile.row(c.Name); !known {
			w.report(c.At, e.Name, diagnostic.UnexpectedElement, c.Name, fmt.Sprintf("<%s> is not an NCL element", c.Name))
			continue
		}
		group := w.group(row, counts, c.Name)
		switch {
		case group < 0:
			w.report(c.At, e.Name, diagnostic.UnexpectedElement, c.Name, fmt.Sprintf("<%s> cannot be a child of <%s>", c.Name, e.Name))
		case row.Content[group].Max != many && counts[group] >= row.Content[group].Max:
			w.report(c.At, e.Name, diagnostic.UnexpectedElement, c.Name, fmt.Sprintf("<%s> holds %s", e.Name, holds(row.Content[group])))
		}
		if group >= 0 {
			counts[group]++
		}
		w.element(c)
	}
	for i, g := range row.Content {
		if counts[i] < g.Min {
			w.report(e.At, e.Name, diagnostic.MissingChild, e.Name, fmt.Sprintf("<%s> needs %s", e.Name, holds(g)))
		}
	}
}

// group fills groups in order, so assessmentStatement's two attributeAssessments land in both of its groups.
func (w *walker) group(row Row, counts []int, name string) int {
	found := -1
	for i, g := range row.Content {
		if !slices.Contains(g.Names, name) {
			continue
		}
		if g.Max == many || counts[i] < g.Max {
			return i
		}
		found = i
	}
	return found
}

func holds(g Child) string {
	names := "<" + strings.Join(g.Names, "> or <") + ">"
	switch {
	case g.Min == 1 && g.Max == 1:
		return "exactly one " + names
	case g.Max == 1:
		return "at most one " + names
	default:
		return "at least one " + names
	}
}
