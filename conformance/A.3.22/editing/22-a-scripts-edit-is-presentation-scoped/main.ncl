<?xml version="1.0" encoding="UTF-8"?>
<ncl id="ncluaEdit" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndAttributionStart">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/><simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="pLua" component="lua"/>
    <port id="pBox" component="box"/>
    <media id="lua" src="scripts/main.lua"><property name="go"/></media>
    <media id="box" src="box.png"><property name="level" value="1"/></media>
    <media id="marker" src="marker.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="box" interface="level"/><bind role="start" component="marker"/>
    </link>
  </body>
</ncl>
