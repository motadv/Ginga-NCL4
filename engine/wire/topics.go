package wire

import (
	"fmt"
	"slices"
	"strings"
)

const RetainNotification = false

const (
	devicesSegment = "devices"
	effectsSegment = "effects"
)

const (
	PresentationEvent = "presentationEvent"
	AttributionEvent  = "attributionEvent"
	PreparationEvent  = "preparationEvent"

	HandPoseRecognitionEvent = "handPoseRecognitionEvent"

	KeyEvent   = "keyEvent"
	FocusState = "focus"

	ActionNotification = "actionNotification"
)

var recognitionEventClasses = []string{HandPoseRecognitionEvent}

// ReportDepth caps the levels below {doc} of a report the Engine hears, leaf included, as MQTT has no wildcard for "any depth ending in".
const ReportDepth = 16

// shallowestReport is a body's own report: its id, the event and the leaf.
const shallowestReport = 3

type Topics struct {
	serviceID        string
	prefix           string
	multimodalPrefix string
	display          string
}

func NewTopics(serviceID, appID string) Topics {
	return Topics{
		serviceID:        serviceID,
		prefix:           fmt.Sprintf("aop/%s/%s/doc", serviceID, appID),
		multimodalPrefix: fmt.Sprintf("aop/%s/multimodal", serviceID),
		display:          fmt.Sprintf("aop/%s/display", serviceID),
	}
}

func CurrentAppTopic(serviceID string) string {
	return fmt.Sprintf("aop/%s/currentApp", serviceID)
}

func AppPathTopic(serviceID, appID string) string {
	return fmt.Sprintf("aop/%s/%s/path", serviceID, appID)
}

func MetricsTopic(serviceID string) string {
	return fmt.Sprintf("aop/%s/metrics", serviceID)
}

func (t Topics) ServiceID() string { return t.serviceID }

func (t Topics) Prefix() string {
	return t.prefix
}

func (t Topics) NodesTopic() string {
	return t.prefix + "/nodes"
}

func (t Topics) MultimodalPrefix() string {
	return t.multimodalPrefix
}

// ReportPatterns hear eventNotification and displayNotification at each depth, as {doc}/# would echo the whole projection back.
func (t Topics) ReportPatterns() []string {
	var patterns []string
	for _, leaf := range []string{LeafEventNotification, LeafDisplayNotification} {
		for depth := shallowestReport; depth <= ReportDepth; depth++ {
			patterns = append(patterns, t.prefix+strings.Repeat("/+", depth-1)+"/"+leaf)
		}
	}
	return patterns
}

func (t Topics) KeyEventTopic() string {
	return fmt.Sprintf("%s/%s/%s", t.prefix, KeyEvent, LeafEventNotification)
}

func (t Topics) DisplayTopic(id string) string { return t.display + "/" + id }

func (t Topics) DisplayPattern() string { return t.display + "/+" }

func (t Topics) ParseDisplayTopic(topic string) (id string, ok bool) {
	id, found := strings.CutPrefix(topic, t.display+"/")
	if !found || id == "" || strings.Contains(id, "/") {
		return "", false
	}
	return id, true
}

func (t Topics) InboundPatterns() []string {
	return slices.Concat(t.ReportPatterns(), []string{t.KeyEventTopic(), t.DisplayPattern(), t.EditTopic(), t.DevicesPattern()},
		t.CanvasAnswerPatterns(), t.MultimodalPatterns())
}

// DevicesTopic carries the RDM's list of one device class (A.3.20.3).
func (t Topics) DevicesTopic(class string) string {
	return t.prefix + "/" + devicesSegment + "/" + class
}

// EffectsTopic carries the instructions for the document's effect elements to the Sensory Effect Renderer
// (A.4.8.1 p.190).
func (t Topics) EffectsTopic() string { return t.prefix + "/" + effectsSegment }

func (t Topics) DevicesPattern() string { return t.DevicesTopic("+") }

func (t Topics) ParseDevicesTopic(topic string) (class string, ok bool) {
	class, found := strings.CutPrefix(topic, t.prefix+"/"+devicesSegment+"/")
	if !found || class == "" || strings.Contains(class, "/") {
		return "", false
	}
	return class, true
}

func (t Topics) RecognitionTopic(class string) string {
	return fmt.Sprintf("%s/%s/%s", t.multimodalPrefix, class, LeafEventNotification)
}

func (t Topics) MultimodalPatterns() []string {
	patterns := make([]string, 0, len(recognitionEventClasses))
	for _, class := range recognitionEventClasses {
		patterns = append(patterns, t.RecognitionTopic(class))
	}
	return patterns
}

func (t Topics) ParseRecognitionTopic(topic string) (class string, ok bool) {
	suffix, found := strings.CutPrefix(topic, t.multimodalPrefix+"/")
	if !found {
		return "", false
	}
	parts := strings.Split(suffix, "/")
	if len(parts) != 2 || parts[1] != LeafEventNotification || !slices.Contains(recognitionEventClasses, parts[0]) {
		return "", false
	}
	return parts[0], true
}

const CanvasSegment = "canvas"

func (t Topics) CanvasTopic(path string) string {
	return fmt.Sprintf("%s/%s/%s", t.prefix, path, CanvasSegment)
}

func (t Topics) CanvasReadTopic(path string) string { return t.CanvasTopic(path) + "/read" }

func (t Topics) CanvasAnswerTopic(path string) string { return t.CanvasTopic(path) + "/answer" }

func (t Topics) CanvasAnswerPatterns() []string {
	var patterns []string
	for depth := 1; depth <= ReportDepth-2; depth++ {
		patterns = append(patterns, t.CanvasAnswerTopic(strings.TrimPrefix(strings.Repeat("/+", depth), "/")))
	}
	return patterns
}

func (t Topics) IsCanvasAnswer(topic string) bool {
	_, ok := t.ParseCanvasAnswer(topic)
	return ok
}

func (t Topics) ParseCanvasAnswer(topic string) (string, bool) {
	suffix, found := strings.CutPrefix(topic, t.prefix+"/")
	path, answer := strings.CutSuffix(suffix, "/"+CanvasSegment+"/answer")
	if !found || !answer || path == "" || strings.Contains(path, "%2F") {
		return "", false
	}
	for _, level := range strings.Split(path, "/") {
		if level == "" {
			return "", false
		}
	}
	return path, true
}

func (t Topics) HeadTopic() string { return t.prefix + "/" + LeafHead }
