<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dOwn" focusIndex="1" moveRight="2" focusBorderColor="red"
        focusBorderWidth="-2" focusBorderTransparency="30%" selBorderColor="yellow"/>
      <descriptor id="dPlain" focusIndex="2"/></descriptorBase>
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
  <body id="main"><port id="pown" component="own"/><port id="pplain" component="plain"/>
    <media id="settings" type="application/x-ginga-settings">
      <property name="default.focusBorderColor" value="#00ff00"/>
    </media>
    <media id="own" src="a.png" descriptor="dOwn"/>
    <media id="plain" src="b.png" descriptor="dPlain"/>
  </body>
</ncl>
