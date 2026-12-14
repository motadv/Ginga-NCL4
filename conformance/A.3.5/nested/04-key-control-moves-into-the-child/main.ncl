<?xml version="1.0" encoding="UTF-8"?>
<!-- Selecting the NCL media hands Key control to its Nested document, which navigates its own Focus
     (A.3.13 pp.140–141, ADR nested-ncl-documents). -->
<ncl id="nestedKeys" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="screen" left="0%" top="0%" width="100%" height="100%" zIndex="1" /></regionBase>
    <descriptorBase>
      <descriptor id="media" region="screen" focusIndex="1" />
    </descriptorBase>
  </head>
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="settings" type="application/x-ginga-settings">
      <property name="application.currentFocus" />
      <property name="application.currentKeyMaster" />
    </media>
    <media id="document" src="child.ncl" descriptor="media" />
  </body>
</ncl>
