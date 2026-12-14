<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onBeginPause"><simpleCondition role="onBegin"/><simpleAction role="pause"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="en"/></media>
    <media id="banner" src="banner.png"/>
    <media id="tPause" src="t.png"/>
    <context id="menu">
      <port id="pSw" component="sw"/>
      <switch id="sw">
        <bindRule rule="isEn" constituent="en"/>
        <defaultComponent component="pt"/>
        <media id="en" src="en.mp4"/>
        <media id="pt" src="pt.mp4"/>
      </switch>
    </context>
    <link xconnector="onBeginStart"><bind role="onBegin" component="menu" interface="pSw"/><bind role="start" component="banner"/></link>
    <link xconnector="onBeginPause"><bind role="onBegin" component="tPause"/><bind role="pause" component="menu" interface="pSw"/></link>
  </body>
</ncl>
