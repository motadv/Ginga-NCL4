<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="en"/></media>
    <switch id="sw">
      <bindRule rule="isEn" constituent="en"/>
      <defaultComponent component="pt"/>
      <media id="en" src="en.mp4"/>
      <media id="pt" src="pt.mp4"/>
    </switch>
    <context id="other">
      <switch id="swAgain" refer="sw"/>
    </context>
  </body>
</ncl>
