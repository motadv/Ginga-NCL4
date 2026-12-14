package contextmanager_test

import (
	"slices"
	"testing"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/contextmanager"
	"ncl4/engine/kernel/view"
)

// A.3.20 p.152: the Context Manager owns the user list that multi-user Links and remote devices read.
func TestUsersAreKeptInReportedOrder(t *testing.T) {
	s := contextmanager.Open()
	contextmanager.Handle(view.Views{}, &s, boundary.UsersChanged{Users: []string{"anonymous"}})
	if got := s.Users(); !slices.Equal(got, []string{"anonymous"}) {
		t.Fatalf("users = %v, want [anonymous]", got)
	}
}
