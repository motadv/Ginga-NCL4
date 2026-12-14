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
    <media id="extra" src="extra.png"/>
    <switch id="sw">
      <bindRule rule="isEn" constituent="enCtx"/>
      <defaultComponent component="ptCtx"/>
      <context id="enCtx">
        <port id="pA" component="a"/>
        <media id="a" src="a.png"/>
        <media id="b" src="b.png"/>
        <link xconnector="onBeginStart"><bind role="onBegin" component="a"/><bind role="start" component="b"/></link>
      </context>
      <context id="ptCtx">
        <port id="pC" component="c"/>
        <media id="c" src="c.png"/>
        <media id="d" src="d.png"/>
        <link xconnector="onBeginStart"><bind role="onBegin" component="c"/><bind role="start" component="d"/></link>
      </context>
    </switch>
  </body>
</ncl>
