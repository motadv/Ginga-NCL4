<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onBeginSetOne"><simpleCondition role="onBegin"/><simpleAction role="set" value="1"/></causalConnector>
      <causalConnector id="onBeginIfOneStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq"><attributeAssessment role="flag" eventType="attribution" attributeType="nodeProperty"/><valueAssessment value="1"/></assessmentStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onBeginIfOccurringStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq"><attributeAssessment role="gate" eventType="presentation" attributeType="state"/><valueAssessment value="occurring"/></assessmentStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="a" src="b.mp4"/>
    <media id="holder" type="video/mp4"><property name="flag" value="0"/></media>
    <media id="byFlag" src="card.png"/>
    <media id="byState" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="go"/><bind role="start" component="a"/></link>
    <link xconnector="onBeginSetOne"><bind role="onBegin" component="a"/><bind role="set" component="holder" interface="flag"/></link>
    <link xconnector="onBeginIfOneStart"><bind role="onBegin" component="go"/><bind role="flag" component="holder" interface="flag"/><bind role="start" component="byFlag"/></link>
    <link xconnector="onBeginIfOccurringStart"><bind role="onBegin" component="go"/><bind role="gate" component="a"/><bind role="start" component="byState"/></link>
  </body>
</ncl>
