<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onAbortStart"><simpleCondition role="onAbort"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndStartLater"><simpleCondition role="onEnd"/><simpleAction role="start" delay="2s"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <context id="scene">
      <media id="a" src="a.mp4"/>
      <media id="later" src="later.png"/>
      <link xconnector="onEndStartLater"><bind role="onEnd" component="a"/><bind role="start" component="later"/></link>
    </context>
    <media id="sceneEnded" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="scene"/><bind role="start" component="sceneEnded"/></link>
  </body>
</ncl>
