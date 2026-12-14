<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartPreparation"><simpleCondition role="onBegin"/><simpleAction role="startPreparation"/></causalConnector>
      <causalConnector id="onEndPreparationStart"><simpleCondition role="onEndPreparation"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="card.png"/>
    <media id="v" src="v.mp4"><area id="a" begin="2s" end="4s"/></media>
    <media id="aPrepared" src="card.png"/>
    <media id="vPrepared" src="card.png"/>
    <link xconnector="onBeginStartPreparation"><bind role="onBegin" component="go"/><bind role="startPreparation" component="v" interface="a"/></link>
    <link xconnector="onEndPreparationStart"><bind role="onEndPreparation" component="v" interface="a"/><bind role="start" component="aPrepared"/></link>
    <link xconnector="onEndPreparationStart"><bind role="onEndPreparation" component="v"/><bind role="start" component="vPrepared"/></link>
  </body>
</ncl>
