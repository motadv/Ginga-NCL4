<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStopAs">
        <connectorParam name="act"/>
        <simpleCondition role="onBegin"/>
        <simpleAction role="stop" actionType="$act"/>
      </causalConnector>
      <causalConnector id="onBeginStartAs">
        <connectorParam name="act"/>
        <simpleCondition role="onBegin"/>
        <simpleAction role="start" actionType="$act"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="t" src="card.png"/>
    <media id="u" src="card.png"/>
    <link xconnector="onBeginStopAs"><linkParam name="act" value="start"/><bind role="onBegin" component="go"/><bind role="stop" component="t"/></link>
    <link xconnector="onBeginStartAs"><bind role="onBegin" component="go"/><bind role="start" component="u"/></link>
  </body>
</ncl>
