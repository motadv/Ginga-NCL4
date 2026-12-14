<?xml version="1.0" encoding="UTF-8"?>
<ncl id="pauseDocument" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartDelayed">
        <simpleCondition role="onBegin"/><simpleAction role="start" delay="5s"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="pA" component="a"/>
    <media id="a" src="a.png"/>
    <media id="b" src="b.png"/>
    <link xconnector="onBeginStartDelayed"><bind role="onBegin" component="a"/><bind role="start" component="b"/></link>
  </body>
</ncl>
