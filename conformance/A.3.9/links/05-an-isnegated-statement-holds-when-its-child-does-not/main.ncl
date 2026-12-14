<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginUnlessOccurringStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <compoundStatement operator="and" isNegated="true">
            <assessmentStatement comparator="eq"><attributeAssessment role="gate" eventType="presentation" attributeType="state"/><valueAssessment value="occurring"/></assessmentStatement>
          </compoundStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="goNegated" src="a.mp4"/>
    <media id="gate" src="g.mp4"/>
    <media id="byNegated" src="card.png"/>
    <link xconnector="onBeginUnlessOccurringStart"><bind role="onBegin" component="goNegated"/><bind role="gate" component="gate"/><bind role="start" component="byNegated"/></link>
  </body>
</ncl>
