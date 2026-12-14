<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d1" focusIndex="1"/></descriptorBase>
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
  <body id="main">
    <media id="orig" src="a.png" descriptor="d1"/>
    <context id="plain">
      <media id="p" refer="orig" instance="new"/>
    </context>
    <context id="own">
      <media id="o" refer="orig" instance="new">
        <property name="focusIndex" value="2"/>
      </media>
    </context>
  </body>
</ncl>
