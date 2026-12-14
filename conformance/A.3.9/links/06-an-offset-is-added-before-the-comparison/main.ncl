<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginIfShiftedStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq"><attributeAssessment role="level" eventType="attribution" attributeType="nodeProperty" offset="50"/><valueAssessment value="60"/></assessmentStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onBeginIfUnshiftedStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq"><attributeAssessment role="level" eventType="attribution" attributeType="nodeProperty" offset="50"/><valueAssessment value="10"/></assessmentStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="holder" type="video/mp4"><property name="level" value="10"/></media>
    <media id="t" src="card.png"/>
    <media id="u" src="card.png"/>
    <link xconnector="onBeginIfShiftedStart"><bind role="onBegin" component="go"/><bind role="level" component="holder" interface="level"/><bind role="start" component="t"/></link>
    <link xconnector="onBeginIfUnshiftedStart"><bind role="onBegin" component="go"/><bind role="level" component="holder" interface="level"/><bind role="start" component="u"/></link>
  </body>
</ncl>
