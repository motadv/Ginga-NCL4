<?xml version="1.0" encoding="UTF-8"?>
<!-- The assessment is the child's own Link on the child's own NCLua property; total is a Lua
     attribute no NCL set reaches (A.4.5 p.188). -->
<ncl id="nestedAssessmentChild" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginIfStart">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin" />
          <assessmentStatement comparator="eq">
            <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty" />
            <valueAssessment value="14" />
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="start" />
      </causalConnector>
    </connectorBase>
  </head>
  <body id="childBody">
    <port id="pLua" component="lua" />
    <media id="lua" src="scripts/main.lua">
      <property name="go" />
      <property name="total" />
    </media>
    <media id="trigger" src="trigger.png" />
    <media id="assessed" src="assessed.png" />
    <link xconnector="onBeginIfStart">
      <bind role="onBegin" component="trigger" />
      <bind role="tested" component="lua" interface="total" />
      <bind role="start" component="assessed" />
    </link>
  </body>
</ncl>
