<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onAbortStart"><simpleCondition role="onAbort"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <context id="scene">
      <media id="a" src="a.mp4"/>
      <media id="b" src="b.mp4"/>
      <context id="nested">
        <media id="c" src="c.mp4"/>
      </context>
    </context>
    <media id="sceneEnded" src="card.png"/>
    <media id="sceneAborted" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="scene"/><bind role="start" component="sceneEnded"/></link>
    <link xconnector="onAbortStart"><bind role="onAbort" component="scene"/><bind role="start" component="sceneAborted"/></link>
  </body>
</ncl>
