package structure_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ncl4/engine/structure"
)

const repoRoot = "../.."

func TestTheRepositoryFollowsTheRulesTable(t *testing.T) {
	pkgs, err := structure.Load(repoRoot, structure.Rules.Modules)
	if err != nil {
		t.Fatal(err)
	}
	if got := structure.Check(pkgs, structure.Rules); len(got) > 0 {
		t.Fatalf("the import check fails; change the code to fit the rules table (docs/architecture/05-building-blocks.md §What may import what):\n%s",
			strings.Join(got, "\n"))
	}
}

var write = flag.Bool("write", false, "rewrite the generated section and D2 diagrams of the building-blocks chapter")

const (
	chapter     = repoRoot + "/docs/architecture/05-building-blocks.md"
	diagramsDir = repoRoot + "/docs/architecture/diagrams"
)

func TestTheImportSectionIsCurrent(t *testing.T) {
	doc, err := os.ReadFile(chapter)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := structure.ReplaceSection(string(doc), structure.Section(structure.Rules))
	if err != nil {
		t.Fatal(err)
	}
	if updated != string(doc) {
		if !*write {
			t.Fatalf("%s §What may import what is stale: run `scripts/docs-gen`", chapter)
		}
		if err := os.WriteFile(chapter, []byte(updated), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for name, want := range structure.Diagrams(structure.Rules) {
		p := filepath.Join(diagramsDir, name)
		got, err := os.ReadFile(p)
		if err == nil && string(got) == want {
			continue
		}
		if !*write {
			t.Fatalf("%s is stale: run `scripts/docs-gen`", p)
		}
		if err := os.MkdirAll(diagramsDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
