<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartPreparation"><simpleCondition role="onBegin"/><simpleAction role="startPreparation"/></causalConnector>
      <causalConnector id="onBeginPreparationPausePreparation"><simpleCondition role="onBeginPreparation"/><simpleAction role="pausePreparation"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pGo" component="go"/>
    <media id="go" src="go.png"/>
    <media id="v" src="v.mp4"/>
    <link xconnector="onBeginStartPreparation"><bind role="onBegin" component="go"/><bind role="startPreparation" component="v"/></link>
    <link xconnector="onBeginPreparationPausePreparation"><bind role="onBeginPreparation" component="v"/><bind role="pausePreparation" component="v"/></link>
  </body>
</ncl>
