<?xml version="1.0" encoding="UTF-8"?>
<!-- Stopping or aborting the NCL media that holds key control returns control to the main document
     (A.3.13 p.141, ADR nested-ncl-documents). -->
<ncl id="nestedMasterEnds" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dDocument" focusIndex="1" />
    </descriptorBase>
  </head>
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="settings" type="application/x-ginga-settings">
      <property name="application.currentFocus" />
      <property name="application.currentKeyMaster" />
    </media>
    <media id="document" src="child.ncl" descriptor="dDocument" />
  </body>
</ncl>
