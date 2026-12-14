<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4">
      <area id="m" begin="1s" end="6s"/>
      <area id="within" begin="2s" end="5s"/>
      <area id="beyond" begin="2s" end="9s"/>
    </media>
    <media id="mEnded" src="card.png"/>
    <media id="withinEnded" src="card.png"/>
    <media id="beyondEnded" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="m"/><bind role="start" component="mEnded"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="within"/><bind role="start" component="withinEnded"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="v" interface="beyond"/><bind role="start" component="beyondEnded"/></link>
  </body>
</ncl>
