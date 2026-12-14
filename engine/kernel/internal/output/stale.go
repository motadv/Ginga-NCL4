package output

import (
	"maps"
	"slices"

	"ncl4/engine/kernel/boundary"
)

// stale names the nodes whose topics may differ from what Output last published.
type stale struct {
	paths map[string]bool
	all   bool
}

func (s *stale) note(path string) {
	if path == "" {
		return
	}
	if s.paths == nil {
		s.paths = map[string]bool{}
	}
	s.paths[path] = true
}

func (s *stale) noteAll() { s.all = true }

func (s *stale) take(cause string) boundary.ProjectionAsked {
	asked := boundary.ProjectionAsked{Changed: slices.Sorted(maps.Keys(s.paths)), All: s.all, Cause: cause}
	*s = stale{}
	return asked
}

func (s stale) copy() stale {
	s.paths = maps.Clone(s.paths)
	return s
}
