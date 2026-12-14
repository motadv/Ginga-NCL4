<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d1" focusIndex="1" moveRight="2"/>
      <descriptor id="d2" focusIndex="2" moveLeft="1"/></descriptorBase>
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
  <body id="main"><port id="pb1" component="b1"/><port id="pb2" component="b2"/><port id="pvideo" component="video"/>
    <media id="b1" src="a.png" descriptor="d1"/>
    <media id="b2" src="b.png" descriptor="d2"/>
    <media id="video" src="v.mp4"/>
    <media id="b1Any" src="card.png"/>
    <link xconnector="onAnySelectionStart">
      <bind role="onSelection" component="b1"></bind>
      <bind role="start" component="b1Any"/>
    </link>
    <media id="b2Any" src="card.png"/>
    <link xconnector="onAnySelectionStart">
      <bind role="onSelection" component="b2"></bind>
      <bind role="start" component="b2Any"/>
    </link>
    <media id="videoAny" src="card.png"/>
    <link xconnector="onAnySelectionStart">
      <bind role="onSelection" component="video"></bind>
      <bind role="start" component="videoAny"/>
    </link>
  </body>
</ncl>
