package kernel_test

import (
	"slices"
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

// ADR one-ordered-reaction: the composer runs everything a module raises, to the end, before the next module in the row hears the request.
func TestARequestRaisedByTheFirstModuleInARowRunsBeforeTheSecondHearsIt(t *testing.T) {
	var order []string
	rows := []kernel.ReactionRow{
		{Message: "follow-up-due", Modules: []string{"first", "second"}},
		{Message: "reaction-end", Modules: []string{"inner"}},
		{Message: "withdraw", Modules: []string{"inner"}},
	}
	kernel.DeliverRows(boundary.FollowUpDue{}, rows, func(module string, req boundary.Request) []boundary.Request {
		order = append(order, module+":"+req.Name())
		switch {
		case module == "first":
			return []boundary.Request{boundary.ReactionEnd{}}
		case module == "inner" && req.Name() == "reaction-end":
			return []boundary.Request{boundary.Withdraw{}}
		}
		return nil
	})

	want := []string{"first:follow-up-due", "inner:reaction-end", "inner:withdraw", "second:follow-up-due"}
	if !slices.Equal(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

// ADR one-ordered-reaction: a handler steps a nested child on the child's own composer, so the
// parent's held follow-ups stay as they were while the child delivers.
func TestAStepOnANestedChildLeavesTheParentFollowUpsHeld(t *testing.T) {
	rows := []kernel.ReactionRow{
		{Message: "follow-up", Modules: []string{"holder", "step"}},
		{Message: "nested-step", Modules: []string{"holder"}},
	}
	var parent, child []boundary.Request
	stepped := false
	kernel.DeliverRows(boundary.FollowUp{}, rows, func(module string, req boundary.Request) []boundary.Request {
		switch module {
		case "holder":
			parent = append(parent, req)
		case "step":
			stepped = true
			kernel.DeliverRows(boundary.NestedStep{}, rows, func(name string, nested boundary.Request) []boundary.Request {
				if name == "holder" {
					child = append(child, nested)
				}
				return nil
			})
		}
		return nil
	})
	if !stepped {
		t.Fatal("the parent handler did not step the child")
	}
	if len(parent) != 1 || parent[0].Name() != "follow-up" {
		t.Fatalf("parent follow-ups = %v, want the one it held", parent)
	}
	if len(child) != 1 || child[0].Name() != "nested-step" {
		t.Fatalf("child follow-ups = %v, want the one it held", child)
	}
}
