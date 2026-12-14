package broker_test

import (
	"testing"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/broker"
)

func TestAnEditResultNamesItsParentAndElementOnTheWire(t *testing.T) {
	transport := &capturingTransport{}
	err := broker.New(transport).PublishBatch(boundary.Batch{
		App: boundary.AppID{Service: "svc", ID: "app"},
		Messages: []boundary.Message{boundary.EditResult{
			ID: "7", Scope: boundary.ScopeDocument, Command: boundary.CommandAddNode,
			Outcome: boundary.OutcomeApplied, ParentID: "show", ElementID: "poll",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(transport.published) != 1 {
		t.Fatalf("published %d messages, want 1", len(transport.published))
	}
	payload, ok := transport.published[0].Payload.(map[string]any)
	if !ok {
		t.Fatalf("payload is %T, want a JSON object", transport.published[0].Payload)
	}
	if got := payload["parentId"]; got != "show" {
		t.Errorf("parentId = %v, want show", got)
	}
	if got := payload["elementId"]; got != "poll" {
		t.Errorf("elementId = %v, want poll", got)
	}
}
