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
      <property name="soundLevel" value="1"/>
    </media>
    <media id="showSet" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="show" interface="soundLevel"/>
      <bind role="start" component="showSet"/>
    </link>
    <context id="inA">
      <media id="a" refer="show" instance="instSame"/>
    <media id="aSet" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="a" interface="soundLevel"/>
      <bind role="start" component="aSet"/>
    </link>
    </context>
    <context id="gradA">
      <media id="ga" refer="show" instance="gradSame"/>
    <media id="gaSet" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="ga" interface="soundLevel"/>
      <bind role="start" component="gaSet"/>
    </link>
    </context>
    <context id="gradB">
      <media id="gb" refer="show" instance="gradSame">
        <property name="score" value="0"/>
      </media>
    <media id="gbSet" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="gb" interface="soundLevel"/>
      <bind role="start" component="gbSet"/>
    </link>
    <media id="gbScore" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="gb" interface="score"/>
      <bind role="start" component="gbScore"/>
    </link>
    </context>
  </body>
</ncl>
