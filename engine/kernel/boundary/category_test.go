package boundary_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"unicode"
)

var categoryMarkers = map[string]string{"domainEvent": "DomainEvent", "requestToOwner": "RequestToOwner", "answer": "Answer"}

// A message between Kernel modules is exactly one of a Domain event, a Request to an owner or an Answer (ADR kernel-and-shell).
func TestEveryMessageBetweenModulesHasExactlyOneCategory(t *testing.T) {
	for message, of := range messageCategories(t) {
		if len(of) != 1 {
			t.Errorf("%s is %s; a message is exactly one", message, strings.Join(of, " and "))
		}
	}
}

// A Request to an owner is named in the imperative, like the work it asks; a past-tense name reads as a fact (GLOSSARY Request to an owner).
func TestNoRequestToOwnerIsNamedLikeAFact(t *testing.T) {
	for message, of := range messageCategories(t) {
		if !slices.Contains(of, "RequestToOwner") {
			continue
		}
		if last := lastWord(message); strings.HasSuffix(last, "ed") {
			t.Errorf("%s ends in %q, so asking for it reads as a fact; name the work it asks", message, last)
		}
	}
}

func messageCategories(t *testing.T) map[string][]string {
	t.Helper()
	pkgs, err := parser.ParseDir(token.NewFileSet(), ".", func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	categories := map[string][]string{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Recv == nil {
					continue
				}
				if category, marks := categoryMarkers[fn.Name.Name]; marks {
					message := receiverName(fn.Recv.List[0].Type)
					categories[message] = append(categories[message], category)
				}
			}
		}
	}
	if len(categories) == 0 {
		t.Fatal("no message declares a category")
	}
	return categories
}

func lastWord(name string) string {
	i := strings.LastIndexFunc(name, unicode.IsUpper)
	return name[max(i, 0):]
}

func receiverName(expr ast.Expr) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	return expr.(*ast.Ident).Name
}
