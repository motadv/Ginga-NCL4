<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartLater"><simpleCondition role="onBegin"/><simpleAction role="start" delay="2s"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="t" src="card.png"/>
    <link xconnector="onBeginStartLater"><bind role="onBegin" component="go"/><bind role="start" component="t"/></link>
  </body>
</ncl>
