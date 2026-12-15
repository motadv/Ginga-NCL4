<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetOver1sAgain">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="1" duration="1s" repeat="1" repeatDelay="1s"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="go.png"/>
    <media id="box" src="box.png"><property name="transparency" value="0"/></media>
    <link xconnector="onBeginSetOver1sAgain"><bind role="onBegin" component="go"/><bind role="set" component="box" interface="transparency"/></link>
  </body>
</ncl>
