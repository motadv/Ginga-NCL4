package document_test

import (
	"slices"
	"testing"

	. "ncl4/engine/ncl/document"
)

func TestNodeWalkVisitsANodeBeforeItsChildrenInDocumentOrder(t *testing.T) {
	body := NewBody("main")
	child := &Node{ID: "a", Path: "main/a", Parent: body}
	grandchild := &Node{ID: "b", Path: "main/a/b", Parent: child}
	sibling := &Node{ID: "c", Path: "main/c", Parent: body}
	child.Children = []*Node{grandchild}
	body.Children = []*Node{child, sibling}

	var visited []string
	body.Walk(func(n *Node) { visited = append(visited, n.Path) })

	want := []string{"main", "main/a", "main/a/b", "main/c"}
	if !slices.Equal(visited, want) {
		t.Fatalf("Walk visited %v, want %v", visited, want)
	}
}

func TestNodeWalkIgnoresANilNode(t *testing.T) {
	var n *Node
	n.Walk(func(*Node) { t.Fatal("Walk visited a nil node") })
}
