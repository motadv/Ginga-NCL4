<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <context id="menu">
      <port id="pIcon" component="icon"/>
      <media id="icon" src="icon.png"><property name="level" value="1"/></media>
      <media id="label" src="label.png"/>
      <link xconnector="onBeginStart"><bind role="onBegin" component="icon"/><bind role="start" component="label"/></link>
    </context>
    <context id="again">
      <context id="menuAgain" refer="menu"/>
    </context>
  </body>
</ncl>
