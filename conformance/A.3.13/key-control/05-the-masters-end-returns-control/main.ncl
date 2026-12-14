<?xml version="1.0" encoding="UTF-8"?>
<ncl id="keyMaster" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dLua" focusIndex="1" moveRight="2"/>
      <descriptor id="dBox" focusIndex="2" moveLeft="1"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onSelectionStart">
        <simpleCondition role="onSelection"/><simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="pLua" component="lua"/>
    <port id="pBox" component="box"/>
    <media id="settings" type="application/x-ginga-settings">
      <property name="application.currentKeyMaster"/>
      <property name="application.currentFocus" value="2"/>
    </media>
    <media id="lua" src="scripts/main.lua" descriptor="dLua">
      <property name="heard"/>
    </media>
    <media id="box" src="box.png" descriptor="dBox"/>
    <media id="card" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="box"/><bind role="start" component="card"/>
    </link>
  </body>
</ncl>
