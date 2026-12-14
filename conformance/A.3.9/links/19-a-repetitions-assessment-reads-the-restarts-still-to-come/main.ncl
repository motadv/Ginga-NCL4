<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartTwice"><simpleCondition role="onBegin"/><simpleAction role="start" repeat="2"/></causalConnector>
      <causalConnector id="onBeginIfRepeatingStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq"><attributeAssessment role="repeated" eventType="presentation" attributeType="repetitions"/><valueAssessment value="2"/></assessmentStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="goRepeat" src="a.mp4"/>
    <media id="goCheck" src="b.mp4"/>
    <media id="repeated" src="r.mp4"/>
    <media id="byRepetitions" src="card.png"/>
    <link xconnector="onBeginStartTwice"><bind role="onBegin" component="goRepeat"/><bind role="start" component="repeated"/></link>
    <link xconnector="onBeginIfRepeatingStart"><bind role="onBegin" component="goCheck"/><bind role="repeated" component="repeated"/><bind role="start" component="byRepetitions"/></link>
  </body>
</ncl>
