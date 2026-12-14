package wire

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func TestEditTopicsShape(t *testing.T) {
	topics := NewTopics("svc", "app")
	if got, want := topics.EditTopic(), "aop/svc/app/doc/edit"; got != want {
		t.Errorf("EditTopic = %q, want %q", got, want)
	}
	if got, want := topics.EditResultTopic(), "aop/svc/app/doc/edit/result"; got != want {
		t.Errorf("EditResultTopic = %q, want %q", got, want)
	}
	inbound := topics.InboundPatterns()
	if !slices.Contains(inbound, topics.EditTopic()) || slices.Contains(inbound, topics.EditResultTopic()) {
		t.Errorf("InboundPatterns() = %q, want the edit topic and not its result", inbound)
	}
	for _, topic := range []string{topics.EditTopic(), topics.EditResultTopic()} {
		if class, ok := topics.ParseRecognitionTopic(topic); ok {
			t.Errorf("ParseRecognitionTopic(%q) accepted an edit topic, decoding to %q", topic, class)
		}
	}
}

func TestEditDecodesTheD56Table(t *testing.T) {
	for _, tc := range []struct {
		name, payload string
		want          Edit
	}{
		{"setPropertyValue", `{"command":"setPropertyValue","id":"7","nodeId":"m","propertyId":"top","value":"10%"}`,
			Edit{Command: CommandSetPropertyValue, ID: "7", NodeID: "m", PropertyID: "top", Value: "10%"}},
		{"number value", `{"command":"setPropertyValue","nodeId":"m","propertyId":"soundLevel","value":0.5}`,
			Edit{Command: CommandSetPropertyValue, NodeID: "m", PropertyID: "soundLevel", Value: "0.5"}},
		{"bool value", `{"command":"setPropertyValue","nodeId":"m","propertyId":"visible","value":false}`,
			Edit{Command: CommandSetPropertyValue, NodeID: "m", PropertyID: "visible", Value: "false"}},
		{"base, document and scope", `{"command":"pauseDocument","baseId":"svc","documentId":"d","scope":"presentation"}`,
			Edit{Command: "pauseDocument", BaseID: "svc", DocumentID: "d", Scope: ScopePresentation}},
		{"time in seconds", `{"command":"startDocument","time":2.5}`, Edit{Command: CommandStartDocument, Time: &EditTime{Seconds: 2.5}}},
		{"time as an instant", `{"command":"startDocument","time":"2026-01-01T12:00:03Z"}`,
			Edit{Command: CommandStartDocument, Time: &EditTime{Instant: "2026-01-01T12:00:03Z"}}},
		{"URIList", `{"command":"addNode","compositeId":"b","xmlNode":"<media id=\"x\"/>","URIList":["a.png","b.png"]}`,
			Edit{Command: "addNode", CompositeID: "b", XMLNode: `<media id="x"/>`, URIList: []string{"a.png", "b.png"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got Edit
			if err := json.Unmarshal([]byte(tc.payload), &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("decoded %+v, want %+v", got, tc.want)
			}
		})
	}
}
