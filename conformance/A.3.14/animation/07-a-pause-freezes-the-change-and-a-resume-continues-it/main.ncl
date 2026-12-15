<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetOver2s">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="1" duration="2s"/>
      </causalConnector>
      <causalConnector id="onBeginPauseAttribution">
        <simpleCondition role="onBegin"/>
        <simpleAction role="hold" eventType="attribution" actionType="pause"/>
      </causalConnector>
      <causalConnector id="onBeginResumeAttribution">
        <simpleCondition role="onBegin"/>
        <simpleAction role="carryOn" eventType="attribution" actionType="resume"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="go.png"/>
    <media id="box" src="box.png"><property name="transparency" value="0"/></media>
    <media id="hold" src="hold.png"/>
    <media id="carryOn" src="carryOn.png"/>
    <link xconnector="onBeginSetOver2s"><bind role="onBegin" component="go"/><bind role="set" component="box" interface="transparency"/></link>
    <link xconnector="onBeginPauseAttribution"><bind role="onBegin" component="hold"/><bind role="hold" component="box" interface="transparency"/></link>
    <link xconnector="onBeginResumeAttribution"><bind role="onBegin" component="carryOn"/><bind role="carryOn" component="box" interface="transparency"/></link>
  </body>
</ncl>
