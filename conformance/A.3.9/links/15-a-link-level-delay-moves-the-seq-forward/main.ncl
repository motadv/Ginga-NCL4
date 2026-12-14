<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginTwoLater">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq">
          <compoundAction operator="seq" delay="1s"><simpleAction role="start"/></compoundAction>
          <compoundAction operator="seq" delay="1s"><simpleAction role="stop"/></compoundAction>
        </compoundAction>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="first" src="card.png"/>
    <media id="second" src="b.mp4"/>
    <link xconnector="onBeginTwoLater"><bind role="onBegin" component="go"/><bind role="start" component="first"/><bind role="stop" component="second"/></link>
  </body>
</ncl>
