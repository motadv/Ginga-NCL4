<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase>
      <compositeRule id="enAdult" operator="and">
        <rule id="isEn" var="lang" comparator="eq" value="en"/>
        <rule id="adult" var="age" comparator="gte" value="18"/>
      </compositeRule>
      <compositeRule id="ptOrKid" operator="or">
        <rule id="isPt" var="lang" comparator="eq" value="pt"/>
        <rule id="kid" var="age" comparator="lt" value="12"/>
      </compositeRule>
    </ruleBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings">
      <property name="lang" value="en"/>
      <property name="age" value="30"/>
    </media>
    <switch id="sw">
      <bindRule rule="enAdult" constituent="a"/>
      <bindRule rule="ptOrKid" constituent="b"/>
      <defaultComponent component="c"/>
      <media id="a" src="a.png"/>
      <media id="b" src="b.png"/>
      <media id="c" src="c.png"/>
    </switch>
  </body>
</ncl>
