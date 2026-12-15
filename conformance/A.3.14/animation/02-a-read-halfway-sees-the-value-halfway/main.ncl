<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetOver2s">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="1" duration="2s"/>
      </causalConnector>
      <causalConnector id="onBeginCopy">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="$from"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="go.png"/>
    <media id="box" src="box.png"><property name="transparency" value="0"/></media>
    <media id="probe" src="probe.png"/>
    <media id="copy" src="copy.png"><property name="transparency" value="0"/></media>
    <link xconnector="onBeginSetOver2s"><bind role="onBegin" component="go"/><bind role="set" component="box" interface="transparency"/></link>
    <link xconnector="onBeginCopy"><bind role="onBegin" component="probe"/><bind role="from" component="box" interface="transparency"/><bind role="set" component="copy" interface="transparency"/></link>
  </body>
</ncl>
