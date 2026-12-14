<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginLaterStart"><simpleCondition role="onBegin" delay="2s"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onAnyLaterStart">
        <compoundCondition operator="or" delay="1s"><simpleCondition role="onBegin"/><simpleCondition role="onEnd"/></compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="bySimple" src="card.png"/>
    <media id="byCompound" src="card.png"/>
    <link xconnector="onBeginLaterStart"><bind role="onBegin" component="go"/><bind role="start" component="bySimple"/></link>
    <link xconnector="onAnyLaterStart"><bind role="onBegin" component="go"/><bind role="onEnd" component="go"/><bind role="start" component="byCompound"/></link>
  </body>
</ncl>
