<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onPauseIfInitSetA">
        <compoundCondition operator="and">
          <simpleCondition role="onPause"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="init"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="a"/>
      </causalConnector>
      <causalConnector id="onPauseIfASetAB">
        <compoundCondition operator="and">
          <simpleCondition role="onPause"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="a"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="ab"/>
      </causalConnector>
      <causalConnector id="onPauseIfABSetABV">
        <compoundCondition operator="and">
          <simpleCondition role="onPause"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="ab"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="abv"/>
      </causalConnector>
      <causalConnector id="onResumeIfInitSetA">
        <compoundCondition operator="and">
          <simpleCondition role="onResume"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="init"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="a"/>
      </causalConnector>
      <causalConnector id="onResumeIfASetAB">
        <compoundCondition operator="and">
          <simpleCondition role="onResume"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="a"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="ab"/>
      </causalConnector>
      <causalConnector id="onResumeIfABSetABV">
        <compoundCondition operator="and">
          <simpleCondition role="onResume"/>
          <assessmentStatement comparator="eq">
            <attributeAssessment role="read" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="ab"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="abv"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4">
      <area id="a" begin="1s" end="5s"/>
      <area id="b" begin="1s" end="5s"/>
    </media>
    <media id="log" src="card.png">
      <property name="pauseOrder" value="init"/>
      <property name="resumeOrder" value="init"/>
    </media>
    <link xconnector="onPauseIfInitSetA">
      <bind role="onPause" component="v" interface="a"/>
      <bind role="read" component="log" interface="pauseOrder"/>
      <bind role="set" component="log" interface="pauseOrder"/>
    </link>
    <link xconnector="onPauseIfASetAB">
      <bind role="onPause" component="v" interface="b"/>
      <bind role="read" component="log" interface="pauseOrder"/>
      <bind role="set" component="log" interface="pauseOrder"/>
    </link>
    <link xconnector="onPauseIfABSetABV">
      <bind role="onPause" component="v"/>
      <bind role="read" component="log" interface="pauseOrder"/>
      <bind role="set" component="log" interface="pauseOrder"/>
    </link>
    <link xconnector="onResumeIfInitSetA">
      <bind role="onResume" component="v" interface="a"/>
      <bind role="read" component="log" interface="resumeOrder"/>
      <bind role="set" component="log" interface="resumeOrder"/>
    </link>
    <link xconnector="onResumeIfASetAB">
      <bind role="onResume" component="v" interface="b"/>
      <bind role="read" component="log" interface="resumeOrder"/>
      <bind role="set" component="log" interface="resumeOrder"/>
    </link>
    <link xconnector="onResumeIfABSetABV">
      <bind role="onResume" component="v"/>
      <bind role="read" component="log" interface="resumeOrder"/>
      <bind role="set" component="log" interface="resumeOrder"/>
    </link>
  </body>
</ncl>
