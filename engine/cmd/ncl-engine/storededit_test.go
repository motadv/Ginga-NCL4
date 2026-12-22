package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ncl4/engine/shell/broker"
)

const storedDocument = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="poll" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="stage">
    <port id="start" component="question"/>
    <media id="question" src="question.png"><property name="left" value="0%"/></media>
  </body>
</ncl>`

func TestTheDocumentOfAnApplicationThatDoesNotRunIsEdited(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/main.ncl" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, storedDocument)
	}))
	defer server.Close()
	cases := []struct {
		name, edit, main, outcome, document string
	}{
		{"property", `"command":"setPropertyValue","nodeId":"question","propertyId":"left","value":"40%"`, "main.ncl", "applied", `value="40%"`},
		{"node", `"command":"addNode","compositeId":"stage","xmlNode":"<media id=\"photo\" src=\"photo.png\"/>"`, "main.ncl", "applied", `id="photo"`},
		{"another document", `"command":"removeNode","documentId":"other","compositeId":"stage","nodeId":"question"`, "main.ncl", "ignored", ""},
		{"presentation", `"command":"startDocument"`, "main.ncl", "ignored", ""},
		{"absent document", `"command":"removeNode","compositeId":"stage","nodeId":"question"`, "none.ncl", "ignored", ""},
	}
	topics := broker.ForApp("svc", "app")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			publisher := &fakePublisher{}
			editor := newStoredEditor(publisher)
			payload := fmt.Sprintf(`{"id":"base-1","entryPointUrl":"%s/app/%s",%s}`, server.URL, c.main, c.edit)
			if !editor.arrive(topics.StoredEditTopic(), []byte(payload)) {
				t.Fatal("edit not taken")
			}
			editor.apply(<-editor.requests)
			if len(publisher.log) != 1 || publisher.log[0].topic != topics.EditResultTopic() {
				t.Fatalf("published %+v", publisher.log)
			}
			var result struct{ ID, Outcome, Reason, Document string }
			if err := json.Unmarshal([]byte(publisher.log[0].payload), &result); err != nil {
				t.Fatal(err)
			}
			if result.ID != "base-1" || result.Outcome != c.outcome || !strings.Contains(result.Document, c.document) {
				t.Fatalf("result %+v", result)
			}
			if c.outcome == "ignored" && (result.Reason == "" || result.Document != "") {
				t.Fatalf("result %+v", result)
			}
		})
	}
}

func TestOtherTopicsAreNotStoredEdits(t *testing.T) {
	editor := newStoredEditor(&fakePublisher{})
	topics := broker.ForApp("svc", "app")
	for _, topic := range []string{tv30NoticeTopic, topics.NodesTopic(), topics.EditTopic(), topics.EditResultTopic()} {
		if editor.arrive(topic, nil) {
			t.Errorf("%s taken as an edit of a stored document", topic)
		}
	}
}
