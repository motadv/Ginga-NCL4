<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartPreparation"><simpleCondition role="onBegin"/><simpleAction role="startPreparation" max="unbounded"/></causalConnector>
      <causalConnector id="onBeginPausePreparation"><simpleCondition role="onBegin"/><simpleAction role="pausePreparation"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pGo" component="go"/>
    <media id="go" src="go.png"/>
    <media id="pauser" src="pauser.png"/>
    <media id="show" src="show.mp4"/>
    <context id="inA"><port id="pA" component="a"/><media id="a" refer="show" instance="instSame"/></context>
    <context id="inB"><port id="pB" component="b"/><media id="b" refer="show" instance="instSame"/></context>
    <link xconnector="onBeginStartPreparation"><bind role="onBegin" component="go"/><bind role="startPreparation" component="inA" interface="pA"/><bind role="startPreparation" component="inB" interface="pB"/></link>
    <link xconnector="onBeginPausePreparation"><bind role="onBegin" component="pauser"/><bind role="pausePreparation" component="inA" interface="pA"/></link>
  </body>
</ncl>
