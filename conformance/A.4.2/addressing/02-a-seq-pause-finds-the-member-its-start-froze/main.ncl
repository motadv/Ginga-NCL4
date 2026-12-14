<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <connectorBase>
      <causalConnector id="onBeginStartPause">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq"><simpleAction role="start"/><simpleAction role="pause"/></compoundAction>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="pt"/></media>
    <media id="trig" src="t.png"/>
    <switch id="sw">
      <switchPort id="sp"><mapping component="en"/><mapping component="pt"/></switchPort>
      <bindRule rule="isEn" constituent="en"/>
      <defaultComponent component="pt"/>
      <media id="en" src="en.mp4"/>
      <media id="pt" src="pt.mp4"/>
    </switch>
    <link xconnector="onBeginStartPause">
      <bind role="onBegin" component="trig"/>
      <bind role="start" component="sw" interface="sp"/>
      <bind role="pause" component="sw" interface="sp"/>
    </link>
  </body>
</ncl>
