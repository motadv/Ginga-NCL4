<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginHideOver2s">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="false" duration="2s"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="go.png"/>
    <media id="box" src="box.png"><property name="visible" value="true"/></media>
    <link xconnector="onBeginHideOver2s"><bind role="onBegin" component="go"/><bind role="set" component="box" interface="visible"/></link>
  </body>
</ncl>
