<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <context id="outer">
      <context id="inner">
        <media id="m" src="m.mp4"/>
        <media id="n" src="n.mp4"/>
      </context>
    </context>
    <media id="outerBegan" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="outer"/><bind role="start" component="outerBegan"/></link>
  </body>
</ncl>
