<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="wide" left="10" width="150%"/></regionBase>
    <descriptorBase>
      <descriptor id="d" region="wide"/>
      <descriptor id="dParam" region="wide"><descriptorParam name="left" value="-10"/></descriptor>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onEndAttributionStart">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="p" component="m"/>
    <media id="m" src="m.png" descriptor="d">
      <property name="width"/>
      <property name="left"/>
    </media>
    <media id="param" src="p.png" descriptor="dParam"/>
    <media id="mWidth" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="width"/>
      <bind role="start" component="mWidth"/>
    </link>
    <media id="mLeft" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="left"/>
      <bind role="start" component="mLeft"/>
    </link>
  </body>
</ncl>
