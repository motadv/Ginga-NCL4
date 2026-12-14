// Package settings is the Settings Kernel module: one application group per document, with or without a settings node, and the snapshot scripts read (A.3.5 p.114, D.6).
package settings

import (
	"maps"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
)

// State holds the application group of a document with no settings node, and the snapshot scripts were last sent.
type State struct {
	// application stands in for the settings node a document does not declare, so Focus and Key control work the same either way (per-node-topics).
	application map[string]string
	sent        map[string]string
}

// Open starts with no snapshot sent, so the presented values reach every script before the body starts.
func Open() State {
	return State{application: map[string]string{}}
}

// Copy shares no mutable value with s.
func (s State) Copy() State {
	s.application, s.sent = maps.Clone(s.application), maps.Clone(s.sent)
	return s
}

// Setting reads the settings node's value, or the group's without one, falling back to the default.
func (s State) Setting(v view.Presentation, name string) string {
	value := s.application[name]
	if path, ok := settingsNode(v); ok {
		value = v.Property(path, name)
	}
	if value != "" {
		return value
	}
	return boundary.SettingDefaults[name]
}

// Handle keeps the application group and asks for what changes the settings node or the scripts' snapshot.
func Handle(v view.Presentation, s *State, req boundary.Request) []boundary.Request {
	switch q := req.(type) {
	case boundary.ApplicationStarted:
		s.application = map[string]string{}
		return s.check(v)
	case boundary.DocumentStarted:
		return s.check(v)
	case boundary.SettingSet:
		if path, ok := settingsNode(v); ok {
			return []boundary.Request{boundary.SettingAttributed{Path: path, Variable: q.Variable, Value: q.Value}}
		}
		s.application[q.Variable] = q.Value
	case boundary.Settled:
		return s.check(v)
	}
	return nil
}

func (s *State) check(v view.Presentation) []boundary.Request {
	now := values(v)
	if maps.Equal(s.sent, now) {
		return nil
	}
	s.sent = now
	return []boundary.Request{boundary.SettingsSnapshot{Values: maps.Clone(now)}}
}

func values(v view.Presentation) map[string]string {
	if path, ok := settingsNode(v); ok {
		return v.Values(path)
	}
	return map[string]string{}
}

// settingsNode is the document's settings media, when it declares one (A.3.5 p.114).
func settingsNode(v view.Presentation) (string, bool) {
	root := v.Root()
	if root == nil {
		return "", false
	}
	if n := root.SettingsNode(); n != nil {
		return n.Path, true
	}
	return "", false
}
