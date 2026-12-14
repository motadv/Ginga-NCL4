<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4">
      <area id="m" begin="4s" end="8s"/>
      <area id="past" begin="1s" end="3s"/>
    </media>
    <media id="pastEnded" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="past"/><bind role="start" component="pastEnded"/></link>
  </body>
</ncl>
