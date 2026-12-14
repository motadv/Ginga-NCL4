<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginResumeThenDelayStart">
        <connectorParam name="d"/>
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq">
          <simpleAction role="resume"/>
          <simpleAction role="start" delay="$d"/>
        </compoundAction>
      </causalConnector>
      <causalConnector id="onBeginDelayStartThenResume">
        <connectorParam name="d"/>
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq">
          <simpleAction role="start" delay="$d"/>
          <simpleAction role="resume"/>
        </compoundAction>
      </causalConnector>
      <causalConnector id="onBeginIfInitSetEdge">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="init"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="edge"/>
      </causalConnector>
      <causalConnector id="onBeginIfEdgeSetEdgeDelay">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="edge"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="edge-delay"/>
      </causalConnector>
      <causalConnector id="onBeginIfInitSetDelay">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="init"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="delay"/>
      </causalConnector>
      <causalConnector id="onBeginIfDelaySetDelayEdge">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="delay"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="delay-edge"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go1" src="card.png"/>
    <media id="go2" src="card.png"/>
    <media id="u1" src="u.mp4"><area id="cue1" begin="3s" end="5s"/></media>
    <media id="u2" src="u.mp4"><area id="cue2" begin="3s" end="5s"/></media>
    <media id="t1" src="card.png"/>
    <media id="t2" src="card.png"/>
    <media id="log" src="card.png">
      <property name="order1" value="init"/>
      <property name="order2" value="init"/>
    </media>
    <link xconnector="onBeginResumeThenDelayStart">
      <bind role="onBegin" component="go1"/>
      <bind role="resume" component="u1"/>
      <bind role="start" component="t1"><bindParam name="d" value="2s"/></bind>
    </link>
    <link xconnector="onBeginDelayStartThenResume">
      <bind role="onBegin" component="go2"/>
      <bind role="start" component="t2"><bindParam name="d" value="2s"/></bind>
      <bind role="resume" component="u2"/>
    </link>
    <link xconnector="onBeginIfInitSetEdge">
      <bind role="onBegin" component="u1" interface="cue1"/>
      <bind role="read" component="log" interface="order1"/>
      <bind role="set" component="log" interface="order1"/>
    </link>
    <link xconnector="onBeginIfEdgeSetEdgeDelay">
      <bind role="onBegin" component="t1"/>
      <bind role="read" component="log" interface="order1"/>
      <bind role="set" component="log" interface="order1"/>
    </link>
    <link xconnector="onBeginIfInitSetDelay">
      <bind role="onBegin" component="t2"/>
      <bind role="read" component="log" interface="order2"/>
      <bind role="set" component="log" interface="order2"/>
    </link>
    <link xconnector="onBeginIfDelaySetDelayEdge">
      <bind role="onBegin" component="u2" interface="cue2"/>
      <bind role="read" component="log" interface="order2"/>
      <bind role="set" component="log" interface="order2"/>
    </link>
  </body>
</ncl>
