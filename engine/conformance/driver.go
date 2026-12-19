package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/shell"
	"ncl4/engine/shell/bundle"
)

type KernelDriver struct {
	// Unverified skips the check of each Kernel call against the contract, for Benchmarks that time the calls.
	Unverified bool
	Scripts    func(boundary.AppID, time.Time, func(string) ([]byte, error), func(boundary.ScriptPosted)) ScriptHost
}

type ScriptHost interface {
	Assess(boundary.ScriptAssessment) (string, bool)
	Carry([]boundary.ScriptInstruction)
	Settle()
	NextDue() time.Time
	StepTo(time.Time)
	ExpireNext()
}

var epoch = time.UnixMilli(1_700_000_000_000)

func (d KernelDriver) Open(c Case) (Session, error) {
	result, err := bundle.LoadApp(c.folder, c.Files, "")
	if err != nil {
		return nil, err
	}
	app := result.TakeLoaded()
	id := boundary.AppID{Service: "conformance", ID: "app"}
	s := &steppedSession{unverified: d.Unverified, now: epoch, retained: newProjection(), started: map[string]bool{}, prepareScripts: result.PrepareScripts}
	app.App, app.Epoch, app.ExpectPlayer = id, epoch, c.Player
	if d.Scripts != nil {
		s.scripts = d.Scripts(id, epoch, result.Read, s.post)
		app.Assessment = s.scripts.Assess
	}
	state, err := kernel.Open(app)
	if err != nil {
		return nil, err
	}
	s.state = state
	return s, nil
}

type steppedSession struct {
	unverified     bool
	prepareScripts func(boundary.InputBody) boundary.InputBody
	state          kernel.State
	scripts        ScriptHost
	mu             sync.Mutex
	posts          []boundary.ScriptPosted
	now            time.Time
	focus          map[string]any
	retained       *projection
	// started holds the objects a start went to and no end followed, the only ones Presentation control sent a set to.
	started     map[string]bool
	editResults []map[string]any
	violations  []error
	diagnostics []map[string]any
}

func (s *steppedSession) Fork() (Session, error) {
	// The script host runs outside the Kernel, so a fork could not step it apart from the session it came from.
	if s.scripts != nil {
		return nil, errors.New("a session running NCLua scripts cannot fork: its script host is not State")
	}
	return &steppedSession{
		unverified:     s.unverified,
		prepareScripts: s.prepareScripts,
		state:          s.state,
		now:            s.now,
		// Step replaces the focus, edit results and diagnostics rather than changing them, so a fork can share them.
		focus:       s.focus,
		retained:    s.retained.clone(),
		started:     maps.Clone(s.started),
		editResults: s.editResults,
		violations:  slices.Clone(s.violations),
		diagnostics: s.diagnostics,
	}, nil
}

func (s *steppedSession) Step(at float64, in Input) (map[string]any, error) {
	var sent []boundary.Message
	s.diagnostics = nil
	target := epoch.Add(time.Duration(math.Round(at * float64(time.Second))))
	if err := s.advance(target, &sent); err != nil {
		return nil, err
	}
	body, err := bodyOf(in, s.retained.occurrence)
	if err != nil {
		return nil, err
	}
	if err := s.handle(body, &sent); err != nil {
		return nil, err
	}
	if err := s.settle(&sent); err != nil {
		return nil, err
	}
	if err := errors.Join(s.violations...); err != nil {
		s.violations = nil
		return nil, err
	}
	s.editResults = nil
	for _, output := range sent {
		if result, ok := output.(boundary.EditResult); ok {
			var observed map[string]any
			if err := mapOf(result, &observed); err != nil {
				return nil, err
			}
			s.editResults = append(s.editResults, observed)
		}
	}
	outputs := s.netOutputs(sent)
	s.focus = s.focusNow()
	return outputs, nil
}

func mapOf(value any, dst *map[string]any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, dst)
}

func (s *steppedSession) handle(body boundary.InputBody, sent *[]boundary.Message) error {
	var out boundary.Output
	if body == nil {
		out = s.call(func(st kernel.State) (kernel.State, boundary.Output) { return kernel.AdvanceTo(st, s.now) })
	} else {
		body = s.prepareScripts(shell.CheckEdit(body))
		out = s.call(func(st kernel.State) (kernel.State, boundary.Output) {
			return kernel.Handle(st, boundary.Input{At: s.now, Body: body})
		})
	}
	s.carry(out, sent)
	return out.Err
}

func (s *steppedSession) carry(out boundary.Output, sent *[]boundary.Message) {
	for _, b := range out.Batches {
		*sent = append(*sent, b.Messages...)
		if s.scripts != nil {
			s.scripts.Carry(b.Scripts)
		}
		if b.Reaction != nil {
			for _, d := range b.Reaction.Diagnostics {
				s.diagnostics = append(s.diagnostics, observedDiagnostic(d))
			}
		}
	}
}

func (s *steppedSession) post(post boundary.ScriptPosted) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.posts = append(s.posts, post)
}

func (s *steppedSession) moveTime(at time.Time) {
	if at.Before(s.now) {
		return
	}
	s.now = at
	if s.scripts != nil {
		s.scripts.StepTo(at)
	}
}

func (s *steppedSession) advance(target time.Time, sent *[]boundary.Message) error {
	for {
		due, _ := s.nextDue()
		if due.IsZero() || due.After(target) {
			s.moveTime(target)
			return nil
		}
		s.moveTime(due)
		if err := s.settle(sent); err != nil {
			return err
		}
	}
}

func (s *steppedSession) nextDue() (at time.Time, script bool) {
	at = s.state.NextDue()
	if s.scripts != nil {
		if timer := s.scripts.NextDue(); !timer.IsZero() && (at.IsZero() || timer.Before(at)) {
			return timer, true
		}
	}
	return at, false
}

func bodyOf(in Input, occurrence func(path string) int) (boundary.InputBody, error) {
	act := func(action boundary.Action, path string) boundary.InputBody {
		return boundary.Act{Action: action, Path: path, Interface: in.Interface, Value: in.Value}
	}
	switch {
	case in.Run:
		return boundary.Run{}, nil
	case in.Start != "":
		return act(boundary.Start, in.Start), nil
	case in.Stop != "":
		return act(boundary.Stop, in.Stop), nil
	case in.Pause != "":
		return act(boundary.Pause, in.Pause), nil
	case in.Resume != "":
		return act(boundary.Resume, in.Resume), nil
	case in.Abort != "":
		return act(boundary.Abort, in.Abort), nil
	case in.Set != "":
		return act(boundary.Set, in.Set), nil
	case in.Report != "":
		event := in.Event
		if event == "" {
			event = "presentation"
		}
		state, ok := reportStates[in.State]
		if !ok {
			return nil, fmt.Errorf("report state %q is none of occurring, paused or sleeping", in.State)
		}
		return boundary.PlayerReport{
			Event:  boundary.AutonomousEvent{ComponentPath: in.Report, InterfaceID: in.Interface, EventClass: event + "Event"},
			Report: boundary.Report{State: state, Transition: in.Transition},
		}, nil
	case in.Key != "":
		return boundary.KeyReport{Key: in.Key, Type: in.Type}, nil
	case in.Recognize != nil:
		if in.Recognize.Modality != "handPose" || in.Recognize.Key == "" {
			return nil, fmt.Errorf("recognize needs a modality such as handPose and a non-empty key")
		}
		return boundary.Recognition{Class: boundary.HandPoseRecognitionEvent, Key: in.Recognize.Key, Transition: boundary.TransitionStarts}, nil
	case in.Shown != "":
		return boundary.DisplayTiming{
			Event:  boundary.AutonomousEvent{ComponentPath: in.Shown, EventClass: boundary.PresentationEvent},
			Report: boundary.DisplayReport{Report: boundary.DisplayBegan, Occurrence: occurrence(in.Shown)},
		}, nil
	case in.Display != "":
		return boundary.DisplayPresent{ID: in.Display, Screen: boundary.Screen{Width: in.Width, Height: in.Height}}, nil
	case in.Devices != nil:
		devices := make([]boundary.RemoteDevice, 0, len(in.Devices.Devices))
		for _, id := range in.Devices.Devices {
			devices = append(devices, boundary.RemoteDevice{ID: id, SupportedTypes: in.Devices.Types[id], ScreenSize: in.Devices.ScreenSizes[id]})
		}
		return boundary.DevicesChanged{Class: in.Devices.Class, Devices: devices}, nil
	case in.Users != nil:
		return boundary.UsersChanged{Users: in.Users}, nil
	case in.Edit != nil:
		var edit boundary.Edit
		if err := json.Unmarshal(in.Edit, &edit); err != nil {
			var named struct{ ID, Command any }
			_ = json.Unmarshal(in.Edit, &named)
			id, _ := named.ID.(string)
			command, _ := named.Command.(string)
			return boundary.MalformedEdit{ID: id, Command: command, Reason: fmt.Sprintf("not an editing command: %v", err)}, nil
		}
		return edit, nil
	case in.Leave != "":
		return boundary.DisplayLeft{ID: in.Leave}, nil
	}
	return nil, nil
}

var reportStates = map[string]string{
	"occurring": boundary.StateOccurring,
	"paused":    boundary.StatePaused,
	"sleeping":  boundary.StateSleeping,
}

func (s *steppedSession) settle(sent *[]boundary.Message) error {
	for range 100 {
		if s.scripts != nil {
			s.scripts.Settle()
		}
		if due, script := s.nextDue(); !due.IsZero() && !due.After(s.now) {
			if script {
				s.scripts.ExpireNext()
			} else {
				s.carry(s.call(kernel.ExpireNext), sent)
			}
			continue
		}
		s.mu.Lock()
		posts := s.posts
		s.posts = nil
		s.mu.Unlock()
		if len(posts) == 0 {
			return nil
		}
		for _, post := range posts {
			if err := s.handle(post, sent); err != nil {
				return err
			}
		}
	}
	return errors.New("the follow-ups never settle")
}

// netOutputs reads the step's actions and retained changes back into the cases' net output per object.
func (s *steppedSession) netOutputs(sent []boundary.Message) map[string]any {
	net := map[string]map[string]any{}
	// A presentation ended before any start went out leaves only the preparation's resource (#533).
	transient := map[string]bool{}
	for _, m := range sent {
		if r, ok := m.(boundary.Retained); ok && r.At.Leaf == boundary.LeafState && r.At.Event == boundary.PresentationEvent && r.At.Interface == "" && r.Value == "sleeping" && !s.started[r.At.Path] {
			transient[r.At.Path] = true
		}
	}

	of := func(wirePath string) map[string]any {
		path := s.retained.compositionPath(wirePath)
		if net[path] == nil {
			net[path] = map[string]any{}
		}
		return net[path]
	}
	for _, output := range sent {
		switch msg := output.(type) {
		case boundary.Retained:
			wasPrepared := s.retained.topics[msg.At] == true
			s.retained.set(msg.At, msg.Value)
			switch {
			case msg.At.Leaf == boundary.LeafPrepared && msg.Value == false && (wasPrepared || !s.retained.knows(msg.At)):
				of(msg.At.Path)["preparation"] = "discard"
			case msg.At.Leaf == boundary.LeafValue && msg.At.Interface == "currentTime":
				of(msg.At.Path)["seek"] = msg.Value
			case msg.At.Leaf == boundary.LeafValue && s.rendered(msg.At.Path) && s.started[msg.At.Path]:
				out := of(msg.At.Path)
				properties, _ := out["properties"].(map[string]any)
				if properties == nil {
					properties = map[string]any{}
				}
				properties[msg.At.Interface] = observedValue(msg.Value)
				out["properties"] = properties
			}
		case boundary.PlayerAction:
			out := of(msg.At.Path)
			switch {
			case msg.At.Event == boundary.PreparationEvent && msg.Action == boundary.ActStart:
				out["preparation"] = "prepare"
				s.recordMedia(out, msg.At)
				if transient[msg.At.Path] {
					delete(out, "properties")
				}
			case msg.At.Event == boundary.PreparationEvent:
				out["preparation"] = msg.Action
			case msg.Action == boundary.ActStart:
				if s.started[msg.At.Path] && out["action"] == nil {
					foldAction(out, "stop")
				}
				s.started[msg.At.Path] = true
				foldAction(out, "start")
				s.recordMedia(out, msg.At)
			case msg.Freeze:
				delete(s.started, msg.At.Path)
				foldAction(out, "freeze")
			default:
				if msg.Action == boundary.ActStop || msg.Action == boundary.ActAbort {
					delete(s.started, msg.At.Path)
				}
				foldAction(out, msg.Action)
			}
		}
	}
	outputs := map[string]any{}
	for path, out := range net {
		if len(out) > 0 {
			outputs[path] = out
		}
	}
	return outputs
}

func (s *steppedSession) rendered(wirePath string) bool {
	n := s.retained.node(wirePath)
	return n.Type == "media" && n.MIME != "application/x-ginga-settings"
}

func (s *steppedSession) recordMedia(out map[string]any, at boundary.Projected) {
	n := s.retained.node(at.Path)
	out["src"], out["mime"] = n.Src, n.MIME
	if at.Interface != "" {
		out["anchor"] = at.Interface
	}
	out["properties"] = s.retained.values(at.Path)
}

func (s *steppedSession) focusNow() map[string]any {
	for at, flag := range s.retained.focused {
		values := s.retained.values(at.Path)
		focus := map[string]any{"path": s.retained.compositionPath(at.Path), "state": flag,
			"borderColor": values["focusBorderColor"], "borderWidth": values["focusBorderWidth"],
			"borderTransparency": values["focusBorderTransparency"]}
		if src, ok := values["focusSrc"]; ok {
			focus["src"] = src
		}
		if src, ok := values["focusSelSrc"]; ok && flag == boundary.FocusSelected {
			focus["src"], focus["borderColor"] = src, values["selBorderColor"]
		} else if flag == boundary.FocusSelected {
			focus["borderColor"] = values["selBorderColor"]
		}
		return focus
	}
	return nil
}

func foldAction(out map[string]any, action string) {
	last, _ := out["action"].(string)
	ends := func(a string) bool { return a == "stop" || a == "abort" || a == "freeze" }
	switch {
	case action == "start" && ends(last):
		out["action"] = "restart"
	case ends(action) && last == "start":
		for _, sent := range []string{"action", "src", "mime", "anchor", "properties"} {
			delete(out, sent)
		}
	case action == "resume" && last == "pause",
		action == "pause" && last == "resume":
		delete(out, "action")
	default:
		out["action"] = action
	}
}

func observedValue(v any) any {
	switch v := v.(type) {
	case boundary.Length:
		return lengthString(v)
	case boundary.Change:
		change := map[string]any{"from": observedValue(v.From), "to": observedValue(v.To),
			"startedAt": v.StartedAt.Sub(epoch).Seconds(), "duration": float64(v.Duration)}
		if v.Steps != nil {
			steps := make([]any, len(v.Steps))
			for i, step := range v.Steps {
				steps[i] = step
			}
			change["steps"] = steps
		}
		return change
	case int:
		return float64(v)
	case []string:
		list := make([]any, len(v))
		for i, s := range v {
			list[i] = s
		}
		return list
	}
	return v
}

func lengthString(l boundary.Length) string {
	round := func(f float64) string {
		return strconv.FormatFloat(math.Round(f*1e9)/1e9, 'f', -1, 64)
	}
	switch {
	case l.Fraction == 0 && l.Px == 0:
		return "0"
	case l.Px == 0:
		return round(l.Fraction*100) + "%"
	case l.Fraction == 0:
		return round(l.Px) + "px"
	case l.Px > 0:
		return round(l.Fraction*100) + "%+" + round(l.Px) + "px"
	}
	return round(l.Fraction*100) + "%" + round(l.Px) + "px"
}

func (s *steppedSession) State(path string, e Event) string {
	return s.state.EventState(path, kernel.Event{Interface: e.Interface, Type: e.Type, Key: e.Key})
}

func (s *steppedSession) Occurrences(path string, e Event) int {
	return s.state.Occurrences(path, kernel.Event{Interface: e.Interface, Type: e.Type, Key: e.Key})
}

func (s *steppedSession) Property(path, name string) string {
	return s.state.Property(path, name)
}

func (s *steppedSession) Focus() map[string]any { return s.focus }

func (s *steppedSession) Nodes() any { return s.retained.nodes() }

func (s *steppedSession) StepDiagnostics() []map[string]any { return s.diagnostics }

func observedDiagnostic(d diagnostic.Diagnostic) map[string]any {
	path, iface := d.Subject, ""
	if i := strings.LastIndex(d.Subject, "."); i >= 0 {
		path, iface = d.Subject[:i], d.Subject[i+1:]
	}
	return map[string]any{
		"code": d.Code.String(), "severity": d.Severity.String(), "norm": d.Norm,
		"subject": d.Subject, "path": path, "interface": iface, "source": d.Source, "message": d.Message, "rule": string(d.Rule),
	}
}

func (s *steppedSession) StepEditResults() []map[string]any { return s.editResults }

func (s *steppedSession) Close() {
	var sent []boundary.Message
	_ = s.handle(boundary.Clear{}, &sent)
}
