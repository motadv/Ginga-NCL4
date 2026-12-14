<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d10s" explicitDur="10s"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4" descriptor="d10s">
      <area id="a" begin="1s" end="4s"/>
      <area id="same" begin="2s" end="4s"/>
      <area id="later" begin="3s" end="6s"/>
    </media>
    <media id="sameEnded" src="card.png"/>
    <media id="laterEnded" src="card.png"/>
    <media id="vEnded" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="same"/><bind role="start" component="sameEnded"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="later"/><bind role="start" component="laterEnded"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="v"/><bind role="start" component="vEnded"/></link>
  </body>
</ncl>
