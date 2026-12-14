<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dAlt" focusIndex="1" moveRight="2" focusSrc="media/on.png" focusSelSrc="media/pressed.png"/>
      <descriptor id="dFocusOnly" focusIndex="2" focusSrc="media/lit.png"/></descriptorBase>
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
  <body id="main"><port id="palt" component="alt"/><port id="pfocusOnly" component="focusOnly"/>
    <media id="alt" src="media/off.png" descriptor="dAlt"/>
    <media id="focusOnly" src="media/dim.png" descriptor="dFocusOnly"/>
  </body>
</ncl>
