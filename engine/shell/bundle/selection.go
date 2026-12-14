package bundle

// A Selection accepts the first path that successfully loads for this occurrence of currentApp.
type Selection struct {
	App             string
	paths           []string
	loading, loaded bool
}

func (s *Selection) Path(location string) {
	if location != "" && !s.loaded {
		s.paths = append(s.paths, location)
	}
}

func (s *Selection) NextPath() string {
	if s.loading || len(s.paths) == 0 {
		return ""
	}
	path := s.paths[0]
	s.paths = s.paths[1:]
	s.loading = true
	return path
}

func (s *Selection) Complete(loaded bool) {
	s.loading = false
	s.loaded = loaded
	if loaded {
		s.paths = nil
	}
}
