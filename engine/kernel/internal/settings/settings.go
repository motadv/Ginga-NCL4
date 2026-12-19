// Package settings is the Settings Kernel module: one application group per document, with or without a settings node, the <class_id> groups
// the RDM's device lists give, and the snapshot scripts read (A.3.5 p.114, Table A.19, D.6).
package settings

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
)

// State holds the application group of a document with no settings node, and the snapshot scripts were last sent.
type State struct {
	// application stands in for the settings node a document does not declare, so Focus and Key control work the same either way (per-node-topics).
	application map[string]string
	// devices holds the variables of the <class_id> groups, which a settings node also gets (A.3.5 Table A.19).
	devices map[string]string
	sent    map[string]string
}

// Open starts with no snapshot sent, so the presented values reach every script before the body starts.
func Open() State {
	return State{application: map[string]string{}, devices: map[string]string{}}
}

// Copy shares no mutable value with s.
func (s State) Copy() State {
	s.application, s.devices, s.sent = maps.Clone(s.application), maps.Clone(s.devices), maps.Clone(s.sent)
	return s
}

// Setting reads the settings node's value, or the group's without one, falling back to the default.
func (s State) Setting(v view.Presentation, name string) string {
	value := s.application[name]
	if device, ok := s.devices[name]; ok {
		value = device
	}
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
		return append(attributions(v, s.devices), s.check(v)...)
	case boundary.DevicesChanged:
		return append(s.devicesChanged(v, q), s.check(v)...)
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

// devicesChanged replaces the class's group, leaving with no value a variable the list no longer gives.
func (s *State) devicesChanged(v view.Presentation, q boundary.DevicesChanged) []boundary.Request {
	next := classGroup(q)
	changed := map[string]string{}
	for name := range s.devices {
		if _, kept := next[name]; !kept && strings.HasPrefix(name, q.Class+".") {
			changed[name] = ""
			delete(s.devices, name)
		}
	}
	for name, value := range next {
		if s.devices[name] != value {
			changed[name] = value
			s.devices[name] = value
		}
	}
	return attributions(v, changed)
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

// classGroup is the <class_id> group of the list: devNumber, and the screen sizes each device informed, by its place in the
// list (A.3.5 Table A.19).
func classGroup(q boundary.DevicesChanged) map[string]string {
	group := map[string]string{q.Class + ".devNumber": strconv.Itoa(len(q.Devices))}
	for i, d := range q.Devices {
		index := "(" + strconv.Itoa(i+1) + ")"
		if d.ScreenSize != "" {
			group[q.Class+".screenSize"+index] = d.ScreenSize
		}
		if d.ScreenGraphicSize != "" {
			group[q.Class+".screenGraphicSize"+index] = d.ScreenGraphicSize
		}
	}
	return group
}

// attributions set the variables on the settings node, when the document declares one.
func attributions(v view.Presentation, variables map[string]string) []boundary.Request {
	path, ok := settingsNode(v)
	if !ok {
		return nil
	}
	var raised []boundary.Request
	for _, name := range slices.Sorted(maps.Keys(variables)) {
		raised = append(raised, boundary.SettingAttributed{Path: path, Variable: name, Value: variables[name]})
	}
	return raised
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
