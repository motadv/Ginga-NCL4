// Package contextmanager is the Context Manager Kernel module: the user list, with per-user Link copies waiting on #640 as no Link names a user yet (A.3.20 p.152).
package contextmanager

import (
	"slices"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
)

// State holds the user list, in the order the Context Manager reported it.
type State struct {
	users []string
}

func Open() State { return State{} }

func (s State) Copy() State {
	s.users = slices.Clone(s.users)
	return s
}

// Users lists the known users, in the order the Context Manager reported them.
func (s State) Users() []string { return slices.Clone(s.users) }

// Handle keeps the user list; user changes will also make the per-user Link copies once #640 reads a Link's user.
func Handle(_ view.Views, s *State, req boundary.Request) []boundary.Request {
	if r, ok := req.(boundary.UsersChanged); ok {
		s.users = slices.Clone(r.Users)
	}
	return nil
}
