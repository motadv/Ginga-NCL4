<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase>
      <rule id="isEn" var="lang" comparator="eq" value="en"/>
      <rule id="isHd" var="screen" comparator="eq" value="hd"/>
    </ruleBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings">
      <property name="lang" value="en"/>
      <property name="screen" value="sd"/>
    </media>
    <switch id="outer">
      <bindRule rule="isEn" constituent="inner"/>
      <defaultComponent component="pt"/>
      <switch id="inner">
        <bindRule rule="isHd" constituent="hd"/>
        <defaultComponent component="sd"/>
        <media id="hd" src="hd.mp4"/>
        <media id="sd" src="sd.mp4"/>
      </switch>
      <media id="pt" src="pt.mp4"/>
    </switch>
  </body>
</ncl>
