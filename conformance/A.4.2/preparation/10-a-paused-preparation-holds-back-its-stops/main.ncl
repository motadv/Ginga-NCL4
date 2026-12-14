<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartPreparation"><simpleCondition role="onBegin"/><simpleAction role="startPreparation"/></causalConnector>
      <causalConnector id="onBeginPausePreparation"><simpleCondition role="onBegin"/><simpleAction role="pausePreparation"/></causalConnector>
      <causalConnector id="onBeginResumePreparation"><simpleCondition role="onBegin"/><simpleAction role="resumePreparation"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pGo" component="go"/>
    <media id="go" src="go.png"/>
    <media id="pauser" src="pauser.png"/>
    <media id="resumer" src="resumer.png"/>
    <media id="v" src="v.mp4"/>
    <link xconnector="onBeginStartPreparation"><bind role="onBegin" component="go"/><bind role="startPreparation" component="v"/></link>
    <link xconnector="onBeginPausePreparation"><bind role="onBegin" component="pauser"/><bind role="pausePreparation" component="v"/></link>
    <link xconnector="onBeginResumePreparation"><bind role="onBegin" component="resumer"/><bind role="resumePreparation" component="v"/></link>
  </body>
</ncl>
