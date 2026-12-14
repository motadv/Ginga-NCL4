<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onBeginSetVar">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="1"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pMenu" component="menu" interface="pItems"/>
    <media id="after" src="after.png"/>
    <context id="menu">
      <port id="pItems" component="items" interface="pIcon"/>
      <context id="items">
        <port id="pIcon" component="icon"/>
        <media id="icon" src="icon.mp4">
          <property name="left" value="0%"/>
          <property name="seen" value="0"/>
        </media>
        <link xconnector="onBeginSetVar">
          <bind role="onBegin" component="icon"/>
          <bind role="set" component="icon" interface="seen"/>
        </link>
      </context>
    </context>
    <link xconnector="onEndStart">
      <bind role="onEnd" component="menu" interface="pItems"/>
      <bind role="start" component="after"/>
    </link>
  </body>
</ncl>
