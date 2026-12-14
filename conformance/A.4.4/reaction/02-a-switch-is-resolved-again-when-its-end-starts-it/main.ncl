<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="rEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <connectorBase>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="en"/></media>
    <switch id="pick">
      <bindRule rule="rEn" constituent="en"/>
      <defaultComponent component="pt"/>
      <media id="en" src="en.png"/>
      <media id="pt" src="pt.png"/>
    </switch>
    <link xconnector="onEndStart"><bind role="onEnd" component="pick"/><bind role="start" component="pick"/></link>
  </body>
</ncl>
