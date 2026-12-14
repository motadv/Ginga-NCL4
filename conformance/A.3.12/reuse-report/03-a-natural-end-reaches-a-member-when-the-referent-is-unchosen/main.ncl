<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <switch id="sw">
      <defaultComponent component="swCard"/>
      <media id="show" src="show.mp4"/>
      <media id="swCard" src="card.png"/>
      <switchPort id="spShow">
        <mapping component="show"/>
      </switchPort>
    </switch>
    <media id="showEnd" src="card.png"/>
    <link xconnector="onEndStart">
      <bind role="onEnd" component="sw" interface="spShow"/>
      <bind role="start" component="showEnd"/>
    </link>
    <context id="inA">
      <media id="a" refer="show" instance="instSame"/>
      <media id="aEnd" src="card.png"/>
      <link xconnector="onEndStart">
        <bind role="onEnd" component="a"/>
        <bind role="start" component="aEnd"/>
      </link>
    </context>
  </body>
</ncl>
