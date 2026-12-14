<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4">
      <area id="m" begin="4s" end="8s"/>
      <area id="inside" begin="2s" end="6s"/>
    </media>
    <media id="insideBegan" src="card.png"/>
    <media id="insideEnded" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="v" interface="inside"/><bind role="start" component="insideBegan"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="inside"/><bind role="start" component="insideEnded"/></link>
  </body>
</ncl>
