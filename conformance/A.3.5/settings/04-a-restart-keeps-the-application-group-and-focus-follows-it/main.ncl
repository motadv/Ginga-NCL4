<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d1" focusIndex="1" moveRight="2"/>
      <descriptor id="d2" focusIndex="2" moveLeft="1" moveRight="3"/>
      <descriptor id="d3" focusIndex="3" moveLeft="2"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onSelectionStart">
        <simpleCondition role="onSelection"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main"><port id="pb1" component="b1"/><port id="pb2" component="b2"/><port id="pb3" component="b3"/>
    <media id="settings" type="application/x-ginga-settings">
      <property name="application.currentFocus"/>
      <property name="mode" value="a"/>
    </media>
    <media id="b1" src="b1.png" descriptor="d1"/>
    <media id="b1Selected" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="b1"/>
      <bind role="start" component="b1Selected"/>
    </link>
    <media id="b2" src="b2.png" descriptor="d2"/>
    <media id="b2Selected" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="b2"/>
      <bind role="start" component="b2Selected"/>
    </link>
    <media id="b3" src="b3.png" descriptor="d3"/>
    <media id="b3Selected" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="b3"/>
      <bind role="start" component="b3Selected"/>
    </link>
  </body>
</ncl>
