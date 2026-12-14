<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dBlink" explicitDur="0.5s"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4"><area id="a" begin="1s" end="10s"/></media>
    <media id="aBegan" src="card.png" descriptor="dBlink"/>
    <media id="aEnded" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="v" interface="a"/><bind role="start" component="aBegan"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="a"/><bind role="start" component="aEnded"/></link>
  </body>
</ncl>
