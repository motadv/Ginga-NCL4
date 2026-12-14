<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="pt"/></media>
    <media id="show" src="show.png"/>
    <switch id="sw">
      <bindRule rule="isEn" constituent="swA"/>
      <defaultComponent component="plain"/>
      <media id="swA" refer="show" instance="instSame"><property name="left" value="40%"/></media>
      <media id="plain" src="plain.png"/>
    </switch>
  </body>
</ncl>
