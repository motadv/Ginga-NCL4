<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStopWrittenAsStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="stop" actionType="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="t" src="card.png"/>
    <link xconnector="onBeginStopWrittenAsStart"><bind role="onBegin" component="go"/><bind role="stop" component="t"/></link>
  </body>
</ncl>
