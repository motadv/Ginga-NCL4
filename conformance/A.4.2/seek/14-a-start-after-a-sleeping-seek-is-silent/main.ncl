<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4">
      <area id="seg" begin="5s" end="8s"/>
    </media>
    <media id="notified" src="card.png"/>
    <link xconnector="onBeginStart">
      <bind role="onBegin" component="v"/>
      <bind role="start" component="notified"/>
    </link>
  </body>
</ncl>
