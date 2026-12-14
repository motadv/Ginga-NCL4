<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartLaterThenStop">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq"><simpleAction role="start" delay="2s"/><simpleAction role="stop"/></compoundAction>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="later" src="card.png"/>
    <media id="now" src="b.mp4"/>
    <link xconnector="onBeginStartLaterThenStop"><bind role="onBegin" component="go"/><bind role="start" component="later"/><bind role="stop" component="now"/></link>
  </body>
</ncl>
