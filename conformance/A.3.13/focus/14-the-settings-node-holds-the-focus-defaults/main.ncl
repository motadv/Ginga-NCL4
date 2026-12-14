<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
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
    <media id="settings" type="application/x-ginga-settings">
      <property name="default.focusBorderWidth" value="5"/>
    </media>
  </body>
</ncl>
