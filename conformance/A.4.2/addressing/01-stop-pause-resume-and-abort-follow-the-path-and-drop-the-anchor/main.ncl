<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginPause"><simpleCondition role="onBegin"/><simpleAction role="pause"/></causalConnector>
      <causalConnector id="onBeginResume"><simpleCondition role="onBegin"/><simpleAction role="resume"/></causalConnector>
      <causalConnector id="onBeginStop"><simpleCondition role="onBegin"/><simpleAction role="stop"/></causalConnector>
      <causalConnector id="onBeginAbort"><simpleCondition role="onBegin"/><simpleAction role="abort"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="tPause" src="t.png"/>
    <media id="tResume" src="t.png"/>
    <media id="tStop" src="t.png"/>
    <media id="tAbort" src="t.png"/>
    <context id="menu">
      <port id="pVideo" component="video"/>
      <port id="pChapter" component="video" interface="chapter"/>
      <port id="pAudio" component="audio"/>
      <media id="video" src="v.mp4"><area id="chapter" begin="50s" end="60s"/></media>
      <media id="audio" src="a.mp3"/>
    </context>
    <link xconnector="onBeginPause"><bind role="onBegin" component="tPause"/><bind role="pause" component="menu" interface="pVideo"/></link>
    <link xconnector="onBeginResume"><bind role="onBegin" component="tResume"/><bind role="resume" component="menu" interface="pChapter"/></link>
    <link xconnector="onBeginStop"><bind role="onBegin" component="tStop"/><bind role="stop" component="menu" interface="pChapter"/></link>
    <link xconnector="onBeginAbort"><bind role="onBegin" component="tAbort"/><bind role="abort" component="menu" interface="pAudio"/></link>
  </body>
</ncl>
