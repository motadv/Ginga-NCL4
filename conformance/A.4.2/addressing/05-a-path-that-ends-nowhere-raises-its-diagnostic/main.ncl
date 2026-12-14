<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onBeginSetFromX"><simpleCondition role="onBegin"/><simpleAction role="set" value="$x"/></causalConnector>
      <causalConnector id="onBeginStop"><simpleCondition role="onBegin"/><simpleAction role="stop"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="pt"/></media>
    <media id="tNone" src="t.png"/>
    <media id="tUnmapped" src="t.png"/>
    <media id="tStop" src="t.png"/>
    <media id="tRead" src="t.png"/>
    <media id="target" type="video/mp4"><property name="level" value="0"/></media>
    <switch id="none">
      <switchPort id="sp"><mapping component="noneEn"/></switchPort>
      <switchPort id="spLevel"><mapping component="noneEn" interface="level"/></switchPort>
      <bindRule rule="isEn" constituent="noneEn"/>
      <media id="noneEn" src="en.mp4"><property name="level" value="7"/></media>
    </switch>
    <switch id="part">
      <switchPort id="onlyEn"><mapping component="partEn"/></switchPort>
      <bindRule rule="isEn" constituent="partEn"/>
      <defaultComponent component="partPt"/>
      <media id="partEn" src="en.mp4"/>
      <media id="partPt" src="pt.mp4"/>
    </switch>
    <link xconnector="onBeginStart"><bind role="onBegin" component="tNone"/><bind role="start" component="none" interface="sp"/></link>
    <link xconnector="onBeginStart"><bind role="onBegin" component="tUnmapped"/><bind role="start" component="part" interface="onlyEn"/></link>
    <link xconnector="onBeginSetFromX"><bind role="onBegin" component="tRead"/><bind role="set" component="target" interface="level"/><bind role="x" component="none" interface="spLevel"/></link>
    <link xconnector="onBeginStop"><bind role="onBegin" component="tStop"/><bind role="stop" component="part" interface="onlyEn"/></link>
  </body>
</ncl>
