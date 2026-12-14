<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d4s" explicitDur="4s"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4" descriptor="d4s">
      <area id="early" end="2s"/>
      <area id="late" begin="2s"/>
    </media>
    <media id="earlyBegan" src="card.png"/>
    <media id="lateBegan" src="card.png"/>
    <media id="lateEnded" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="v" interface="early"/><bind role="start" component="earlyBegan"/></link>
    <link xconnector="onBeginStart"><bind role="onBegin" component="v" interface="late"/><bind role="start" component="lateBegan"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="late"/><bind role="start" component="lateEnded"/></link>
  </body>
</ncl>
