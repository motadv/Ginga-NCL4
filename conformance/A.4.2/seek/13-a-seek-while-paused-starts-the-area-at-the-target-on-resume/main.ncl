<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4"><area id="a" begin="5s" end="10s"/></media>
    <media id="aBegan" src="card.png"/>
    <media id="w" src="w.mp4"><property name="currentTime"/><area id="b" begin="5s" end="10s"/></media>
    <media id="bBegan" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="v" interface="a"/><bind role="start" component="aBegan"/></link>
    <link xconnector="onBeginStart"><bind role="onBegin" component="w" interface="b"/><bind role="start" component="bBegan"/></link>
  </body>
</ncl>
