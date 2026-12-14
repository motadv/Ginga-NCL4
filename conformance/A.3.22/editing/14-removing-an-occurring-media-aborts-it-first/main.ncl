<?xml version="1.0" encoding="UTF-8"?>
<ncl id="editing" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndAttributionStart">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/><simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onEndAttributionStartLater">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/><simpleAction role="start" delay="5s"/>
      </causalConnector>
      <causalConnector id="onAbortStart">
        <simpleCondition role="onAbort"/><simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="pBox" component="box"/>
    <media id="box" src="box.png"><property name="level" value="1"/></media>
    <media id="marker" src="marker.png"/>
    <link id="lAbort" xconnector="onAbortStart"><bind role="onAbort" component="box"/><bind role="start" component="marker"/></link>
    <link id="lLevel" xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="box" interface="level"/><bind role="start" component="marker"/>
    </link>
  </body>
</ncl>
