package syntax_test

import (
	"os"
	"path/filepath"
	"testing"

	"ncl4/engine/ncl/parser/syntax"
)

func TestXMLReadsBackAsTheSameTree(t *testing.T) {
	files, err := filepath.Glob("../../../../ncl-applications/*/*.ncl")
	if err != nil || len(files) == 0 {
		t.Fatalf("no application to read: %v", err)
	}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		tree, ds := syntax.Read(file, text)
		if len(ds) != 0 {
			continue
		}
		again, ds := syntax.Read(file, []byte(tree.XML()))
		if len(ds) != 0 {
			t.Fatalf("%s: %v", file, ds)
		}
		if tree.XML() != again.XML() || !same(tree, again) {
			t.Errorf("%s does not read back as the same tree", file)
		}
	}
}

func same(one, other *syntax.Element) bool {
	if one.Name != other.Name || len(one.Attrs) != len(other.Attrs) || len(one.Children) != len(other.Children) {
		return false
	}
	for i, a := range one.Attrs {
		if a.Name != other.Attrs[i].Name || a.Value != other.Attrs[i].Value {
			return false
		}
	}
	for i, c := range one.Children {
		if !same(c, other.Children[i]) {
			return false
		}
	}
	return true
}
