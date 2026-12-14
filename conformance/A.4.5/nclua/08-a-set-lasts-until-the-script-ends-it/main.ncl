<?xml version="1.0" encoding="UTF-8"?>
<ncl id="nclua" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onAbortStart"><simpleCondition role="onAbort"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndAttributionStart">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/><simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onBeginIfStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="14"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <media id="lua" src="scripts/main.lua">
      <area id="menu" label="menu"/>
      <area id="game" label="game.play"/>
      <property name="score" value="1"/>
      <property name="total"/>
      <property name="heard"/>
    </media>
    <media id="trigger" src="trigger.png"/>
    <media id="menuBegan" src="a.png"/>
    <media id="menuEnded" src="b.png"/>
    <media id="scored" src="c.png"/>
    <media id="assessed" src="d.png"/>
    <media id="aborted" src="e.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="lua" interface="menu"/><bind role="start" component="menuBegan"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="lua" interface="menu"/><bind role="start" component="menuEnded"/></link>
    <link xconnector="onAbortStart"><bind role="onAbort" component="lua"/><bind role="start" component="aborted"/></link>
    <link xconnector="onEndAttributionStart"><bind role="onEndAttribution" component="lua" interface="score"/><bind role="start" component="scored"/></link>
    <link xconnector="onBeginIfStart">
      <bind role="onBegin" component="trigger"/><bind role="tested" component="lua" interface="total"/><bind role="start" component="assessed"/>
    </link>
  </body>
</ncl>
