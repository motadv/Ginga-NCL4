<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onAbortStart"><simpleCondition role="onAbort"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onPauseStart"><simpleCondition role="onPause"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onResumeStart"><simpleCondition role="onResume"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4"/>
    <media id="began" src="card.png"/>
    <media id="ended" src="card.png"/>
    <media id="aborted" src="card.png"/>
    <media id="paused" src="card.png"/>
    <media id="resumed" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="v"/><bind role="start" component="began"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="v"/><bind role="start" component="ended"/></link>
    <link xconnector="onAbortStart"><bind role="onAbort" component="v"/><bind role="start" component="aborted"/></link>
    <link xconnector="onPauseStart"><bind role="onPause" component="v"/><bind role="start" component="paused"/></link>
    <link xconnector="onResumeStart"><bind role="onResume" component="v"/><bind role="start" component="resumed"/></link>
  </body>
</ncl>
