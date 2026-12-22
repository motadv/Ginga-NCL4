package boundary

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	CommandSetPropertyValue = "setPropertyValue"
	CommandStartDocument    = "startDocument"
	CommandStopDocument     = "stopDocument"
	CommandPauseDocument    = "pauseDocument"
	CommandResumeDocument   = "resumeDocument"
	CommandAddNode          = "addNode"
	CommandRemoveNode       = "removeNode"
	CommandAddInterface     = "addInterface"
	CommandRemoveInterface  = "removeInterface"
	CommandAddLink          = "addLink"
	CommandRemoveLink       = "removeLink"
)

const (
	ScopeDocument     = "document"
	ScopePresentation = "presentation"
)

const (
	OutcomeScheduled = "scheduled"
	OutcomeApplied   = "applied"
	OutcomeIgnored   = "ignored"
)

type Edit struct {
	Command string    `json:"command"`
	ID      string    `json:"id,omitempty"`
	Time    *EditTime `json:"time,omitempty"`
	Scope   string    `json:"scope,omitempty"`

	BaseID       string           `json:"baseId,omitempty"`
	DocumentID   string           `json:"documentId,omitempty"`
	InterfaceID  string           `json:"interfaceId,omitempty"`
	StartTime    Scalar           `json:"startTime,omitempty"`
	NodeID       string           `json:"nodeId,omitempty"`
	CompositeID  string           `json:"compositeId,omitempty"`
	PropertyID   string           `json:"propertyId,omitempty"`
	Value        Scalar           `json:"value,omitempty"`
	LinkID       string           `json:"linkId,omitempty"`
	XMLNode      string           `json:"xmlNode,omitempty"`
	XMLInterface string           `json:"xmlInterface,omitempty"`
	XMLLink      string           `json:"xmlLink,omitempty"`
	URIList      []string         `json:"URIList,omitempty"`
	Checked      *CheckedFragment `json:"-"`
}

type CheckedFragment struct {
	// The Parser's syntax tree stays opaque to the boundary.
	Tree    any
	Err     error
	Scripts map[string][]byte
	// Nested holds the document each added NCL media embeds, by the media's id.
	Nested map[string]NestedDocument
}

func (e Edit) Fragment() (param, text string) {
	param, text, _ = e.fragment()
	return param, text
}

func (e Edit) CheckFragmentElement(name string) error {
	param, _, names := e.fragment()
	if param != "" && !slices.Contains(names, name) {
		return fmt.Errorf("%s is a <%s>, not one of <%s>", param, name, strings.Join(names, ">, <"))
	}
	return nil
}

// fragment selects the XML parameter and element names from Table A.38 (A.3.22.2).
func (e Edit) fragment() (param, text string, names []string) {
	switch e.Command {
	case CommandAddNode:
		return "xmlNode", e.XMLNode, []string{"context", "media", "switch"}
	case CommandAddInterface:
		return "xmlInterface", e.XMLInterface, []string{"area", "port", "property", "switchPort"}
	case CommandAddLink:
		return "xmlLink", e.XMLLink, []string{"link"}
	}
	return "", "", nil
}

type Scalar string

func (s *Scalar) UnmarshalJSON(data []byte) error {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v := v.(type) {
	case string:
		*s = Scalar(v)
	case float64:
		*s = Scalar(strconv.FormatFloat(v, 'f', -1, 64))
	case bool:
		*s = Scalar(strconv.FormatBool(v))
	case nil:
		*s = ""
	default:
		return fmt.Errorf("value %s is not a string, number or boolean", data)
	}
	return nil
}

type EditTime struct {
	Seconds Seconds
	Instant string
}

func (t *EditTime) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &t.Instant); err == nil {
		return nil
	}
	if err := json.Unmarshal(data, &t.Seconds); err != nil {
		return fmt.Errorf("time %s is neither seconds nor an instant", data)
	}
	return nil
}

func (t *EditTime) Wait(now time.Time) (time.Duration, error) {
	if t == nil {
		return 0, nil
	}
	if t.Instant == "" {
		return t.Seconds.Duration(), nil
	}
	at, err := t.parsed()
	if err != nil {
		return 0, fmt.Errorf("time %w", err)
	}
	return at.Sub(now), nil
}

// StartInstant is the instant startTime names, or the zero Time for a start from the document's initial point (A.3.22.2 Table A.38).
func (e Edit) StartInstant() (time.Time, error) {
	if e.StartTime == "" || e.StartTime == "0" {
		return time.Time{}, nil
	}
	at, err := (&EditTime{Instant: string(e.StartTime)}).parsed()
	if err != nil {
		return time.Time{}, fmt.Errorf("startTime %w", err)
	}
	return at, nil
}

func (t *EditTime) parsed() (time.Time, error) {
	stamp, _, _ := strings.Cut(t.Instant, "[")
	at, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil {
		return time.Time{}, fmt.Errorf("%q is not an RFC 9557 instant", t.Instant)
	}
	return at, nil
}

type EditResult struct {
	ID      string `json:"id"`
	Scope   string `json:"scope"`
	Command string `json:"command"`
	Outcome string `json:"outcome"`
	Reason  string `json:"reason,omitempty"`
	At      int64  `json:"at,omitempty"`
	// ParentID and ElementID name, by id, the node, interface or link an add or remove applied to, and what holds it.
	ParentID  string  `json:"parentId,omitempty"`
	ElementID string  `json:"elementId,omitempty"`
	Voided    *Voided `json:"voided,omitempty"`
	// Document is the kept document with every editing result so far, when this edit changed it (A.3.22.2).
	Document string `json:"document,omitempty"`
}

type Voided struct {
	Links             []string `json:"links,omitempty"`
	Ports             []string `json:"ports,omitempty"`
	BindRules         []string `json:"bindRules,omitempty"`
	DefaultComponents []string `json:"defaultComponents,omitempty"`
	Mappings          []string `json:"mappings,omitempty"`
}
