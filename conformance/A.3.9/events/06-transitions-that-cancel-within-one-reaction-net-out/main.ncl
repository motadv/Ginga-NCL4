<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onBeginStop"><simpleCondition role="onBegin"/><simpleAction role="stop"/></causalConnector>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onPauseResume"><simpleCondition role="onPause"/><simpleAction role="resume"/></causalConnector>
      <causalConnector id="onResumeStart"><simpleCondition role="onResume"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="card.png"/>
    <media id="flash" src="flash.mp4"/>
    <media id="flashEnded" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="go"/><bind role="start" component="flash"/></link>
    <link xconnector="onBeginStop"><bind role="onBegin" component="flash"/><bind role="stop" component="flash"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="flash"/><bind role="start" component="flashEnded"/></link>
    <media id="loop" src="loop.mp4"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="loop"/><bind role="start" component="loop"/></link>
    <media id="steady" src="steady.mp4"/>
    <media id="steadyResumed" src="card.png"/>
    <link xconnector="onPauseResume"><bind role="onPause" component="steady"/><bind role="resume" component="steady"/></link>
    <link xconnector="onResumeStart"><bind role="onResume" component="steady"/><bind role="start" component="steadyResumed"/></link>
    <context id="scene">
      <port id="pClip" component="clip"/>
      <media id="clip" src="clip.mp4"/>
    </context>
    <link xconnector="onEndStart"><bind role="onEnd" component="scene"/><bind role="start" component="scene"/></link>
  </body>
</ncl>
