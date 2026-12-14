<?xml version="1.0" encoding="UTF-8"?>
<ncl id="linkCycleApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStop">
        <simpleCondition role="onBegin"/>
        <simpleAction role="stop"/>
      </causalConnector>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="entry" component="a"/>
    <media id="a" src="media/a.mp4"/>
    <link id="stopOnBegin" xconnector="onBeginStop">
      <bind role="onBegin" component="a"/>
      <bind role="stop" component="a"/>
    </link>
    <link id="restartOnEnd" xconnector="onEndStart">
      <bind role="onEnd" component="a"/>
      <bind role="start" component="a"/>
    </link>
  </body>
</ncl>
