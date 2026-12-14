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
    <context id="scene">
      <media id="a" src="a.mp4"/>
      <media id="b" src="b.mp4"/>
    </context>
    <media id="sceneEnded" src="card.png"/>
    <media id="sceneAborted" src="card.png"/>
    <media id="scenePaused" src="card.png"/>
    <media id="sceneResumed" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="scene"/><bind role="start" component="sceneEnded"/></link>
    <link xconnector="onAbortStart"><bind role="onAbort" component="scene"/><bind role="start" component="sceneAborted"/></link>
    <link xconnector="onPauseStart"><bind role="onPause" component="scene"/><bind role="start" component="scenePaused"/></link>
    <link xconnector="onResumeStart"><bind role="onResume" component="scene"/><bind role="start" component="sceneResumed"/></link>
  </body>
</ncl>
