<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginIfOccurringStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq"><attributeAssessment role="gate" eventType="presentation" attributeType="state"/><valueAssessment value="occurring"/></assessmentStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onBeginIfAboveStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="gt"><attributeAssessment role="level" eventType="attribution" attributeType="nodeProperty"/><valueAssessment value="5"/></assessmentStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onBeginIfTwiceStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="gte"><attributeAssessment role="counted" eventType="presentation" attributeType="occurrences"/><valueAssessment value="2"/></assessmentStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="goState" src="a.mp4"/>
    <media id="goLevel" src="a.mp4"/>
    <media id="goCount" src="a.mp4"/>
    <media id="gate" src="g.mp4"/>
    <media id="counted" src="c.mp4"/>
    <media id="holder" type="video/mp4"><property name="level" value="5"/></media>
    <media id="byState" src="card.png"/>
    <media id="byLevel" src="card.png"/>
    <media id="byCount" src="card.png"/>
    <link xconnector="onBeginIfOccurringStart"><bind role="onBegin" component="goState"/><bind role="gate" component="gate"/><bind role="start" component="byState"/></link>
    <link xconnector="onBeginIfAboveStart"><bind role="onBegin" component="goLevel"/><bind role="level" component="holder" interface="level"/><bind role="start" component="byLevel"/></link>
    <link xconnector="onBeginIfTwiceStart"><bind role="onBegin" component="goCount"/><bind role="counted" component="counted"/><bind role="start" component="byCount"/></link>
  </body>
</ncl>
