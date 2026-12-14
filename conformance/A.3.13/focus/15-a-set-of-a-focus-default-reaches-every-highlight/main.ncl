<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dOwn" focusIndex="1" moveRight="2" focusBorderColor="red"
        focusBorderWidth="-2" focusBorderTransparency="30%" selBorderColor="yellow"/>
      <descriptor id="dPlain" focusIndex="2"/></descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginSetDefault">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="blue"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main"><port id="pown" component="own"/><port id="pplain" component="plain"/>
    <media id="settings" type="application/x-ginga-settings">
      <property name="default.focusBorderColor" value="#00ff00"/>
    </media>
    <media id="own" src="a.png" descriptor="dOwn"/>
    <media id="plain" src="b.png" descriptor="dPlain"/>
    <media id="trigger" src="c.png"/>
    <link xconnector="onBeginSetDefault">
      <bind role="onBegin" component="trigger"/>
      <bind role="set" component="settings" interface="default.focusBorderColor"/>
    </link>
  </body>
</ncl>
