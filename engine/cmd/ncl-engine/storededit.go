package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/url"
	"strings"

	"ncl4/engine/shell"
	"ncl4/engine/shell/broker"
)

// storedEditor applies the edits of the documents that are not presented,
// one at a time.
type storedEditor struct {
	publisher publisher
	requests  chan publication
}

const storedEditSize = 16

// tv30StoredEditFilter is every edit of a document that is not presented.
var tv30StoredEditFilter = broker.ForApp("+", "+").StoredEditTopic()

func newStoredEditor(pub publisher) *storedEditor {
	return &storedEditor{publisher: pub, requests: make(chan publication, storedEditSize)}
}

// arrive takes a message of tv30StoredEditFilter; false for any other topic.
func (e *storedEditor) arrive(topic string, payload []byte) bool {
	if _, _, ok := storedEditOf(topic); !ok {
		return false
	}
	e.requests <- publication{topic: topic, payload: payload}
	return true
}

// run answers each edit until ctx ends.
func (e *storedEditor) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case request := <-e.requests:
			e.apply(request)
		}
	}
}

func (e *storedEditor) apply(request publication) {
	service, id, _ := storedEditOf(request.topic)
	app := shell.App{Service: service, ID: id}
	var stored struct {
		EntryPointURL string `json:"entryPointUrl"`
	}
	err := json.Unmarshal(request.payload, &stored)
	if err != nil {
		slog.Error("Edit of a stored document not read", "topic", request.topic, "error", err)
		return
	}
	entryPoint, err := url.Parse(stored.EntryPointURL)
	if err != nil || !entryPoint.IsAbs() {
		slog.Error("Edit of a stored document without an absolute URL", "topic", request.topic,
			"entryPointUrl", stored.EntryPointURL)
		return
	}
	app.Location, app.Main = splitEntryPoint(entryPoint)
	message, err := shell.EditStored(app, request.payload)
	if err != nil {
		slog.Error("Stored document not edited", "topic", request.topic, "error", err)
		return
	}
	receipt := e.publisher.Publish(message.Topic, message.Payload, message.Retain, message.QoS)
	if receipt.Wait() && receipt.Error() != nil {
		slog.Error("Publish", "topic", message.Topic, "error", receipt.Error())
	}
}

// The service and the application of a topic of tv30StoredEditFilter.
func storedEditOf(topic string) (string, string, bool) {
	pattern := strings.Split(tv30StoredEditFilter, "/")
	levels := strings.Split(topic, "/")
	if len(levels) != len(pattern) {
		return "", "", false
	}
	var ids []string
	for i, level := range pattern {
		if level == "+" {
			ids = append(ids, levels[i])
		} else if level != levels[i] {
			return "", "", false
		}
	}
	return ids[0], ids[1], true
}
