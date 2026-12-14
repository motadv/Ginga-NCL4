package boundrule

import (
	"bytes"
	"fmt"

	"github.com/yuin/gopher-lua/parse"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// luaSyntax stays silent on a script it cannot read, as the NCLua host reports that when it starts the media.
func luaSyntax(d input, report reporter) {
	if d.script == nil {
		return
	}
	eachMedia(d, func(m *document.Media) {
		name, ok := m.ScriptPath()
		if !ok {
			return
		}
		code, err := d.script(name)
		if err != nil {
			return
		}
		if _, err := parse.Parse(bytes.NewReader(code), name); err != nil {
			report(m.Place.Of("src"), diagnostic.LuaSyntax, "media.src",
				fmt.Sprintf("media %q: Lua syntax error in src %q: %v", m.ID, name, err))
		}
	})
}

// Scripts names the code of every NCLua media of d the App bundle holds.
func Scripts(d *document.Document) []string {
	var names []string
	eachMedia(input{Document: d}, func(m *document.Media) {
		if name, ok := m.ScriptPath(); ok {
			names = append(names, name)
		}
	})
	return names
}

func eachMedia(d input, visit func(m *document.Media)) {
	var walk func(n *document.Node)
	walk = func(n *document.Node) {
		if n.Media != nil {
			visit(n.Media)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	if d.Body != nil {
		walk(d.Body)
	}
}
