<?xml version="1.0" encoding="UTF-8"?>
<ncl id="nclua" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartAndSet">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq">
          <simpleAction role="start"/>
          <simpleAction role="set" value="5"/>
        </compoundAction>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <media id="go" src="go.png"/>
    <media id="lua" src="scripts/main.lua">
      <property name="score" value="1"/>
      <property name="heard"/>
    </media>
    <link xconnector="onBeginStartAndSet">
      <bind role="onBegin" component="go"/>
      <bind role="start" component="lua"/>
      <bind role="set" component="lua" interface="score"/>
    </link>
  </body>
</ncl>
