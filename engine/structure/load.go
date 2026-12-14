package structure

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
)

func Load(root string, modules []Module) ([]Package, error) {
	var pkgs []Package
	for _, m := range modules {
		dir := filepath.Join(root, m.Dir)
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); errors.Is(err, os.ErrNotExist) {
			continue
		}
		listed, err := goList(dir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m.Dir, err)
		}
		for _, l := range listed {
			p, err := l.facts()
			if err != nil {
				return nil, err
			}
			pkgs = append(pkgs, p)
		}
	}
	return pkgs, nil
}

type listed struct {
	ImportPath   string
	Dir          string
	Imports      []string
	TestImports  []string
	XTestImports []string
	GoFiles      []string
	TestGoFiles  []string
}

func goList(dir string) ([]listed, error) {
	cmd := exec.Command("go", "list", "-json", "./...")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w: %s", err, stderr.String())
	}
	var all []listed
	for dec := json.NewDecoder(bytes.NewReader(out)); dec.More(); {
		var l listed
		if err := dec.Decode(&l); err != nil {
			return nil, err
		}
		all = append(all, l)
	}
	return all, nil
}

func (l listed) facts() (Package, error) {
	p := Package{Path: l.ImportPath, Imports: l.Imports, TestImports: append(slices.Clone(l.TestImports), l.XTestImports...),
		InPackageTests: len(l.TestGoFiles) > 0}
	seen := map[string]bool{}
	fset := token.NewFileSet()
	for _, name := range l.GoFiles {
		f, err := parser.ParseFile(fset, filepath.Join(l.Dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return Package{}, err
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil {
				p.Funcs = append(p.Funcs, fn.Name.Name)
			}
		}
		timeName := importName(f, "time")
		if timeName == "" {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if x, ok := sel.X.(*ast.Ident); ok && x.Name == timeName {
					if s := "time." + sel.Sel.Name; !seen[s] {
						seen[s] = true
						p.TimeSelectors = append(p.TimeSelectors, s)
					}
				}
			}
			return true
		})
	}
	return p, nil
}

func importName(f *ast.File, importPath string) string {
	for _, imp := range f.Imports {
		if p, _ := strconv.Unquote(imp.Path.Value); p == importPath {
			if imp.Name != nil {
				return imp.Name.Name
			}
			return path.Base(importPath)
		}
	}
	return ""
}
