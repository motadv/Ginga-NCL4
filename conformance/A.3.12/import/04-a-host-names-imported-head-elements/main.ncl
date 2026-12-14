<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <importedDocumentBase><importNCL alias="x" documentURI="menu/menu.ncl"/></importedDocumentBase>
    <regionBase><region id="rIcon" left="50%" top="50%" width="10%" height="10%"/></regionBase>
    <descriptorBase><descriptor id="d1" region="rIcon"/></descriptorBase>
    <ruleBase><rule id="rEn" var="lang" comparator="eq" value="pt"/></ruleBase>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pIcon" component="icon"/>
    <media id="icon" refer="x#icon" instance="new"/>
    <media id="label" refer="x#label" instance="new"/>
    <media id="banner" src="banner.png" descriptor="x#d1"/>
    <link xconnector="x#onBeginStart">
      <bind role="onBegin" component="icon"/>
      <bind role="start" component="banner"/>
    </link>
    <context id="panel" refer="x#panel"/>
    <switch id="own">
      <bindRule rule="x#rEn" constituent="ownEn"/>
      <defaultComponent component="ownPt"/>
      <media id="ownEn" src="en.png"/>
      <media id="ownPt" src="pt.png"/>
    </switch>
    <context id="whole" refer="x#menuBody"/>
    <media id="settings" type="application/x-ginga-settings">
      <property name="lang" value="en"/>
    </media>
  </body>
</ncl>
