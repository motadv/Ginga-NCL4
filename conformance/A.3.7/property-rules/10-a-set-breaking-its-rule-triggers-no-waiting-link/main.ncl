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
      <property name="transparency"/>
      <property name="zIndex"/>
      <property name="visible"/>
    </media>
    <media id="mTransparency" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="transparency"/>
      <bind role="start" component="mTransparency"/>
    </link>
    <media id="mZIndex" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="zIndex"/>
      <bind role="start" component="mZIndex"/>
    </link>
    <media id="mVisible" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="visible"/>
      <bind role="start" component="mVisible"/>
    </link>
  </body>
</ncl>
