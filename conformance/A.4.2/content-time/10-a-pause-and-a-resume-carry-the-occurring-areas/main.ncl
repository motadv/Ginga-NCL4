<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onPauseStart"><simpleCondition role="onPause"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onResumeStart"><simpleCondition role="onResume"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4">
      <area id="a" begin="1s" end="5s"/>
      <area id="b" begin="4s" end="6s"/>
    </media>
    <media id="aPaused" src="card.png"/>
    <media id="aResumed" src="card.png"/>
    <media id="bPaused" src="card.png"/>
    <media id="bResumed" src="card.png"/>
    <link xconnector="onPauseStart"><bind role="onPause" component="v" interface="a"/><bind role="start" component="aPaused"/></link>
    <link xconnector="onResumeStart"><bind role="onResume" component="v" interface="a"/><bind role="start" component="aResumed"/></link>
    <link xconnector="onPauseStart"><bind role="onPause" component="v" interface="b"/><bind role="start" component="bPaused"/></link>
    <link xconnector="onResumeStart"><bind role="onResume" component="v" interface="b"/><bind role="start" component="bResumed"/></link>
  </body>
</ncl>
