package broker

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sync/atomic"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/wire"
)

// Topics holds, beside the app's topic names, the node list it last published, against which report topics parse.
type Topics struct {
	wire.Topics
	app  boundary.AppID
	tree *atomic.Pointer[wire.Tree]
}

func ForApp(service, app string) Topics {
	return Topics{Topics: wire.NewTopics(service, app), app: boundary.AppID{Service: service, ID: app}, tree: new(atomic.Pointer[wire.Tree])}
}

func MetricsTopic(service string) string { return wire.MetricsTopic(service) }

func CurrentAppTopic(service string) string { return wire.CurrentAppTopic(service) }

func AppPathTopic(service, app string) string { return wire.AppPathTopic(service, app) }

func (t Topics) Decode(topic string, payload []byte) boundary.InputBody {
	if path, ok := t.ParseCanvasAnswer(topic); ok {
		if tree := t.tree.Load(); tree != nil {
			node, found := tree.Node(path)
			if !found {
				return nil
			}
			path = node.ID
		}
		var answer wire.CanvasAnswer
		if err := json.Unmarshal(payload, &answer); err != nil {
			slog.Error("Malformed broker payload", "topic", topic, "error", err)
			return nil
		}
		return boundary.Received{App: t.app, Event: boundary.CanvasAnswered{Path: path, Answer: boundary.CanvasAnswer(answer)}}
	}
	if class, ok := t.ParseDevicesTopic(topic); ok {
		return devicesChanged(topic, class, payload)
	}
	event := t.event(topic, payload)
	if event == nil {
		return nil
	}
	return boundary.Received{App: t.app, Ref: topic, Event: event}
}

// devicesChanged reads an RDM list; an empty payload is a class with no device.
func devicesChanged(topic string, class string, payload []byte) boundary.InputBody {
	changed := boundary.DevicesChanged{Class: class}
	if len(payload) == 0 {
		return changed
	}
	entries, ok := decode[[]wire.DeviceEntry](topic, payload)
	if !ok {
		return nil
	}
	for _, e := range entries {
		changed.Devices = append(changed.Devices, boundary.RemoteDevice{ID: e.ID, SupportedTypes: e.SupportedTypes,
			ScreenSize: e.ScreenSize, ScreenGraphicSize: e.ScreenGraphicSize})
	}
	return changed
}

func decode[T any](topic string, payload []byte) (T, bool) {
	var message T
	if err := json.Unmarshal(payload, &message); err != nil {
		slog.Error("Malformed broker payload", "topic", topic, "error", err)
		return message, false
	}
	return message, true
}

func (t Topics) event(topic string, payload []byte) boundary.InputBody {
	switch topic {
	case t.KeyEventTopic():
		return keyReport(topic, payload)
	case t.EditTopic():
		var edit wire.Edit
		if err := json.Unmarshal(payload, &edit); err != nil {
			var named struct{ ID, Command any }
			_ = json.Unmarshal(payload, &named)
			id, _ := named.ID.(string)
			command, _ := named.Command.(string)
			return boundary.MalformedEdit{ID: id, Command: command, Reason: fmt.Sprintf("not an editing command: %v", err)}
		}
		return editOf(edit)
	}
	if id, ok := t.ParseDisplayTopic(topic); ok {
		if len(payload) == 0 {
			return boundary.DisplayLeft{ID: id}
		}
		record, ok := decode[wire.DisplayRecord](topic, payload)
		if !ok {
			return nil
		}
		return boundary.DisplayPresent{ID: id, Screen: boundary.Screen(record.Screen)}
	}
	if class, ok := t.ParseRecognitionTopic(topic); ok {
		recognition, ok := decode[wire.EventNotification](topic, payload)
		if !ok {
			return nil
		}
		transition, ok := recognitionTransitions[recognition.Transition]
		if !ok {
			slog.Warn("Recognition dropped: a Recognition only starts or stops", "topic", topic, "transition", recognition.Transition)
			return nil
		}
		return boundary.Recognition{Class: class, Key: recognition.Key, Transition: transition}
	}
	return t.report(topic, payload)
}

var recognitionTransitions = map[string]string{wire.TransitionStarts: boundary.TransitionStarts, wire.TransitionStops: boundary.TransitionStops}

var keyTypes = map[string]string{wire.TransitionStarts: boundary.KeyPress, wire.TransitionStops: boundary.KeyRelease}

func keyReport(topic string, payload []byte) boundary.InputBody {
	key, ok := decode[wire.EventNotification](topic, payload)
	if !ok {
		return nil
	}
	keyType, ok := keyTypes[key.Transition]
	if !ok {
		slog.Warn("Key report dropped: a key only starts or stops", "topic", topic, "transition", key.Transition)
		return nil
	}
	return boundary.KeyReport{Key: key.Key, Type: keyType}
}

// reportedStates is the state each reported transition leaves the event in (A.3.9 Table A.22).
var reportedStates = map[string]string{
	wire.TransitionStarts:  boundary.StateOccurring,
	wire.TransitionStops:   boundary.StateSleeping,
	wire.TransitionPauses:  boundary.StatePaused,
	wire.TransitionResumes: boundary.StateOccurring,
	wire.TransitionAborts:  boundary.StateSleeping,
}

func (t Topics) report(topic string, payload []byte) boundary.InputBody {
	tree := t.tree.Load()
	if tree == nil {
		slog.Debug("Report dropped: no node list is published", "topic", topic)
		return nil
	}
	parts, ok := t.Parse(topic, *tree)
	if !ok || parts.Event == wire.SelectionEvent || (parts.Leaf != wire.LeafEventNotification && parts.Leaf != wire.LeafDisplayNotification) {
		slog.Warn("Report dropped: its topic names no event of the published node list", "topic", topic)
		return nil
	}
	node, _ := tree.Node(parts.Node)
	event := boundary.AutonomousEvent{ComponentPath: node.ID, InterfaceID: parts.Interface, EventClass: parts.Event}
	if parts.Leaf == wire.LeafDisplayNotification {
		timing, ok := decode[wire.DisplayNotification](topic, payload)
		if !ok {
			return nil
		}
		return boundary.DisplayTiming{Event: event, Report: boundary.DisplayReport(timing)}
	}
	notification, ok := decode[wire.EventNotification](topic, payload)
	if !ok {
		return nil
	}
	if notification.Device != node.DeviceID {
		slog.Warn("Report dropped: it comes from another device than the node's", "topic", topic, "device", notification.Device)
		return nil
	}
	state, ok := reportedStates[notification.Transition]
	if !ok {
		slog.Warn("Report dropped: no such transition", "topic", topic, "transition", notification.Transition)
		return nil
	}
	return boundary.PlayerReport{Event: event, Report: boundary.Report{State: state, Transition: notification.Transition}}
}

// DecodeStoredEdit gives the edit of a document that is not presented.
func DecodeStoredEdit(payload []byte) (boundary.Edit, error) {
	var stored wire.StoredEdit
	if err := json.Unmarshal(payload, &stored); err != nil {
		return boundary.Edit{}, err
	}
	return editOf(stored.Edit), nil
}

func editOf(e wire.Edit) boundary.Edit {
	edit := boundary.Edit{
		Command: e.Command, ID: e.ID, Scope: e.Scope, BaseID: e.BaseID, DocumentID: e.DocumentID, InterfaceID: e.InterfaceID, StartTime: boundary.Scalar(e.StartTime),
		NodeID: e.NodeID, CompositeID: e.CompositeID, PropertyID: e.PropertyID, Value: boundary.Scalar(e.Value), LinkID: e.LinkID,
		XMLNode: e.XMLNode, XMLInterface: e.XMLInterface, XMLLink: e.XMLLink, URIList: e.URIList,
	}
	if e.Time != nil {
		edit.Time = &boundary.EditTime{Seconds: boundary.Seconds(e.Time.Seconds), Instant: e.Time.Instant}
	}
	return edit
}

type Publication struct {
	Topic   string
	Payload []byte
	Retain  bool
	QoS     byte
}

func (t Topics) Encode(message boundary.Message) (Publication, error) {
	var topic string
	var payload any
	retain, qos := false, byte(1)
	switch m := message.(type) {
	case boundary.CanvasDrawing:
		topic = t.CanvasTopic(m.Path)
		if m.Batch != nil {
			payload = wire.CanvasBatch{Width: m.Batch.Width, Height: m.Batch.Height, Ops: canvasOps(m.Batch.Ops), Applied: m.Batch.Applied}
		}
	case boundary.CanvasRequest:
		topic = t.CanvasReadTopic(m.Path)
		payload = wire.CanvasRead{ID: m.Read.ID, Width: m.Read.Width, Height: m.Read.Height, Ops: canvasOps(m.Read.Ops),
			Canvas: m.Read.Canvas, Op: m.Read.Op, Args: m.Read.Args}
	case boundary.EditResult:
		topic, payload = t.EditResultTopic(), editResultOf(m)
	case boundary.Retained:
		topic, retain = t.retainedTopic(m.At), true
		if m.Value != nil {
			payload = wireValue(m.Value)
		}
	case boundary.PlayerAction:
		topic = t.Of(wire.NodeTopic{Node: m.At.Path, Interface: m.At.Interface, Event: m.At.Event, Leaf: wire.LeafActionNotification})
		payload = wire.Action{Action: m.Action, From: m.From, Freeze: m.Freeze}
	default:
		return Publication{}, fmt.Errorf("unsupported broker output %T", message)
	}
	var data []byte
	if payload != nil {
		var err error
		data, err = json.Marshal(payload)
		if err != nil {
			return Publication{}, fmt.Errorf("encode %s: %w", topic, err)
		}
	}
	return Publication{Topic: topic, Payload: data, Retain: retain, QoS: qos}, nil
}

var leaves = map[boundary.Leaf]string{
	boundary.LeafInterfaces:  wire.LeafInterfaces,
	boundary.LeafValue:       wire.LeafValue,
	boundary.LeafPrepared:    wire.LeafPrepared,
	boundary.LeafState:       wire.LeafState,
	boundary.LeafOccurrences: wire.LeafOccurrences,
	boundary.LeafUser:        wire.LeafUser,
	boundary.LeafFocus:       wire.LeafFocus,
}

func (t Topics) retainedTopic(at boundary.Projected) string {
	parts := wire.NodeTopic{Node: at.Path, Interface: at.Interface, Event: at.Event, Key: at.Key, Leaf: leaves[at.Leaf]}
	switch at.Leaf {
	case boundary.LeafNodes:
		return t.NodesTopic()
	case boundary.LeafHead:
		return t.HeadTopic()
	case boundary.LeafValue:
		parts.Event = wire.AttributionEvent
	case boundary.LeafPrepared:
		parts.Event = wire.PreparationEvent
	}
	return t.Of(parts)
}

// follow keeps the published node and interface lists beside the parser used on the broker's goroutine.
func (t Topics) follow(r boundary.Retained) {
	switch r.At.Leaf {
	case boundary.LeafNodes:
		nodes, ok := r.Value.([]boundary.NodeEntry)
		if !ok {
			t.tree.Store(nil)
			return
		}
		var tree wire.Tree
		if previous := t.tree.Load(); previous != nil {
			tree = previous.WithNodes(nodeEntries(nodes))
		} else {
			tree = wire.NewTree(nodeEntries(nodes))
		}
		t.tree.Store(&tree)
	case boundary.LeafInterfaces:
		if previous := t.tree.Load(); previous != nil {
			var interfaces []wire.InterfaceEntry
			if r.Value != nil {
				interfaces, _ = wireValue(r.Value).([]wire.InterfaceEntry)
			}
			tree := previous.WithInterfaces(r.At.Path, interfaces)
			t.tree.Store(&tree)
		}
	}
}

func nodeEntries(v []boundary.NodeEntry) []wire.NodeEntry {
	nodes := make([]wire.NodeEntry, len(v))
	for i, n := range v {
		nodes[i] = wire.NodeEntry{ID: n.Path, Type: n.Type, MIME: n.MIME, Src: n.Src, Device: n.Device, DeviceID: n.DeviceID}
	}
	return nodes
}

func wireValue(v any) any {
	switch v := v.(type) {
	case []boundary.NodeEntry:
		return nodeEntries(v)
	case boundary.Length:
		return wire.Length(v)
	case boundary.Change:
		return wire.Change{From: wireValue(v.From), To: wireValue(v.To), StartedAt: v.StartedAt.UnixMilli(), Duration: float64(v.Duration), Steps: v.Steps}
	case []boundary.InterfaceEntry:
		list := make([]wire.InterfaceEntry, len(v))
		for i, e := range v {
			list[i] = wire.InterfaceEntry{ID: e.ID, Kind: e.Kind}
		}
		return list
	case []boundary.FontFace:
		fonts := make([]wire.FontFace, len(v))
		for i, f := range v {
			fonts[i] = wire.FontFace(f)
		}
		return wire.Head{Fonts: fonts}
	}
	return v
}

func canvasOps(ops []boundary.CanvasOp) []wire.CanvasOp {
	list := make([]wire.CanvasOp, len(ops))
	for i, op := range ops {
		list[i] = wire.CanvasOp(op)
	}
	return list
}

func editResultOf(r boundary.EditResult) wire.EditResult {
	result := wire.EditResult{ID: r.ID, Scope: r.Scope, Command: r.Command, Outcome: r.Outcome, Reason: r.Reason, At: r.At,
		ParentID: r.ParentID, ElementID: r.ElementID, Document: r.Document}
	if r.Voided != nil {
		result.Voided = &wire.Voided{Links: r.Voided.Links, Ports: r.Voided.Ports, BindRules: r.Voided.BindRules, DefaultComponents: r.Voided.DefaultComponents, Mappings: r.Voided.Mappings}
	}
	return result
}

func metricOf(m boundary.Metric) any {
	switch m := m.(type) {
	case boundary.ReactionMetric:
		ref := m.Ref
		if timer, ok := ref.(*boundary.TimerRef); ok && timer != nil {
			ref = wire.TimerRef(*timer)
		}
		return wire.ReactionMetric{App: m.App, Kind: m.Kind, Ref: ref, Now: m.Now, StartedAt: m.StartedAt, SteppedAt: m.SteppedAt,
			EndedAt: m.EndedAt, Messages: m.Messages, Work: wire.Work(m.Work), Diagnostics: metricDiagnostics(m.Diagnostics)}
	case boundary.LoadMetric:
		return wire.LoadMetric(m)
	}
	return m
}

func metricDiagnostics(d *boundary.MetricDiagnostics) *wire.MetricDiagnostics {
	if d == nil {
		return nil
	}
	diagnostics := &wire.MetricDiagnostics{Debug: d.Debug}
	for _, w := range d.Warn {
		diagnostics.Warn = append(diagnostics.Warn, wire.MetricDiagnostic{Code: w.Code, Severity: w.Severity, Norm: w.Norm,
			Subject: w.Subject, Source: w.Source, Message: w.Message, Rule: string(w.Rule)})
	}
	return diagnostics
}

// publishRank is the Wire contract's publish order: nodes and interfaces, values, prepared, states and focus flags, then actions.
func publishRank(m boundary.Message) int {
	switch m := m.(type) {
	case boundary.Retained:
		return int(m.At.Leaf)
	case boundary.PlayerAction:
		return int(boundary.LeafFocus) + 1
	}
	return int(boundary.LeafFocus) + 2
}

func (t Topics) canvasPath(path string) string {
	if tree := t.tree.Load(); tree != nil {
		return tree.Path(path)
	}
	return path
}

func (t Topics) CanvasTopic(path string) string { return t.Topics.CanvasTopic(t.canvasPath(path)) }
func (t Topics) CanvasReadTopic(path string) string {
	return t.Topics.CanvasReadTopic(t.canvasPath(path))
}
func (t Topics) CanvasAnswerTopic(path string) string {
	return t.Topics.CanvasAnswerTopic(t.canvasPath(path))
}
