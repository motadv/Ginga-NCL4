package shell_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell"
	mqttbroker "ncl4/engine/shell/broker"
)

var metricsTopic = mqttbroker.MetricsTopic("svc")

var appTopics = mqttbroker.ForApp("svc", "app")

var keyTopic = appTopics.KeyEventTopic()

const focusDocument = `<ncl id="menuApp" xmlns="http://www.ncl.org.br/NCL4.0/EDTVProfile">
<head>
  <regionBase><region id="r" width="10%" height="10%"/></regionBase>
  <descriptorBase>
    <descriptor id="d1" region="r" focusIndex="1" moveDown="2"/>
    <descriptor id="d2" region="r" focusIndex="2" moveUp="1"/>
  </descriptorBase>
</head>
<body>
  <port id="p1" component="first"/>
  <port id="p2" component="second"/>
  <media id="first" src="a.png" descriptor="d1"/>
  <media id="second" src="b.png" descriptor="d2"/>
</body>
</ncl>`

const startSecondAfter = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="doc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
  <causalConnector id="onBeginStartDelayed"><simpleCondition role="onBegin"/><simpleAction role="start" delay="0.05s"/></causalConnector>
</connectorBase></head><body>
  <port id="pFirst" component="first"/>
  <media id="first" src="first.png"/>
  <media id="second" src="second.png"/>
  <link xconnector="onBeginStartDelayed"><bind role="onBegin" component="first"/><bind role="start" component="second"/></link>
</body></ncl>`

type sent struct {
	topic   string
	payload []byte
	retain  bool
	qos     byte
	at      time.Time
}

type broker struct {
	mu        sync.Mutex
	sent      []sent
	failTopic string
}

func (b *broker) Publish(topic string, payload []byte, retain bool, qos byte) mqttbroker.Receipt {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sent = append(b.sent, sent{topic, payload, retain, qos, time.Now()})
	if topic == b.failTopic {
		return acknowledged{err: errors.New("publish failed")}
	}
	return acknowledged{}
}

type acknowledged struct{ err error }

func (acknowledged) Wait() bool     { return true }
func (a acknowledged) Error() error { return a.err }

func arrive(sh *shell.Shell, topic string, payload []byte) {
	sh.Arrive(sh.Topics("svc", "app").Decode(topic, payload))
}

func (b *broker) log() []sent {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.sent)
}

func (b *broker) await(t *testing.T, what string, done func([]sent) bool) []sent {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if log := b.log(); done(log) {
			return log
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("never sent %s: %+v", what, b.log())
	return nil
}

type reactionMetric struct {
	Kind                               string
	Ref                                any
	Now, StartedAt, SteppedAt, EndedAt int64
	Messages                           int
}

func metricOf(s sent) (reactionMetric, bool) {
	var m reactionMetric
	ok := s.topic == metricsTopic && json.Unmarshal(s.payload, &m) == nil && m.Kind == "reaction"
	return m, ok
}

func reactionTo(ref string) func([]sent) bool {
	return func(log []sent) bool {
		return slices.ContainsFunc(log, func(s sent) bool { m, ok := metricOf(s); return ok && m.Ref == ref })
	}
}

func started(t *testing.T, doc string, metrics bool) (*shell.Shell, *broker) {
	t.Helper()
	b := &broker{}
	sh := shell.New(b, metrics)
	if _, err := sh.Load(shell.App{Files: map[string]string{"main.ncl": doc}, Service: "svc", ID: "app"}); err != nil {
		t.Fatal(err)
	}
	sh.Start()
	t.Cleanup(sh.Stop)
	return sh, b
}

func TestAReactionsMetricFollowsItsMessagesWithTheShellsStampsInOrder(t *testing.T) {
	sh, b := started(t, focusDocument, true)
	b.await(t, "the start's Metric", reactionTo("menuApp"))
	from := len(b.log())
	arrive(sh, keyTopic, []byte(`{"transition":"starts","key":"CURSOR_DOWN"}`))
	log := b.await(t, "the key's Metric", reactionTo("CURSOR_DOWN"))[from:]

	last := slices.IndexFunc(log, func(s sent) bool { m, ok := metricOf(s); return ok && m.Ref == "CURSOR_DOWN" })
	for i := last - 1; i >= 0; i-- {
		if _, ok := metricOf(log[i]); ok {
			log = log[i+1:]
			last -= i + 1
			break
		}
	}
	m, _ := metricOf(log[last])
	if last == 0 || m.Messages != last {
		t.Fatalf("the key's Metric %+v came after %d messages, want after all it counts, and at least one", m, last)
	}
	if m.Now > m.StartedAt || m.StartedAt > m.SteppedAt || m.SteppedAt > m.EndedAt {
		t.Errorf("stamps now %d, startedAt %d, steppedAt %d, endedAt %d are out of order", m.Now, m.StartedAt, m.SteppedAt, m.EndedAt)
	}
	if lastMessage := log[last-1].at.UnixMilli(); m.EndedAt < lastMessage {
		t.Errorf("endedAt %d is before the last message went at %d", m.EndedAt, lastMessage)
	}
	if log[last].retain || log[last].qos != 1 {
		t.Errorf("the Metric went retained %v at QoS %d, want unretained at QoS 1", log[last].retain, log[last].qos)
	}
}

func TestAFailedBatchDoesNotPublishACompletionMetric(t *testing.T) {
	b := &broker{failTopic: appTopics.HeadTopic()}
	sh := shell.New(b, true)
	if _, err := sh.Load(shell.App{Files: map[string]string{"main.ncl": focusDocument}, Service: "svc", ID: "app"}); err != nil {
		t.Fatal(err)
	}
	sh.Start()
	t.Cleanup(sh.Stop)
	log := b.await(t, "the node list after Run", func(log []sent) bool {
		return slices.ContainsFunc(log, nodeList("app", true))
	})
	if reactionTo("menuApp")(log) {
		t.Error("Run published a completion Metric despite its failed batch")
	}
}

func TestTheLoadsMetricGoesBeforeAnything(t *testing.T) {
	b := &broker{}
	sh := shell.New(b, true)
	if _, err := sh.Load(shell.App{Files: map[string]string{"main.ncl": focusDocument}, Service: "svc", ID: "app"}); err != nil {
		t.Fatal(err)
	}
	if log := b.log(); len(log) != 0 {
		t.Errorf("published %d messages before the Shell loop started", len(log))
	}
	sh.Start()
	t.Cleanup(sh.Stop)
	log := b.await(t, "the start's Metric", reactionTo("menuApp"))
	var load struct {
		App, Kind, Ref                                                string
		StartedAt, FetchedAt, ParsedAt, ValidatedAt, BoundAt, EndedAt int64
	}
	if log[0].topic != metricsTopic || json.Unmarshal(log[0].payload, &load) != nil || load.Kind != "load" || load.Ref != "main.ncl" {
		t.Errorf("first sent %s on %s, want main.ncl's load Metric", log[0].payload, log[0].topic)
	}
	if load.App != "app" || !slices.IsSorted([]int64{load.StartedAt, load.FetchedAt, load.ParsedAt, load.ValidatedAt, load.BoundAt, load.EndedAt}) {
		t.Errorf("load Metric = %s, want app's stages in order", log[0].payload)
	}
}

// A.3.13 p.140 defines how CURSOR_DOWN moves focus.
func TestNoMetricWithoutNCLMetrics(t *testing.T) {
	sh, b := started(t, focusDocument, false)
	b.await(t, "the start's messages", func(log []sent) bool { return len(log) > 0 })
	arrive(sh, keyTopic, []byte(`{"transition":"starts","key":"CURSOR_DOWN"}`))
	b.await(t, "the key's focus", func(log []sent) bool {
		return slices.ContainsFunc(log, func(s sent) bool {
			return strings.HasSuffix(s.topic, "/second/focus") && string(s.payload) == `"focused"`
		})
	})
	for _, s := range b.log() {
		if s.topic == metricsTopic {
			t.Errorf("sent %s with NCL_METRICS unset", s.payload)
		}
	}
}

// A.3.9 p.133 requires a delayed action to wait before performing the operation.
func TestTheShellWakesAtTheKernelsNextDue(t *testing.T) {
	_, b := started(t, startSecondAfter, true)
	isTimer := func(s sent) bool { m, ok := metricOf(s); _, timer := m.Ref.(map[string]any); return ok && timer }
	log := b.await(t, "the delayed start's Metric", func(log []sent) bool { return slices.ContainsFunc(log, isTimer) })
	run := slices.IndexFunc(log, func(s sent) bool { m, ok := metricOf(s); return ok && m.Ref == "doc" })
	timer := slices.IndexFunc(log, isTimer)
	runM, _ := metricOf(log[run])
	timerM, _ := metricOf(log[timer])
	if elapsed := timerM.Now - runM.Now; elapsed != 50 {
		t.Errorf("the 50 ms delay came due %d ms after the start", elapsed)
	}
	if timerM.Now > timerM.StartedAt {
		t.Errorf("the timer's Reaction is at %d, after the Shell called the Kernel at %d", timerM.Now, timerM.StartedAt)
	}
}

const oneVideo = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head></head><body>
  <port id="pVideo" component="video"/>
  <media id="video" src="video.mp4"/>
</body></ncl>`

// D.5.2 p.385 measures uptime from the beginning of the app.
func TestNCLuaUptimeAdvancesWhileTheShellHasNoInput(t *testing.T) {
	b := &broker{}
	sh := shell.New(b, false)
	_, err := sh.Load(shell.App{Service: "svc", ID: "app", Files: map[string]string{
		"main.ncl": strings.Replace(oneVideo, "video.mp4", "clock.lua", 1),
		"clock.lua": `
			local began = event.uptime()
			while event.uptime() - began < 20 do end
			event.post({class='ncl', type='presentation', action='stop'})
		`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	sh.Start()
	t.Cleanup(sh.Stop)
	b.await(t, "the script's uptime post", func(log []sent) bool {
		return slices.ContainsFunc(log, func(s sent) bool {
			return strings.HasSuffix(s.topic, "/video/presentationEvent/occurrences") && string(s.payload) == "1"
		})
	})
}

func reportDisplayBegan(t *testing.T, metrics bool) *broker {
	t.Helper()
	b := &broker{}
	sh := shell.New(b, metrics)
	if _, err := sh.Load(shell.App{Files: map[string]string{"main.ncl": oneVideo}, Service: "svc", ID: "app", ExpectPlayer: true}); err != nil {
		t.Fatal(err)
	}
	sh.Start()
	arrive(sh, appTopics.DisplayTopic("player-1"), []byte(`{"id":"player-1","screen":{"width":1280,"height":720}}`))
	var topic string
	var occurrence int
	b.await(t, "video's start", func(log []sent) bool {
		topic, occurrence = displayReportOnWire(log, "video")
		return topic != ""
	})
	arrive(sh, topic, fmt.Appendf(nil, `{"report":"displayBegan","occurrence":%d,"currentTime":0,"shownAt":1,"sentAt":2}`, occurrence))
	sh.Stop()
	return b
}

func TestADisplayReportSendsOnlyItsReactionsMetric(t *testing.T) {
	var kinds []string
	for _, s := range reportDisplayBegan(t, true).log() {
		var metric struct{ Kind, Ref string }
		if s.topic == metricsTopic && json.Unmarshal(s.payload, &metric) == nil {
			kinds = append(kinds, metric.Kind+" "+metric.Ref)
		}
	}
	if !slices.Contains(kinds, "reaction video") {
		t.Errorf("Metrics = %q, want the display report's Reaction", kinds)
	}
	for _, k := range kinds {
		if !strings.HasPrefix(k, "reaction ") && !strings.HasPrefix(k, "load ") {
			t.Errorf("Metric %q is neither a Reaction's nor a load's", k)
		}
	}
}

func TestNoDisplaySpanWithoutNCLMetrics(t *testing.T) {
	for _, s := range reportDisplayBegan(t, false).log() {
		if s.topic == metricsTopic {
			t.Errorf("sent %s with NCL_METRICS unset", s.payload)
		}
	}
}

func nodeList(app string, filled bool) func(sent) bool {
	return func(s sent) bool {
		return s.topic == mqttbroker.ForApp("svc", app).NodesTopic() && s.retain && (len(s.payload) > 0) == filled
	}
}

func TestSwitchingAppsWithdrawsTheOldNodeListBeforeTheNewOneGoes(t *testing.T) {
	sh, b := started(t, focusDocument, false)
	b.await(t, "app's node list", func(log []sent) bool { return slices.ContainsFunc(log, nodeList("app", true)) })
	if _, err := sh.Load(shell.App{Files: map[string]string{"main.ncl": oneVideo}, Service: "svc", ID: "next"}); err != nil {
		t.Fatal(err)
	}
	log := b.await(t, "next's node list", func(log []sent) bool { return slices.ContainsFunc(log, nodeList("next", true)) })
	withdrawn, next := slices.IndexFunc(log, nodeList("app", false)), slices.IndexFunc(log, nodeList("next", true))
	if withdrawn < 0 || withdrawn > next {
		t.Errorf("app's node list was emptied at %d, next's went at %d; want app's emptied first", withdrawn, next)
	}
}

func TestClearWithdrawsTheNodeList(t *testing.T) {
	sh, b := started(t, focusDocument, false)
	b.await(t, "app's node list", func(log []sent) bool { return slices.ContainsFunc(log, nodeList("app", true)) })
	sh.Clear()
	b.await(t, "app's node list emptied", func(log []sent) bool { return slices.ContainsFunc(log, nodeList("app", false)) })
}

// A.3.10 p.135 connects a switchPort to an anchor of the chosen component.
func TestAReactionsMetricCarriesItsAddressingWarning(t *testing.T) {
	doc, err := os.ReadFile("../../conformance/A.4.2/addressing/05-a-path-that-ends-nowhere-raises-its-diagnostic/main.ncl")
	if err != nil {
		t.Fatal(err)
	}
	app := strings.Replace(string(doc), `<body id="main">`, `<body id="main"><port id="entry" component="tNone"/>`, 1)
	_, b := started(t, app, true)
	for _, sent := range b.await(t, "the start's Metric", reactionTo("app")) {
		m, ok := metricOf(sent)
		if !ok || m.Ref != "app" {
			continue
		}
		var got struct {
			Diagnostics struct {
				Warn []struct{ Code, Severity, Norm, Subject, Source, Message string }
			}
		}
		if err := json.Unmarshal(sent.payload, &got); err != nil {
			t.Fatal(err)
		}
		for _, d := range got.Diagnostics.Warn {
			if d.Code == "path-ends-nowhere" && d.Severity == "warn" && d.Norm == "A.3.10 p.135" && d.Subject == "none.sp" && d.Source != "" && d.Message != "" {
				return
			}
		}
		t.Fatalf("Metric %s lacks the addressing warning on none.sp", sent.payload)
	}
}

// Table A.38 (A.3.22.2) defines the XML parameter for addNode.
func TestAnInvalidFragmentIsIgnoredBeforeItsDelayIsScheduled(t *testing.T) {
	sh, b := started(t, oneVideo, false)
	resultTopic := appTopics.EditResultTopic()
	arrive(sh, appTopics.EditTopic(), []byte(`{"command":"addNode","id":"invalid-xml","time":60,"xmlNode":"<media"}`))
	log := b.await(t, "the invalid edit's result", func(log []sent) bool {
		return slices.ContainsFunc(log, func(s sent) bool { return s.topic == resultTopic })
	})
	for _, s := range log {
		if s.topic != resultTopic {
			continue
		}
		var result boundary.EditResult
		if err := json.Unmarshal(s.payload, &result); err != nil {
			t.Fatal(err)
		}
		if result.ID != "invalid-xml" || result.Outcome != boundary.OutcomeIgnored || !strings.Contains(result.Reason, "xmlNode") {
			t.Fatalf("edit result = %+v, want an immediate ignored result naming xmlNode", result)
		}
	}
}

// An editing command of the DTV service generates a new document with all the editing results (A.3.22.2).
func TestADocumentScopedEditAnswersWithTheDocumentItMade(t *testing.T) {
	sh, b := started(t, oneVideo, false)
	resultTopic := appTopics.EditResultTopic()
	arrive(sh, appTopics.EditTopic(), []byte(`{"command":"addNode","id":"kept","xmlNode":"<media id=\"added\" src=\"a&amp;b.png\"/>"}`))
	arrive(sh, appTopics.EditTopic(), []byte(`{"command":"addInterface","id":"again","nodeId":"added","xmlInterface":"<property name=\"left\" value=\"10%\"/>"}`))
	arrive(sh, appTopics.EditTopic(), []byte(`{"command":"setPropertyValue","id":"shown","scope":"presentation","nodeId":"added","propertyId":"left","value":"20%"}`))
	results := map[string]boundary.EditResult{}
	b.await(t, "the three results", func(log []sent) bool {
		for _, s := range log {
			var result boundary.EditResult
			if s.topic == resultTopic && json.Unmarshal(s.payload, &result) == nil {
				results[result.ID] = result
			}
		}
		return len(results) == 3
	})
	for id, result := range results {
		if result.Outcome != boundary.OutcomeApplied {
			t.Fatalf("%s = %+v, want applied", id, result)
		}
	}
	if results["shown"].Document != "" {
		t.Fatalf("a presentation-scoped edit answered with a document: %s", results["shown"].Document)
	}
	text := results["again"].Document
	if !strings.Contains(text, `<media id="added" src="a&amp;b.png">`) || !strings.Contains(text, `<property name="left" value="10%"/>`) {
		t.Fatalf("the document lacks an editing result:\n%s", text)
	}
	again, b := started(t, text, false)
	arrive(again, appTopics.EditTopic(), []byte(`{"command":"setPropertyValue","id":"relaunched","nodeId":"added","propertyId":"left","value":"30%"}`))
	b.await(t, "an edit of the added node after the document runs again", func(log []sent) bool {
		return slices.ContainsFunc(log, func(s sent) bool {
			var result boundary.EditResult
			return s.topic == resultTopic && json.Unmarshal(s.payload, &result) == nil && result.ID == "relaunched" &&
				result.Outcome == boundary.OutcomeApplied && strings.Contains(result.Document, `value="30%"`)
		})
	})
}

// displayReportOnWire is where a Player reports path's display, and the occurrences it holds beside the start, 0 when none is retained.
func displayReportOnWire(log []sent, path string) (topic string, occurrence int) {
	occurrences := "/" + path + "/presentationEvent/occurrences"
	for _, s := range log {
		if strings.HasSuffix(s.topic, occurrences) {
			occurrence = 0
			_ = json.Unmarshal(s.payload, &occurrence)
		}
		var action struct{ Action string }
		if strings.HasSuffix(s.topic, "/"+path+"/presentationEvent/actionNotification") && json.Unmarshal(s.payload, &action) == nil && action.Action == "start" {
			return strings.TrimSuffix(s.topic, "actionNotification") + "displayNotification", occurrence
		}
	}
	return "", 0
}
