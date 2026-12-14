<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onAllBeginStart"><simpleCondition role="onBegin" max="unbounded" qualifier="and"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onBeginAndEndStart">
        <compoundCondition operator="and"><simpleCondition role="onBegin"/><simpleCondition role="onEnd"/></compoundCondition>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="a" src="a.mp4"/>
    <media id="b" src="b.mp4"/>
    <media id="c" src="c.mp4"/>
    <media id="d" src="d.mp4"/>
    <media id="t" src="card.png"/>
    <media id="u" src="card.png"/>
    <link xconnector="onAllBeginStart"><bind role="onBegin" component="a"/><bind role="onBegin" component="b"/><bind role="start" component="t"/></link>
    <link xconnector="onBeginAndEndStart"><bind role="onBegin" component="c"/><bind role="onEnd" component="d"/><bind role="start" component="u"/></link>
  </body>
</ncl>
