<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dHidden" focusIndex="1"/>
      <descriptor id="dTwin" focusIndex="1"/>
      <descriptor id="dNext" focusIndex="2"/></descriptorBase>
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
  <body id="main"><port id="phidden" component="hidden"/><port id="ptwin" component="twin"/><port id="pnext" component="next"/>
    <media id="hidden" src="a.png" descriptor="dHidden">
      <property name="visible" value="false"/>
    </media>
    <media id="twin" src="b.png" descriptor="dTwin"/>
    <media id="next" src="c.png" descriptor="dNext"/>
  </body>
</ncl>
