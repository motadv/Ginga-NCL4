<?xml version="1.0" encoding="UTF-8"?>
<!-- A script master in the grandchild returns one level per BACK through both enclosing documents
     (A.3.13 p.141, ADR nested-ncl-documents). -->
<ncl id="nestedDeepChain" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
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
