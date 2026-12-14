<?xml version="1.0" encoding="UTF-8"?>
<ncl id="lifetimes" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartLater">
        <simpleCondition role="onBegin"/><simpleAction role="start" delay="2s"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="pM" component="m"/>
    <media id="settings" type="application/x-ginga-settings"><property name="mode" value="a"/></media>
    <media id="m" src="m.png"></media>
    <media id="n" src="n.png"/>
    <link xconnector="onBeginStartLater">
      <bind role="onBegin" component="m"/><bind role="start" component="n"/>
    </link>
  </body>
</ncl>
