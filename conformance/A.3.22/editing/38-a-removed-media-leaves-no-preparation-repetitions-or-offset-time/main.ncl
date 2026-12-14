<?xml version="1.0" encoding="UTF-8"?>
<ncl id="editing" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartRepeat">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start" repeat="2" repeatDelay="5s"/>
      </causalConnector>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="b">
    <media id="repTrigger" src="trigger.png"/>
    <media id="marker" src="marker.png"/>
    <media id="v" src="v.mp4">
      <area id="a" begin="2s" end="6s"/>
      <property name="explicitDur" value="10s"/>
    </media>
    <link id="lRepeat" xconnector="onBeginStartRepeat">
      <bind role="onBegin" component="repTrigger"/>
      <bind role="start" component="v"/>
    </link>
    <link id="lMarker" xconnector="onBeginStart">
      <bind role="onBegin" component="v"/>
      <bind role="start" component="marker"/>
    </link>
  </body>
</ncl>
