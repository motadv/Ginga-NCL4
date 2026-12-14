<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginCompoundLater">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq" delay="1s"><simpleAction role="start"/></compoundAction>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="t" src="card.png"/>
    <link xconnector="onBeginCompoundLater"><bind role="onBegin" component="go"/><bind role="start" component="t"/></link>
  </body>
</ncl>
