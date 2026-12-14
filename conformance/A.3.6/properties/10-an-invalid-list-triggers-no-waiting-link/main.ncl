<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndAttributionStart">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="m" src="m.png">
      <property name="bounds"/>
    </media>
    <media id="mSet" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="bounds"/>
      <bind role="start" component="mSet"/>
    </link>
  </body>
</ncl>
