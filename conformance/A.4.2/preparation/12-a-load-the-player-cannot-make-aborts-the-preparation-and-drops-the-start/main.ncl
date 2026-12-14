<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onAbortPreparationStart"><simpleCondition role="onAbortPreparation"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pv" component="v"/>
    <media id="v" src="missing.mp4"/>
    <media id="vBegan" src="card.png"/>
    <media id="loadFailed" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="v"/><bind role="start" component="vBegan"/></link>
    <link xconnector="onAbortPreparationStart"><bind role="onAbortPreparation" component="v"/><bind role="start" component="loadFailed"/></link>
  </body>
</ncl>
