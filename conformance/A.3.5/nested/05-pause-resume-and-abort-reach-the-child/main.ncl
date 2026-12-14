<?xml version="1.0" encoding="UTF-8"?>
<!-- An action on the NCL media acts on the Nested document it presents: pause and resume reach its
     children and abort ends it (A.3.5 p.112, A.3.9 table A.22, ADR nested-ncl-documents). -->
<ncl id="nestedActions" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="screen" left="0%" top="0%" width="100%" height="100%" zIndex="1" /></regionBase>
    <descriptorBase><descriptor id="media" region="screen" /></descriptorBase>
  </head>
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="document" src="child.ncl" descriptor="media" />
  </body>
</ncl>
