<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="pt"/></media>
    <media id="show" src="show.mp4">
      <area id="intro" begin="0s" end="2s"/>
      <area id="mid" begin="3s" end="6s"/>
      <area id="late" begin="8s" end="9s"/>
    </media>
    <media id="showBegin" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="show"/><bind role="start" component="showBegin"/></link>
    <context id="inA">
      <media id="a" refer="show" instance="instSame"/>
      <media id="aBegin" src="card.png"/>
      <link xconnector="onBeginStart"><bind role="onBegin" component="a"/><bind role="start" component="aBegin"/></link>
      <media id="aMid" src="card.png"/>
      <link xconnector="onBeginStart"><bind role="onBegin" component="a" interface="mid"/><bind role="start" component="aMid"/></link>
    </context>
    <context id="gradA">
      <media id="ga" refer="show" instance="gradSame"/>
      <media id="gaBegin" src="card.png"/>
      <link xconnector="onBeginStart"><bind role="onBegin" component="ga"/><bind role="start" component="gaBegin"/></link>
    </context>
    <media id="gradABegin" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="gradA"/><bind role="start" component="gradABegin"/></link>
    <context id="gradB">
      <media id="gb" refer="show" instance="gradSame"/>
      <media id="gbLate" src="card.png"/>
      <link xconnector="onBeginStart"><bind role="onBegin" component="gb" interface="late"/><bind role="start" component="gbLate"/></link>
    </context>
    <switch id="sw">
      <bindRule rule="isEn" constituent="swA"/>
      <defaultComponent component="plain"/>
      <media id="swA" refer="show" instance="instSame"/>
      <media id="plain" src="plain.png"/>
    </switch>
  </body>
</ncl>
