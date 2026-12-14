<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onPauseStart"><simpleCondition role="onPause"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onResumeStart"><simpleCondition role="onResume"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4"><area id="b" begin="5s" end="10s"/></media>
    <media id="bBegan" src="card.png"/>
    <media id="bPaused" src="card.png"/>
    <media id="bResumed" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="v" interface="b"/><bind role="start" component="bBegan"/></link>
    <link xconnector="onPauseStart"><bind role="onPause" component="v" interface="b"/><bind role="start" component="bPaused"/></link>
    <link xconnector="onResumeStart"><bind role="onResume" component="v" interface="b"/><bind role="start" component="bResumed"/></link>
  </body>
</ncl>
