package structure

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	beginMark = "<!-- BEGIN generated from engine/structure/rules.go by `scripts/docs-gen`; edit the rules table, not this text. -->"
	endMark   = "<!-- END generated -->"
)

func ReplaceSection(doc, section string) (string, error) {
	before, rest, ok := strings.Cut(doc, beginMark)
	if !ok {
		return "", errors.New("the chapter lacks the mark " + beginMark)
	}
	_, after, ok := strings.Cut(rest, endMark)
	if !ok {
		return "", errors.New("the chapter lacks the mark " + endMark)
	}
	return before + beginMark + "\n\n" + section + "\n" + endMark + after, nil
}

var level1 = []Group{Cmd, Shell, Kernel, Parser, Document, Diagnostic, Wire, Config, Verification, OtherModules}

func Section(t Table) string {
	var b strings.Builder
	target := t.target()
	b.WriteString("The rules table (`engine/structure/rules.go`) is an import allowlist enforced by `make check` via `go list` to prevent structural drift as the codebase grows. " +
		"Every new package or cross-package import fails until a row allows it.\n\n")
	if t.hasToday() {
		b.WriteString("Today's packages and import graph are held as rows and exceptions, each exception with its reason and the phase expected to remove it. " +
			"An exception nothing needs fails too, so the table only moves toward the target.\n\n")
	}
	b.WriteString("![Allowed imports between package groups](diagrams/imports-level1.svg)\n\n")
	writeRuleNotes(&b, target)
	writeRows(&b, target)
	writeToday(&b, t)
	return b.String()
}

// Diagrams returns generated D2 sources keyed by filename under docs/architecture/diagrams/.
func Diagrams(t Table) map[string]string {
	return map[string]string{
		"imports-level1.d2": renderLevel1D2(t.target()),
	}
}

func (t Table) target() []Row {
	var rows []Row
	for _, r := range t.Rows {
		if r.DeletedBy == "" {
			rows = append(rows, r)
		}
	}
	return rows
}

func short(pkg string) string {
	for _, prefix := range []string{"ncl4/engine/", "ncl4/"} {
		if s, ok := strings.CutPrefix(pkg, prefix); ok {
			return s
		}
	}
	return pkg
}

func nodeID(s string) string {
	return strings.NewReplacer("/", "_", "-", "_", ".", "_", " ", "_").Replace(s)
}

func groupOf(rows []Row, pkg string) (Group, bool) {
	for _, r := range rows {
		if r.Package == pkg {
			return r.Group, true
		}
	}
	return "", false
}

func groupRows(rows []Row, g Group) []Row {
	var out []Row
	for _, r := range rows {
		if r.Group == g {
			out = append(out, r)
		}
	}
	return out
}

func groupClass(g Group) string {
	switch g {
	case Kernel:
		return "kernel"
	case Shell:
		return "shell"
	case Parser:
		return "parser"
	case Document, Diagnostic:
		return "contract"
	case Wire:
		return "external_ref"
	default:
		return "platform"
	}
}

func renderLevel1D2(rows []Row) string {
	type groupEdge struct {
		from, to Group
		label    string
		cls      string
	}
	var edges []groupEdge
	connected := map[Group]bool{}
	for _, from := range level1 {
		members := groupRows(rows, from)
		for _, to := range level1 {
			if to == from {
				continue
			}
			var holders []string
			for _, r := range members {
				if slices.ContainsFunc(r.May, func(m string) bool { g, ok := groupOf(rows, m); return ok && g == to }) {
					holders = append(holders, short(r.Package))
				}
			}
			if len(holders) == 0 {
				continue
			}
			connected[from] = true
			connected[to] = true
			edges = append(edges, groupEdge{
				from:  from,
				to:    to,
				label: edgeLabel(from, members, holders),
				cls:   level1EdgeClass(from, to),
			})
		}
	}

	var b strings.Builder
	b.WriteString("# Generated from engine/structure/rules.go by `scripts/docs-gen`.\n\n")
	b.WriteString("...@_theme\n\n")
	b.WriteString("vars: {\n  d2-config: {\n    layout-engine: elk\n    theme: 0\n  }\n}\n\n")
	b.WriteString("direction: right\n\n")
	for _, g := range level1 {
		if !connected[g] {
			continue
		}
		fmt.Fprintf(&b, "%s: %q {\n  class: %s\n}\n", nodeID(string(g)), string(g), groupClass(g))
	}
	b.WriteString("\n")
	for _, e := range edges {
		if e.label != "" {
			fmt.Fprintf(&b, "%s -> %s: %q { class: %s }\n", nodeID(string(e.from)), nodeID(string(e.to)), e.label, e.cls)
		} else {
			fmt.Fprintf(&b, "%s -> %s { class: %s }\n", nodeID(string(e.from)), nodeID(string(e.to)), e.cls)
		}
	}
	return b.String()
}

func level1EdgeClass(from, to Group) string {
	if from == Cmd || from == Verification || to == Diagnostic || (from == Shell && to == Document) {
		return "e_uses"
	}
	return "e_primary"
}

func compactInGroup(g Group, pkg string) string {
	switch g {
	case Kernel:
		for _, p := range []string{"kernel/internal/", "kernel/"} {
			if s, ok := strings.CutPrefix(pkg, p); ok {
				return s
			}
		}
	case Shell:
		if s, ok := strings.CutPrefix(pkg, "shell/"); ok {
			return s
		}
	case Parser:
		if s, ok := strings.CutPrefix(pkg, "ncl/parser/"); ok {
			return s
		}
		if pkg == "ncl/parser" {
			return "parser"
		}
	}
	return pkg
}

func edgeLabel(from Group, members []Row, holders []string) string {
	var rest []string
	for _, r := range members {
		if !slices.Contains(holders, short(r.Package)) {
			rest = append(rest, compactInGroup(from, short(r.Package)))
		}
	}
	compactHolders := make([]string, len(holders))
	for i, h := range holders {
		compactHolders[i] = compactInGroup(from, h)
	}
	switch {
	case len(rest) == 0:
		return ""
	case len(compactHolders) <= len(rest):
		return wrapEdgeLabel(strings.Join(compactHolders, ", "))
	default:
		return wrapEdgeLabel("all except " + strings.Join(rest, ", "))
	}
}

func wrapEdgeLabel(s string) string {
	if len(s) <= 18 {
		return s
	}
	if i := strings.Index(s, ", "); i >= 0 && i+2 < len(s) {
		return s[:i+1] + "\n" + s[i+2:]
	}
	if i := strings.Index(s, "except "); i >= 0 {
		return s[:i+6] + "\n" + s[i+7:]
	}
	return s
}

func quoted(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = "`" + short(s) + "`"
	}
	return strings.Join(q, ", ")
}

func writeRuleNotes(b *strings.Builder, rows []Row) {
	var trace, shared, sharedMay, leaves, wire, pureLua []string
	for _, r := range rows {
		if r.Group.Pure() && slices.Contains(r.May, lua) {
			pureLua = append(pureLua, r.Package)
		}
		if slices.Contains(r.May, traceImport) {
			trace = append(trace, r.Package)
		}
		switch {
		case r.DataOnly && r.Group == Kernel:
			shared = append(shared, r.Package)
			for _, m := range r.May {
				if !slices.Contains(sharedMay, m) {
					sharedMay = append(sharedMay, m)
				}
			}
		case r.DataOnly:
			leaves = append(leaves, r.Package)
		}
		if slices.Contains(r.May, wirePkg) {
			wire = append(wire, r.Package)
		}
	}
	fmt.Fprintf(b, "- **Purity.** Kernel and Parser packages may not import %s or any package under them, nor the MQTT client or Lua unless their row lists it (only %s lists Lua). "+
		"They may use `time` for its types, but never call %s. Only %s may import `runtime/trace`, to wrap each module call in a region.\n",
		quoted(PureImports), quoted(pureLua), quoted(ClockCalls), quoted(trace))
	fmt.Fprintf(b, "- **Shared Kernel packages.** %s import only %s and the standard library. They hold no function that isn't a method on their own types.\n", quoted(shared), quoted(sharedMay))
	verb, holds := "import", "hold"
	if len(leaves) == 1 {
		verb, holds = "imports", "holds"
	}
	fmt.Fprintf(b, "- **Data-only leaves.** %s %s only the standard library, and %s no function that isn't a method on its own types.\n", quoted(leaves), verb, holds)
	b.WriteString("- **Kernel modules** never import each other. The composer may not import `ncl/document`, so it cannot make an NCL decision.\n")
	b.WriteString("- **Shell parts** never import each other: only the Shell's composer wires them.\n")
	b.WriteString("- **Parser stages** each import only the representation they consume, never another stage.\n")
	fmt.Fprintf(b, "- **Only the Broker adapter** knows the wire: `wire` is imported only by %s.\n", quoted(wire))
	b.WriteString("- **Tests are black-box.** Every test file in a Kernel, Shell or Parser package is `package x_test`. A package's tests may import what its row allows, and the package itself.\n")
	b.WriteString("- **Across modules.** `platform/launcher/` imports nothing from `engine/`.\n\n")
}

func writeRows(b *strings.Builder, rows []Row) {
	fmt.Fprintf(b, "<details>\n<summary><strong>Full package allowlist (%d packages)</strong> — click to expand</summary>\n\n", len(rows))
	b.WriteString("| Package | Group | May import |\n|---|---|---|\n")
	for _, g := range level1 {
		for _, r := range groupRows(rows, g) {
			name := "`" + short(r.Package) + "`"
			if r.DataOnly {
				name += " (data only)"
			}
			fmt.Fprintf(b, "| %s | %s | %s |\n", name, g, quoted(r.May))
		}
	}
	b.WriteString("\n</details>\n")
}

func (t Table) hasToday() bool {
	if len(t.Exceptions) > 0 {
		return true
	}
	return slices.ContainsFunc(t.Rows, func(r Row) bool { return r.DeletedBy != "" })
}

func writeToday(b *strings.Builder, t Table) {
	if !t.hasToday() {
		return
	}
	b.WriteString("#### Exceptions: today's code\n\n" +
		"The packages the restructuring deletes, and every edge or rule of today's code that the target rows do not allow.\n\n" +
		"| Package | Group | Deleted by |\n|---|---|---|\n")
	for _, r := range t.Rows {
		if r.DeletedBy != "" {
			fmt.Fprintf(b, "| `%s` | %s | %s |\n", short(r.Package), r.Group, r.DeletedBy)
		}
	}
	b.WriteString("\n| Package | Allows | Reason | Removed by |\n|---|---|---|---|\n")
	for _, e := range t.Exceptions {
		fmt.Fprintf(b, "| `%s` | `%s` | %s | %s |\n", short(e.Package), short(e.Allows), e.Reason, e.RemovedBy)
	}
}
