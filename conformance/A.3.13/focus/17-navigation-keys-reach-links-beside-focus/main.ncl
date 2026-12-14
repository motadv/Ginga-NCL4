<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d1" focusIndex="1" moveRight="2"/>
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
  <body id="main"><port id="pb1" component="b1"/><port id="pb2" component="b2"/>
    <media id="b1" src="a.png" descriptor="d1"/>
    <media id="b2" src="b.png" descriptor="d2"/>
    <media id="b1Right" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="b1"><bindParam name="key" value="CURSOR_RIGHT"/></bind>
      <bind role="start" component="b1Right"/>
    </link>
    <media id="b1Enter" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="b1"><bindParam name="key" value="ENTER"/></bind>
      <bind role="start" component="b1Enter"/>
    </link>
  </body>
</ncl>
