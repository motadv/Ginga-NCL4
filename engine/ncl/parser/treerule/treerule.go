package treerule

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/parser/syntax"
)

// Rule holds what a row cannot state, as it reads more than one element or attribute.
type Rule struct {
	Name         string
	About        string
	Source       string
	Wrong, Right string
	check        func(root *syntax.Element, report reporter)
}

type reporter func(at syntax.Position, code diagnostic.Code, subject, message string)

var Rules = []Rule{
	{Name: "duplicate-id", About: "No two elements of one document have the same id, and an importNCL's or importBase's alias is one of its ids.", Source: "A.3.3 p.107, A.3.12 p.137", check: uniqueID,
		Wrong: `<body id="b">
  <media id="intro" src="intro.mp4"/>
  <media id="intro" src="question.png"/>
</body>`,
		Right: `<body id="b">
  <media id="intro" src="intro.mp4"/>
  <media id="question" src="question.png"/>
</body>`},
	{Name: "type-without-src", About: "A media with neither src nor refer needs a type, which says what it is.", Source: "A.3.5 p.115",
		check: typeWithoutSrc,
		Wrong: `<media id="settings"/>`,
		Right: `<media id="settings" type="application/x-ginga-settings"/>`},
	{Name: "interface-id-clash", About: "A property's name is not the id of another interface of the same node.", Source: "A.3.6 p.118, p.120",
		check: interfaceIDClash,
		Wrong: `<media id="song" src="song.mp3">
  <area id="top" begin="1s"/>
  <property name="top"/>
</media>`,
		Right: `<media id="song" src="song.mp3">
  <area id="chorus" begin="1s"/>
  <property name="top"/>
</media>`},
	{Name: "body-id-clash", About: "The body's id, or the ncl's when the body has none, is none of the names the document's own topics take: nodes, head, edit, keyEvent, devices, effects.", Source: "A.3.3 p.107; docs/architecture/wire-contract.md §Conventions",
		check: bodyIDClash,
		Wrong: `<ncl id="quiz"><body id="nodes"/></ncl>`,
		Right: `<ncl id="quiz"><body id="quizBody"/></ncl>`},
	{Name: "named-focus", About: "No child node or interface is named focus, the leaf that carries its parent's Focus flag.", Source: "docs/architecture/wire-contract.md §Focus",
		check: namedFocus,
		Wrong: `<context id="menu">
  <media id="focus" src="ring.png"/>
</context>`,
		Right: `<context id="menu">
  <media id="ring" src="ring.png"/>
</context>`},
	{Name: "code-area", About: "An area of an NCLua script names a part of the code by its label, and has no time.", Source: "A.4.5 p.187",
		check: codeArea,
		Wrong: `<media id="game" src="game.lua">
  <area id="menu" begin="1s" label="menu"/>
</media>`,
		Right: `<media id="game" src="game.lua">
  <area id="menu" label="menu"/>
</media>`},
}

func Check(root *syntax.Element) []diagnostic.Diagnostic {
	var ds []diagnostic.Diagnostic
	for _, r := range Rules {
		r.check(root, func(at syntax.Position, code diagnostic.Code, subject, message string) {
			d := at.Diagnostic(code, subject, message)
			d.Rule = diagnostic.Rule(r.Name)
			ds = append(ds, d)
		})
	}
	return ds
}

// uniqueID counts an alias as an id, as an alias#id reference reads both from one name space.
func uniqueID(root *syntax.Element, report reporter) {
	first := map[string]syntax.Attr{}
	root.Walk(func(e, _ *syntax.Element) {
		id, ok := e.Attr("id")
		if e.Name == "importNCL" || e.Name == "importBase" {
			id, ok = e.Attr("alias")
		}
		if !ok || id.Value == "" {
			return
		}
		if prior, used := first[id.Value]; used {
			report(id.At, diagnostic.DuplicateID, e.Name+"."+id.Name,
				fmt.Sprintf("id %q is already used at line %d", id.Value, prior.At.Line))
			return
		}
		first[id.Value] = id
	})
}

func typeWithoutSrc(root *syntax.Element, report reporter) {
	root.Walk(func(e, _ *syntax.Element) {
		if e.Name != "media" {
			return
		}
		if _, ok := e.Attr("src"); ok {
			return
		}
		if _, ok := e.Attr("refer"); ok {
			return
		}
		if _, ok := e.Attr("type"); !ok {
			report(e.At, diagnostic.MissingAttribute, "media.type", "<media> without src needs the type attribute")
		}
	})
}

func interfaceIDClash(root *syntax.Element, report reporter) {
	root.Walk(func(e, _ *syntax.Element) {
		owner := fmt.Sprintf("<%s id=%q>", e.Name, e.Value("id"))
		seen := map[string]string{}
		for _, c := range e.Children {
			if c.Name == "area" || c.Name == "port" || c.Name == "switchPort" {
				seen[c.Value("id")] = c.Name
			}
		}
		for _, c := range e.Children {
			name, ok := c.Attr("name")
			if c.Name != "property" || !ok {
				continue
			}
			if kind, clash := seen[name.Value]; clash {
				report(name.At, diagnostic.InterfaceIDClash, "property.name",
					fmt.Sprintf("property %q has the same name as %s %q of %s", name.Value, kind, name.Value, owner))
				continue
			}
			seen[name.Value] = "property"
		}
	})
}

func codeArea(root *syntax.Element, report reporter) {
	root.Walk(func(e, _ *syntax.Element) {
		if e.Name != "media" || !isNCLua(e) {
			return
		}
		for _, a := range e.Children {
			if a.Name != "area" {
				continue
			}
			for _, timed := range []string{"begin", "end"} {
				if t, ok := a.Attr(timed); ok {
					report(t.At, diagnostic.CodeArea, "area."+timed, fmt.Sprintf(
						"area %q of NCLua media %q: %s is ignored, as a part of the code has no time", a.Value("id"), e.Value("id"), timed))
				}
			}
			if _, ok := a.Attr("label"); !ok {
				report(a.At, diagnostic.CodeArea, "area.label", fmt.Sprintf(
					"area %q of NCLua media %q has no label to name its part of the code", a.Value("id"), e.Value("id")))
			}
		}
	})
}

func isNCLua(media *syntax.Element) bool {
	switch media.Value("type") {
	case "application/x-ginga-NCLua", "application/x-ncl-NCLua":
		return true
	case "":
		return strings.EqualFold(path.Ext(media.Value("src")), ".lua")
	}
	return false
}

// documentLevels sit beside the body's id below the document's topic prefix (wire-contract.md §The document's projection).
var documentLevels = []string{"nodes", "head", "edit", "keyEvent", "devices", "effects"}

func bodyIDClash(root *syntax.Element, report reporter) {
	if root.Name != "ncl" {
		return
	}
	named := root
	for _, c := range root.Children {
		if _, ok := c.Attr("id"); c.Name == "body" && ok {
			named = c
		}
	}
	id, ok := named.Attr("id")
	if !ok || !slices.Contains(documentLevels, id.Value) {
		return
	}
	report(id.At, diagnostic.BodyIDClash, named.Name+".id",
		fmt.Sprintf("%s id %q is the name of the document's %s topic", named.Name, id.Value, id.Value))
}

var namedNodes = []string{"media", "context", "switch", "area", "port", "switchPort"}

func namedFocus(root *syntax.Element, report reporter) {
	root.Walk(func(e, _ *syntax.Element) {
		attribute := "id"
		if e.Name == "property" {
			attribute = "name"
		} else if !slices.Contains(namedNodes, e.Name) {
			return
		}
		if name, ok := e.Attr(attribute); ok && name.Value == "focus" {
			report(name.At, diagnostic.NamedFocus, e.Name+"."+attribute,
				fmt.Sprintf("%s %q shares its parent's focus topic level", e.Name, name.Value))
		}
	})
}
