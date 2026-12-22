package conformance_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"ncl4/engine/conformance"
	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell"
	"ncl4/engine/shell/bundle"
)

const (
	hostDocument = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="half" left="50%" width="50%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="right" region="half"/></descriptorBase>
  </head>
  <body id="main"><port id="p" component="title"/><media id="title" src="title.png"/>%s</body>
</ncl>`
	embeddedDocument = `<ncl id="in" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <fontBase><font fontFamily="Result" src="result.ttf"/></fontBase>
    <regionBase><region id="top" width="100%" height="50%"/></regionBase>
    <descriptorBase><descriptor id="up" region="top"/></descriptorBase>
  </head>
  <body id="inside">
    <port id="q" component="card"/>
    <port id="r" component="deep"/>
    <media id="card" src="card.png" descriptor="up"/>
    <media id="deep" src="deep.ncl"/>
  </body>
</ncl>`
	deepDocument = `<ncl id="dp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="bottom"><port id="s" component="leaf"/><media id="leaf" src="leaf.png"/></body>
</ncl>`
	embeddingMedia = `<media id="result" src="result.ncl" descriptor="right"/>`
)

var addResult = editCommand("addNode", map[string]any{"compositeId": "main", "xmlNode": embeddingMedia})

func editCommand(command string, fields map[string]any) []byte {
	edit := map[string]any{"command": command}
	for name, value := range fields {
		edit[name] = value
	}
	payload, err := json.Marshal(edit)
	if err != nil {
		panic(err)
	}
	return payload
}

func hostCase(authored string) conformance.Case {
	return conformance.Case{Files: map[string]string{
		"main.ncl":   strings.Replace(hostDocument, "%s", authored, 1),
		"result.ncl": embeddedDocument,
		"deep.ncl":   deepDocument,
	}}
}

type steps struct {
	t *testing.T
	s conformance.Session
}

func openSteps(t *testing.T, c conformance.Case) steps {
	t.Helper()
	s, err := conformance.KernelDriver{}.Open(c)
	if err != nil {
		t.Fatal(err)
	}
	return steps{t, s}
}

func (s steps) do(at float64, in conformance.Input) map[string]any {
	s.t.Helper()
	out, err := s.s.Step(at, in)
	if err != nil {
		s.t.Fatal(err)
	}
	return out
}

func (s steps) edit(at float64, payload []byte) (outcome, reason string) {
	s.t.Helper()
	s.do(at, conformance.Input{Edit: payload})
	results := s.s.StepEditResults()
	if len(results) != 1 {
		s.t.Fatalf("%d edit results, want 1: %v", len(results), results)
	}
	reason, _ = results[0]["reason"].(string)
	return fmt.Sprint(results[0]["outcome"]), reason
}

func (s steps) state(path string) string {
	return s.s.State(path, conformance.Event{Type: "presentation"})
}

func (s steps) nodes() string {
	encoded, err := json.Marshal(s.s.Nodes())
	if err != nil {
		s.t.Fatal(err)
	}
	return string(encoded)
}

// A.3.22.2 Table A.38 and A.3.5 p.112: the document a media embeds is presented the same whether the media was
// written in the document or added to it while it runs.
func TestAnAddedNestedDocumentIsPresentedAsAnAuthoredOne(t *testing.T) {
	authored, added := openSteps(t, hostCase(embeddingMedia)), openSteps(t, hostCase(""))
	for _, s := range []steps{authored, added} {
		s.do(0, conformance.Input{Run: true})
	}
	if outcome, reason := added.edit(1, addResult); outcome != boundary.OutcomeApplied {
		t.Fatalf("addNode %s: %s", outcome, reason)
	}
	if added.state("result/inside/card") == "occurring" {
		t.Fatal("adding the media started it")
	}
	want := fmt.Sprint(authored.do(2, conformance.Input{Start: "result"}))
	got := fmt.Sprint(added.do(2, conformance.Input{Start: "result"}))
	if got != want {
		t.Errorf("start sent\n%s\nwant\n%s", got, want)
	}
	for _, path := range []string{"result", "result/inside/card", "result/inside/deep/bottom/leaf"} {
		if state := added.state(path); state != "occurring" {
			t.Errorf("%s is %s", path, state)
		}
	}
	if added.nodes() != authored.nodes() {
		t.Errorf("nodes\n%s\nwant\n%s", added.nodes(), authored.nodes())
	}
	for _, s := range []steps{authored, added} {
		s.do(3, conformance.Input{Stop: "result"})
		if state := s.state("result/inside/card"); state != "sleeping" {
			t.Errorf("card is %s after the media stopped", state)
		}
	}
}

// A.3.5 p.112: a document that would not load as part of the App refuses the command that adds it.
func TestAnAddedMediaIsRefusedWithoutAValidDocument(t *testing.T) {
	c := hostCase("")
	c.Files["broken.ncl"] = `<ncl id="b" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="b"><media src="card.png"/></body></ncl>`
	c.Files["loop.ncl"] = `<ncl id="l" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="b"><media id="m" src="main.ncl"/></body></ncl>`
	for _, src := range []string{"missing.ncl", "broken.ncl", "loop.ncl", "main.ncl", "../other.ncl", "https://example.org/quiz.ncl"} {
		s := openSteps(t, c)
		s.do(0, conformance.Input{Run: true})
		node := fmt.Sprintf(`<media id="result" src="%s"/>`, src)
		outcome, reason := s.edit(1, editCommand("addNode", map[string]any{"compositeId": "main", "xmlNode": node}))
		if outcome != boundary.OutcomeIgnored || !strings.Contains(reason, src) || strings.Contains(reason, "\n") {
			t.Errorf("%s: %s, %q", src, outcome, reason)
		}
		if strings.Contains(s.nodes(), `"result`) {
			t.Errorf("%s: the refused media is in the node list", src)
		}
	}
}

// A.3.22.2: a removed media takes its document off the node list, and one added again presents its document from the start.
func TestARemovedNestedDocumentLeavesAndMayComeBack(t *testing.T) {
	s := openSteps(t, hostCase(embeddingMedia))
	s.do(0, conformance.Input{Run: true})
	s.do(1, conformance.Input{Start: "result"})
	remove := editCommand("removeNode", map[string]any{"compositeId": "main", "nodeId": "result"})
	if outcome, reason := s.edit(2, remove); outcome != boundary.OutcomeApplied {
		t.Fatalf("removeNode %s: %s", outcome, reason)
	}
	if strings.Contains(s.nodes(), "result/") {
		t.Errorf("the removed document is in the node list: %s", s.nodes())
	}
	if outcome, reason := s.edit(3, addResult); outcome != boundary.OutcomeApplied {
		t.Fatalf("addNode %s: %s", outcome, reason)
	}
	s.do(4, conformance.Input{Start: "result"})
	if state := s.state("result/inside/card"); state != "occurring" {
		t.Errorf("card is %s", state)
	}
}

// D.5.6: a presentation-scoped edit lasts only for the presentation, so a restart follows the kept document.
func TestARestartFollowsTheKeptDocumentsNestedMedia(t *testing.T) {
	restart := func(s steps) {
		s.edit(3, editCommand("stopDocument", nil))
		if outcome, reason := s.edit(4, editCommand("startDocument", nil)); outcome != boundary.OutcomeApplied {
			t.Fatalf("startDocument %s: %s", outcome, reason)
		}
	}
	for _, scope := range []string{boundary.ScopeDocument, boundary.ScopePresentation} {
		added := openSteps(t, hostCase(""))
		added.do(0, conformance.Input{Run: true})
		added.edit(1, editCommand("addNode", map[string]any{"compositeId": "main", "xmlNode": embeddingMedia, "scope": scope}))
		restart(added)
		if isListed := strings.Contains(added.nodes(), "result/inside/card"); isListed != (scope == boundary.ScopeDocument) {
			t.Errorf("%s-scoped addNode: document listed after a restart: %v", scope, isListed)
		}
		removed := openSteps(t, hostCase(embeddingMedia))
		removed.do(0, conformance.Input{Run: true})
		removed.edit(1, editCommand("removeNode", map[string]any{"compositeId": "main", "nodeId": "result", "scope": scope}))
		restart(removed)
		if isListed := strings.Contains(removed.nodes(), "result/inside/card"); isListed != (scope == boundary.ScopePresentation) {
			t.Errorf("%s-scoped removeNode: document listed after a restart: %v", scope, isListed)
		}
	}
	stopped := openSteps(t, hostCase(""))
	stopped.do(0, conformance.Input{Run: true})
	stopped.edit(1, editCommand("stopDocument", nil))
	stopped.edit(2, addResult)
	stopped.edit(3, editCommand("startDocument", nil))
	stopped.do(4, conformance.Input{Start: "result"})
	if state := stopped.state("result/inside/card"); state != "occurring" {
		t.Errorf("card added to the stopped document is %s", state)
	}
}

// A.3.5 p.112: with a Player on screen, the added document's media wait for it as authored ones do.
func TestAnAddedNestedDocumentKnowsThePlayer(t *testing.T) {
	var outputs []string
	for _, authored := range []string{embeddingMedia, ""} {
		c := hostCase(authored)
		c.Player = true
		s := openSteps(t, c)
		s.do(0, conformance.Input{Run: true})
		s.do(0.5, conformance.Input{Display: "tv", Width: 1280, Height: 720})
		if authored == "" {
			s.do(1, conformance.Input{Edit: addResult})
		}
		outputs = append(outputs, fmt.Sprint(s.do(2, conformance.Input{Start: "result"})))
	}
	if !slices.Equal(outputs[:1], outputs[1:]) {
		t.Errorf("start sent\n%s\nwant\n%s", outputs[1], outputs[0])
	}
}

// A.3.5 p.112: the head an edit republishes carries the added document's fonts.
func TestAnAddedNestedDocumentsFontsReachTheHead(t *testing.T) {
	result, err := bundle.LoadApp("", hostCase("").Files, "")
	if err != nil {
		t.Fatal(err)
	}
	loaded := result.TakeLoaded()
	loaded.Epoch = contractEpoch
	state, err := kernel.Open(loaded)
	if err != nil {
		t.Fatal(err)
	}
	var edit boundary.Edit
	if err := json.Unmarshal(addResult, &edit); err != nil {
		t.Fatal(err)
	}
	state, _ = kernel.Handle(state, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	_, out := kernel.Handle(state, boundary.Input{At: contractEpoch, Body: result.PrepareEdit(shell.CheckEdit(edit))})
	var faces []boundary.FontFace
	for _, batch := range out.Batches {
		for _, m := range batch.Messages {
			if r, ok := m.(boundary.Retained); ok && r.At.Leaf == boundary.LeafHead {
				faces, _ = r.Value.([]boundary.FontFace)
			}
		}
	}
	if len(faces) != 1 || faces[0].Src != "result.ttf" {
		t.Errorf("head = %#v, want the added document's font", faces)
	}
}
