<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartPreparation"><simpleCondition role="onBegin"/><simpleAction role="startPreparation"/></causalConnector>
      <causalConnector id="onAbortPreparationStart"><simpleCondition role="onAbortPreparation"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pGo" component="go"/>
    <media id="go" src="go.png"/>
    <media id="again" src="again.png"/>
    <media id="v" src="v.mp4">
      <area id="a" begin="2s" end="4s"/>
      <area id="b" begin="6s" end="8s"/>
    </media>
    <media id="aAborted" src="card.png"/>
    <link xconnector="onBeginStartPreparation"><bind role="onBegin" component="go"/><bind role="startPreparation" component="v" interface="a"/></link>
    <link xconnector="onBeginStartPreparation"><bind role="onBegin" component="again"/><bind role="startPreparation" component="v" interface="b"/></link>
    <link xconnector="onAbortPreparationStart"><bind role="onAbortPreparation" component="v" interface="a"/><bind role="start" component="aAborted"/></link>
  </body>
</ncl>
