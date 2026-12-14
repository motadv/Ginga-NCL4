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
    <media id="trig" src="t.png"/>
    <switch id="sw">
      <switchPort id="sp">
        <mapping component="en"/>
        <mapping component="pt"/>
      </switchPort>
      <bindRule rule="isEn" constituent="en"/>
      <defaultComponent component="pt"/>
      <media id="en" src="en.png"/>
      <media id="pt" src="pt.png"/>
    </switch>
    <link xconnector="onBeginStart"><bind role="onBegin" component="trig"/><bind role="start" component="sw" interface="sp"/></link>
  </body>
</ncl>
