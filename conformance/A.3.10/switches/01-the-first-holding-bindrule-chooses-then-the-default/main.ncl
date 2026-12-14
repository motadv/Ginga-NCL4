<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase>
      <rule id="notFr" var="lang" comparator="neq" value="fr"/>
      <rule id="isEn" var="lang" comparator="eq" value="en"/>
    </ruleBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="en"/></media>
    <switch id="sw">
      <bindRule rule="isEn" constituent="en"/>
      <bindRule rule="notFr" constituent="other"/>
      <defaultComponent component="fallback"/>
      <media id="en" src="en.png"/>
      <media id="other" src="other.png"/>
      <media id="fallback" src="fallback.png"/>
    </switch>
  </body>
</ncl>
