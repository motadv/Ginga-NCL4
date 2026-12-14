<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4"><area id="a" begin="1s" end="5s"/></media>
    <media id="aEnded" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="a"/><bind role="start" component="aEnded"/></link>
    <media id="w" src="w.mp4"><area id="b" begin="4s" end="8s"/></media>
    <media id="bEnded" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="w" interface="b"/><bind role="start" component="bEnded"/></link>
  </body>
</ncl>
