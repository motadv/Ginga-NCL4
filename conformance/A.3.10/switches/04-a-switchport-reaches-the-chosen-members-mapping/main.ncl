<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="en"/></media>
    <media id="banner" src="banner.png"/>
    <switch id="sw">
      <switchPort id="chapter">
        <mapping component="en" interface="c2"/>
        <mapping component="pt" interface="cap2"/>
      </switchPort>
      <bindRule rule="isEn" constituent="en"/>
      <defaultComponent component="pt"/>
      <media id="en" src="en.mp4"><area id="c1" begin="0s" end="10s"/><area id="c2" begin="10s" end="20s"/></media>
      <media id="pt" src="pt.mp4"><area id="cap1" begin="0s" end="5s"/><area id="cap2" begin="5s" end="20s"/></media>
    </switch>
    <link xconnector="onBeginStart"><bind role="onBegin" component="sw" interface="chapter"/><bind role="start" component="banner"/></link>
  </body>
</ncl>
