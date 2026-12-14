<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d1" focusIndex="1" freeze="true"/>
      <descriptor id="d2" focusIndex="2"/></descriptorBase>
    <connectorBase>
      <causalConnector id="onSelectionStart">
        <connectorParam name="key"/>
        <simpleCondition role="onSelection" key="$key"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onAnySelectionStart">
        <simpleCondition role="onSelection"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main"><port id="pm1" component="m1"/><port id="pm2" component="m2"/>
    <media id="m1" src="a.mp4" descriptor="d1"/>
    <media id="m2" src="b.png" descriptor="d2"/>
  </body>
</ncl>
