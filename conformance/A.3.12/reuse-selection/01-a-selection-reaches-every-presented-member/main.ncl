<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dShow" focusIndex="1"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onSelectionStart">
        <simpleCondition role="onSelection"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="show" src="show.mp4" descriptor="dShow"/>
    <media id="showSelected" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="show"/>
      <bind role="start" component="showSelected"/>
    </link>
    <context id="inA">
      <media id="a" refer="show" instance="instSame"/>
    <media id="aSelected" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="a"/>
      <bind role="start" component="aSelected"/>
    </link>
    </context>
    <context id="gradA">
      <media id="ga" refer="show" instance="gradSame"/>
    <media id="gaSelected" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="ga"/>
      <bind role="start" component="gaSelected"/>
    </link>
    </context>
    <context id="gradB">
      <media id="gb" refer="show" instance="gradSame"/>
    <media id="gbSelected" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="gb"/>
      <bind role="start" component="gbSelected"/>
    </link>
    </context>
  </body>
</ncl>
