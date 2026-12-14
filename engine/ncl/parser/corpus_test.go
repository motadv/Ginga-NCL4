package parser_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ncl4/engine/ncl/parser"
)

// The corpus names each document for what it should do: an invalid one fails, any other loads without an error.
func TestEachCorpusDocumentLoadsAsItsNameSays(t *testing.T) {
	paths, _ := filepath.Glob("documents/*.ncl")
	more, _ := filepath.Glob("testdata/*/*.ncl")
	for _, path := range append(paths, more...) {
		t.Run(path, func(t *testing.T) {
			read := func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(filepath.Dir(path), name)) }
			ds, err := parser.Parse(read, filepath.Base(path))
			if err != nil {
				t.Fatal(err)
			}
			errs := errorsIn(ds)
			switch invalid := strings.Contains(path, "invalid"); {
			case !invalid && len(errs) > 0:
				t.Errorf("want no error, got %v", errs)
			case invalid && len(errs) == 0:
				t.Error("want an error, got none")
			}
		})
	}
}
