package structure

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

type Group string

const (
	Kernel       Group = "Kernel"
	Shell        Group = "Shell"
	Parser       Group = "Parser"
	Document     Group = "ncl/document"
	Diagnostic   Group = "ncl/diagnostic"
	Wire         Group = "wire"
	Config       Group = "config"
	Cmd          Group = "cmd/"
	Verification Group = "verification"
	OtherModules Group = "other modules"
)

type Row struct {
	Package   string
	Group     Group
	May       []string
	DataOnly  bool
	DeletedBy string
}

type Exception struct {
	Package   string
	Allows    string
	Reason    string
	RemovedBy string
}

const InPackageTests = "in-package tests"
const TestImport = "tests import "

type Module struct {
	Dir  string
	Path string
}

type Table struct {
	Modules    []Module
	Rows       []Row
	Exceptions []Exception
}

type Package struct {
	Path           string
	Imports        []string
	TestImports    []string
	TimeSelectors  []string
	InPackageTests bool
	Funcs          []string
}

func Check(pkgs []Package, table Table) []string {
	c := checker{table: table, used: map[int]bool{}}
	for _, p := range pkgs {
		c.pkg(p)
	}
	for i, e := range table.Exceptions {
		if e.Reason == "" || e.RemovedBy == "" {
			c.fail("exception %s → %s needs a reason and the phase expected to remove it", e.Package, e.Allows)
		}
		if !c.used[i] {
			c.fail("exception %s → %s is no longer needed: remove it from the rules table", e.Package, e.Allows)
		}
	}
	return c.out
}

type checker struct {
	table Table
	used  map[int]bool
	out   []string
}

func (c *checker) fail(format string, args ...any) {
	c.out = append(c.out, fmt.Sprintf(format, args...))
}

func (c *checker) pkg(p Package) {
	row, ok := c.table.row(p.Path)
	if !ok {
		c.fail("%s has no row in the rules table (engine/structure/rules.go)", p.Path)
		return
	}
	for _, imp := range p.Imports {
		switch {
		case c.table.inRepo(imp) || !isStd(imp):
			if !c.table.allows(row.May, imp) && !c.excepted(p.Path, imp) {
				c.fail("%s imports %s: its row allows only %s", p.Path, imp, list(row.May))
			}
		case row.Group.Pure() && banned(imp) && !slices.Contains(row.May, imp) && !c.excepted(p.Path, imp):
			c.fail("%s imports %s: %s purity forbids it", p.Path, imp, row.Group)
		}
	}
	for _, imp := range p.TestImports {
		if imp != p.Path && (c.table.inRepo(imp) || !isStd(imp)) && !c.table.allows(row.May, imp) && !c.excepted(p.Path, imp) && !c.excepted(p.Path, TestImport+imp) {
			c.fail("%s tests import %s: its row allows only %s", p.Path, imp, list(row.May))
		}
	}
	if row.Group.BlackBox() && p.InPackageTests && !c.excepted(p.Path, InPackageTests) {
		name := path.Base(p.Path)
		c.fail("%s has test files in package %s: %s tests are black-box, package %s_test", p.Path, name, row.Group, name)
	}
	if row.DataOnly {
		for _, f := range p.Funcs {
			c.fail("%s declares func %s: the package is data only, so every function is a method on its own types", p.Path, f)
		}
	}
	if row.Group.Pure() {
		for _, sel := range p.TimeSelectors {
			if slices.Contains(ClockCalls, sel) && !c.excepted(p.Path, sel) {
				c.fail("%s calls %s: %s purity forbids reading the clock", p.Path, sel, row.Group)
			}
		}
	}
}

var PureImports = []string{"os", "net", "io/fs", "sync", "log"}

const traceImport = "runtime/trace"

var ClockCalls = []string{"time.Now", "time.Since", "time.Sleep", "time.NewTimer", "time.After", "time.Tick"}

func (g Group) Pure() bool { return g == Kernel || g == Parser }

func (g Group) BlackBox() bool { return g == Kernel || g == Shell || g == Parser }

func banned(std string) bool {
	return std == traceImport || slices.ContainsFunc(PureImports, func(b string) bool { return within(std, b) })
}

func (c *checker) excepted(pkg, allows string) bool {
	for i, e := range c.table.Exceptions {
		if e.Package == pkg && c.table.allows([]string{e.Allows}, allows) {
			c.used[i] = true
			return true
		}
	}
	return false
}

func (t Table) row(path string) (Row, bool) {
	for _, r := range t.Rows {
		if r.Package == path {
			return r, true
		}
	}
	for _, r := range t.Rows {
		if m, ok := strings.CutSuffix(r.Package, "/..."); ok && (path == m || strings.HasPrefix(path, m+"/")) {
			return r, true
		}
	}
	return Row{}, false
}

func (t Table) inRepo(path string) bool {
	return slices.ContainsFunc(t.Modules, func(m Module) bool { return within(path, m.Path) })
}

func (t Table) allows(may []string, imp string) bool {
	if t.inRepo(imp) || isStd(imp) {
		return slices.Contains(may, imp)
	}
	return slices.ContainsFunc(may, func(m string) bool { return within(imp, m) })
}

func within(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

func isStd(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

func list(may []string) string {
	if len(may) == 0 {
		return "the standard library"
	}
	return strings.Join(may, ", ")
}
