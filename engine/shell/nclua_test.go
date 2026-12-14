package shell_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell"
	mqttbroker "ncl4/engine/shell/broker"
)

const canvasAssessment = `<ncl id="assessment" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>
  <regionBase><region id="r" left="0" top="0" width="300" height="100"/></regionBase>
  <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  <connectorBase>
    <causalConnector id="onBeginIfStart">
      <compoundCondition operator="and">
        <simpleCondition role="onBegin"/>
        <assessmentStatement comparator="eq">
          <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty"/>
          <valueAssessment value="48"/>
        </assessmentStatement>
      </compoundCondition>
      <simpleAction role="start"/>
    </causalConnector>
  </connectorBase>
</head>
<body>
  <port id="script" component="lua"/>
  <media id="lua" src="main.lua" descriptor="d"><property name="textWidth"/></media>
  <media id="trigger" src="trigger.png"/>
  <media id="assessed" src="assessed.png"/>
  <link xconnector="onBeginIfStart">
    <bind role="onBegin" component="trigger"/><bind role="tested" component="lua" interface="textWidth"/>
    <bind role="start" component="assessed"/>
  </link>
</body>
</ncl>`

type answeringBroker struct {
	broker
	shell *shell.Shell
}

func (b *answeringBroker) Publish(topic string, payload []byte, retain bool, qos byte) mqttbroker.Receipt {
	receipt := b.broker.Publish(topic, payload, retain, qos)
	if topic == appTopics.CanvasReadTopic("assessment/lua") {
		var read boundary.CanvasRead
		if json.Unmarshal(payload, &read) == nil {
			answer, _ := json.Marshal(boundary.CanvasAnswer{ID: read.ID, Values: []any{48, 23}})
			arrive(b.shell, appTopics.CanvasAnswerTopic("assessment/lua"), answer)
		}
	}
	return receipt
}

func TestAnAssessmentCanFlushAndReadTheCanvas(t *testing.T) {
	// A.4.5 p.188 and D.4.6 pp.379, 381.
	b := &answeringBroker{}
	sh := shell.New(b, false)
	b.shell = sh
	files := map[string]string{"main.ncl": canvasAssessment, "main.lua": `
		function textWidth()
			canvas:drawLine(0, 0, 10, 10)
			canvas:flush()
			return canvas:measureText('Hello')
		end
	`}
	if _, err := sh.Load(shell.App{Files: files, Service: "svc", ID: "app", ExpectPlayer: true}); err != nil {
		t.Fatal(err)
	}
	sh.Start()
	t.Cleanup(sh.Stop)
	arrive(sh, appTopics.DisplayTopic("screen"), []byte(`{"screen":{"width":1280,"height":720}}`))
	awaitStart := func(path string) (topic string, occurrence int) {
		b.await(t, "START for "+path, func(log []sent) bool {
			topic, occurrence = displayReportOnWire(log, path)
			return topic != ""
		})
		return topic, occurrence
	}
	shown := func(path string) {
		topic, occurrence := awaitStart(path)
		arrive(sh, topic, fmt.Appendf(nil, `{"report":"displayBegan","occurrence":%d}`, occurrence))
	}
	shown("lua")
	sh.Arrive(boundary.Act{Action: boundary.Start, Path: "trigger"})
	shown("trigger")
	awaitStart("assessed")
	log := b.log()
	drawing := slices.IndexFunc(log, func(m sent) bool { return m.topic == appTopics.CanvasTopic("assessment/lua") })
	read := slices.IndexFunc(log, func(m sent) bool { return m.topic == appTopics.CanvasReadTopic("assessment/lua") })
	if drawing < 0 || read <= drawing {
		t.Fatalf("drawing at %d and read at %d, want drawing before read", drawing, read)
	}
}
