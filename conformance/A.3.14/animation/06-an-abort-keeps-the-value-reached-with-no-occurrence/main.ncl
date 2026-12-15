<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetOver2sTwice">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="1" duration="2s" repeat="1"/>
      </causalConnector>
      <causalConnector id="onBeginAbortAttribution">
        <simpleCondition role="onBegin"/>
        <simpleAction role="cancel" eventType="attribution" actionType="abort"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="go.png"/>
    <media id="box" src="box.png"><property name="transparency" value="0"/></media>
    <media id="cancel" src="cancel.png"/>
    <link xconnector="onBeginSetOver2sTwice"><bind role="onBegin" component="go"/><bind role="set" component="box" interface="transparency"/></link>
    <link xconnector="onBeginAbortAttribution"><bind role="onBegin" component="cancel"/><bind role="cancel" component="box" interface="transparency"/></link>
  </body>
</ncl>
