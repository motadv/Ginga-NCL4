<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <context id="scene">
      <media id="b" src="b.mp4"/>
      <media id="c" src="c.mp4"/>
      <link xconnector="onEndStart"><bind role="onEnd" component="b"/><bind role="start" component="c"/></link>
    </context>
    <media id="sceneBegan" src="card.png"/>
    <media id="sceneEnded" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="scene"/><bind role="start" component="sceneBegan"/></link>
    <link xconnector="onEndStart"><bind role="onEnd" component="scene"/><bind role="start" component="sceneEnded"/></link>
  </body>
</ncl>
