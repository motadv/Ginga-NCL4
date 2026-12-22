package wire

import (
	"encoding/json"
	"fmt"
	"strconv"
)

func (t Topics) EditTopic() string { return t.prefix + "/edit" }

func (t Topics) EditResultTopic() string { return t.prefix + "/edit/result" }

// StoredEditTopic carries the edits of a document that is not presented.
func (t Topics) StoredEditTopic() string { return t.prefix + "/edit/stored" }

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

// Edit carries Table A.38's parameters as named fields (A.3.22.2).
type Edit struct {
	Command string    `json:"command"`
	ID      string    `json:"id,omitempty"`
	Time    *EditTime `json:"time,omitempty"`
	Scope   string    `json:"scope,omitempty"`

	BaseID       string   `json:"baseId,omitempty"`
	DocumentID   string   `json:"documentId,omitempty"`
	InterfaceID  string   `json:"interfaceId,omitempty"`
	StartTime    Scalar   `json:"startTime,omitempty"`
	NodeID       string   `json:"nodeId,omitempty"`
	CompositeID  string   `json:"compositeId,omitempty"`
	PropertyID   string   `json:"propertyId,omitempty"`
	Value        Scalar   `json:"value,omitempty"`
	LinkID       string   `json:"linkId,omitempty"`
	XMLNode      string   `json:"xmlNode,omitempty"`
	XMLInterface string   `json:"xmlInterface,omitempty"`
	XMLLink      string   `json:"xmlLink,omitempty"`
	URIList      []string `json:"URIList,omitempty"`
}

// StoredEdit is an edit of the document at EntryPointURL, which is read apart from the App that runs.
type StoredEdit struct {
	Edit
	EntryPointURL string `json:"entryPointUrl"`
}

// Scalar takes a value written as a string, a number or a boolean, as the property's text.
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

// EditTime is seconds from arrival or an RFC 9557 instant.
type EditTime struct {
	Seconds float64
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
