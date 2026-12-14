<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase>
      <rule id="rEn" var="lang" comparator="eq" value="en"/>
      <rule id="rPt" var="lang" comparator="eq" value="pt"/>
    </ruleBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings">
      <property name="lang" value="en"/>
    </media>
    <switch id="sw">
      <bindRule rule="rEn" constituent="en"/>
      <defaultComponent component="pt"/>
      <media id="en" src="en.mp4"/>
      <media id="pt" src="pt.mp4"/>
    </switch>
    <switch id="none">
      <bindRule rule="rPt" constituent="nonePt"/>
      <media id="nonePt" src="pt.mp4"/>
    </switch>
  </body>
</ncl>
