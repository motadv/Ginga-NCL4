<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase><importBase alias="d" documentURI="menu/menu.ncl"/></descriptorBase>
  </head>
  <body id="main">
    <port id="entry" component="banner"/>
    <media id="banner" src="banner.png" descriptor="d#d1"/>
    <switch id="own">
      <bindRule rule="d#rEn" constituent="ownEn"/>
      <defaultComponent component="ownPt"/>
      <media id="ownEn" src="en.png"/>
      <media id="ownPt" src="pt.png"/>
    </switch>
    <media id="settings" type="application/x-ginga-settings">
      <property name="lang" value="en"/>
    </media>
  </body>
</ncl>
