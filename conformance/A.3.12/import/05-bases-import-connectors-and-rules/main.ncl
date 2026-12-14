<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><importBase alias="r" documentURI="menu/menu.ncl"/></ruleBase>
    <connectorBase><importBase alias="c" documentURI="menu/menu.ncl"/></connectorBase>
  </head>
  <body id="main">
    <port id="entry" component="video"/>
    <media id="video" src="video.mp4"/>
    <media id="banner" src="banner.png"/>
    <link xconnector="c#onBeginStart">
      <bind role="onBegin" component="video"/>
      <bind role="start" component="banner"/>
    </link>
    <switch id="own">
      <bindRule rule="r#rEn" constituent="ownEn"/>
      <defaultComponent component="ownPt"/>
      <media id="ownEn" src="en.png"/>
      <media id="ownPt" src="pt.png"/>
    </switch>
    <media id="settings" type="application/x-ginga-settings">
      <property name="lang" value="en"/>
    </media>
  </body>
</ncl>
