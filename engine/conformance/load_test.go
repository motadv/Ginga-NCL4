package conformance_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/conformance"
)

const cited = `{"behaviour": "b", "norm": [{"clause": "A.3.4", "page": "109", "assertion": "a"}], "steps": [{"input": {"run": true}}]}`

func writeCase(t *testing.T, root, dir, caseJSON string) {
	t.Helper()
	full := filepath.Join(root, dir)
	if err := os.MkdirAll(full, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(full, "case.json"), []byte(caseJSON), 0o644)
	os.WriteFile(filepath.Join(full, "main.ncl"), []byte("<ncl/>"), 0o644)
}

func TestLoadOrdersFoldersByTheirNumbers(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"A.3.12/reuse/01-a", "A.3.4/regions/10-b", "A.3.4/regions/02-c", "D.4/canvas/01-d"} {
		writeCase(t, root, dir, cited)
	}
	cases, err := conformance.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, c := range cases {
		dirs = append(dirs, c.Dir)
	}
	want := []string{"A.3.4/regions/02-c", "A.3.4/regions/10-b", "A.3.12/reuse/01-a", "D.4/canvas/01-d"}
	if !slices.Equal(dirs, want) {
		t.Errorf("order = %v, want %v", dirs, want)
	}

}

func TestLoadRefusesACaseCitingNoPage(t *testing.T) {
	root := t.TempDir()
	writeCase(t, root, "A.3.4/regions/01-a", strings.Replace(cited, `"page": "109"`, `"page": ""`, 1))
	if _, err := conformance.Load(root); err == nil || !strings.Contains(err.Error(), "A.3.4/regions/01-a") {
		t.Errorf("err = %v, want the uncited case named", err)
	}
}

func TestLoadRefusesAPendingMarkNamingNoIssue(t *testing.T) {
	root := t.TempDir()
	writeCase(t, root, "A.3.4/regions/01-a", strings.Replace(cited, `"behaviour"`, `"pending": "later", "behaviour"`, 1))
	if _, err := conformance.Load(root); err == nil || !strings.Contains(err.Error(), "names no issue") {
		t.Errorf("err = %v, want the pending mark refused", err)
	}
}
