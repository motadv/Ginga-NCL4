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
    <media id="show" src="show.mp4">
      <property name="currentTime"/>
    </media>
    <media id="showSeek" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="show" interface="currentTime"/>
      <bind role="start" component="showSeek"/>
    </link>
    <context id="late">
      <media id="l" refer="show" instance="gradSame"/>
    <media id="lSeek" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="l" interface="currentTime"/>
      <bind role="start" component="lSeek"/>
    </link>
    </context>
  </body>
</ncl>
