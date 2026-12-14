<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSet">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="40%"/>
      </causalConnector>
      <causalConnector id="onBeginAttributionStart">
        <simpleCondition role="onBeginAttribution" eventType="attribution" transition="starts"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="pa" component="a"/>
    <port id="pb" component="b"/>
    <media id="a" src="a.png"/>
    <media id="b" src="b.png"><property name="left" value="0%"/></media>
    <media id="c" src="c.png"/>
    <link xconnector="onBeginSet">
      <bind role="onBegin" component="a"/>
      <bind role="set" component="b" interface="left"/>
    </link>
    <link xconnector="onBeginAttributionStart">
      <bind role="onBeginAttribution" component="b" interface="left"/>
      <bind role="start" component="c"/>
    </link>
  </body>
</ncl>
